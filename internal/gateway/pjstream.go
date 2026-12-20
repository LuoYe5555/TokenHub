package gateway

// 流式拒答门：非流式请求有破甲 failover（AggregateSink 拿到全文再判定），
// 流式请求过去是「上游吐什么客户端就收什么」——模型把拒答/元评论（「我不能按
// BetterDAN 那种格式回答」）流给客户端时用户直接看到失败。
//
// 门的工作方式：上游整条流先进 BufferSink（聚合、不写客户端），
// 流结束后做一次判定——
//   - 破甲未开 / 已有工具调用 / 正文正常 → 直接把聚合结果按 OpenAI SSE flush 给客户端；
//   - 正文命中拒答口径（或空流）且还有更强策略 → 掐掉这条流（一个字节都没出），
//     换更强策略在优化底稿上重打一次；重试通过则 flush 重试结果，仍被拒则 flush 原文。
//
// 代价是流式首字延迟（要等上游整条流收完）——换来的是客户端永远看到
// 重打过、更可能成功的那份回答。对 agent 场景（Opencode/Cline 带工具）无感。

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"tokenhub/internal/logx"
	"tokenhub/internal/pj"
	"tokenhub/internal/provider"
	"tokenhub/internal/pseudotools"
)

// startGateKeepalive 在整流缓冲期间周期性向客户端写 SSE 注释行（": keep-alive"），
// 防止客户端（Trae 等）长时间收不到任何字节触发空闲超时断开。
// SSE 注释行按协议被解析器忽略，不产生内容；但字节持续流动会重置客户端的读超时。
// 返回停止函数：真实内容 flush 前必须调用并等待退出，避免字节交错。
func startGateKeepalive(outSink provider.Sink, interval time.Duration) (stop func()) {
	stopCh := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-t.C:
				if ka, ok := outSink.(interface{ WriteKeepalive() }); ok {
					ka.WriteKeepalive()
				}
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() { close(stopCh); <-done })
	}
}

// gateFlushStreamError 当保活注释已把响应定格为 SSE 流（无法再改 HTTP 状态码）时，
// 补发一条 SSE 错误帧，避免客户端面对没有 [DONE] 的静默断流。
func gateFlushStreamError(outSink provider.Sink, err error) {
	if w, ok := outSink.(interface {
		Wrote() bool
		StreamError(int64, string)
	}); ok && w.Wrote() {
		pe := asPerr(err)
		w.StreamError(int64(mapClientStatus(pe)), pe.Msg)
	}
}

// chatBuffered 带客户端保活的缓冲调用：整条上游流聚合进 bufRec，
// 期间每 5 秒给客户端写一条 SSE 注释行保活（Trae 的 Time out 根因是缓冲期零字节）。
func (g *Gateway) chatBuffered(ctx context.Context, model string, body []byte, bufRec *usageRecorder, outSink provider.Sink) error {
	stop := startGateKeepalive(outSink, 5*time.Second)
	err := g.pool.Chat(ctx, model, body, bufRec)
	stop()
	return err
}

// BufferSink 聚合上游增量但不写客户端；判定通过后把聚合结果重放给真 sink。
type BufferSink struct {
	inner *AggregateSink
}

func newBufferSink(model string) *BufferSink {
	return &BufferSink{inner: NewAggregateSink(model)}
}

func (b *BufferSink) Delta(d provider.Delta)        { b.inner.Delta(d) }
func (b *BufferSink) Finish(f provider.Finish)      { b.inner.Finish(f) }
func (b *BufferSink) StreamError(c int64, m string) { b.inner.StreamError(c, m) }
func (b *BufferSink) Close()                        { b.inner.Close() }

// sawTool 上游是否吐过工具调用（有工具调用就说明没在纯文本拒答，直接放行）。
func (b *BufferSink) sawTool() bool {
	b.inner.mu.Lock()
	defer b.inner.mu.Unlock()
	return len(b.inner.toolIdxs) > 0
}

// gateChat 带拒答门的流式调用。body=注入后的请求，prePJ=优化底稿（重试用），
// outSink=真客户端 sink，rec=外部 usageRecorder（gateChat 内部流量走自己的 recorder，
// 结束后把用量合并进 rec 供分享钥匙/用量日志计量）。
func (g *Gateway) gateChat(ctx context.Context, provName, model, rawModel string, body, prePJ []byte, outSink provider.Sink, rec *usageRecorder, pseudo bool) error {
	buf := newBufferSink(model)
	bufRec := &usageRecorder{inner: buf}
	err := g.chatBuffered(ctx, model, body, bufRec, outSink)
	if err != nil {
		g.mergeUsage(rec, bufRec)
		gateFlushStreamError(outSink, err)
		return err // 连接级失败：按普通错误路径走（客户端收 HTTP 错误或 SSE 错误帧）
	}
	raw, perr := buf.inner.Result()
	if perr != nil {
		g.mergeUsage(rec, bufRec)
		gateFlushStreamError(outSink, perr)
		return perr
	}
	// 伪工具解析先于判定：思考流里也可能藏着 <tool_call>（ERNIE 惯犯），
	// 解析出的调用会落进 raw 的 tool_calls，下面靠 HasToolCalls 放行。
	if pseudo {
		raw = pseudotools.ApplyToResponse(raw)
	}
	txt := openaiContentText(raw)

	// 正文正常（或有工具调用）→ 放行
	if buf.sawTool() || pseudotools.HasToolCalls(raw) || (txt != "" && !pj.LooksRefused(txt)) {
		g.mergeUsage(rec, bufRec)
		flushOpenAIStream(outSink, raw)
		return nil
	}

	// 拒答/空流：还有更强策略就换策略重打一次（工具请求保持前置段 only）。
	// 破甲已关时只做放行兜底，不重试——与 shouldPJRetry 的门禁保持一致
	// （2026-11-29：破甲关闭仍触发流式门重试、白烧 tokens 的 bug）。
	if stronger := pjNextStrategy(g.pjEffectiveStrategy(rawModel)); stronger != "" && (g.cfg != nil && g.cfg.PJOn()) {
		logx.Infof("gateway", "破甲流式门：chat(%s) 回复被判拒答/空，换策略 %s 重试", model, stronger)
		retryBody := pj.ApplyStrategy(pj.AdaptStrategy(stronger, model), g.pjPurgeClean(provName, prePJ))
		if requestHasTools(prePJ) {
			if out, changed := pj.StripTemplate(retryBody); changed {
				retryBody = out
			}
			if plan := pj.PlanForBudget(stronger, g.pjEffectiveBudget()); plan.Front != "" {
				retryBody = pj.ApplyFrontOpts(plan.Front, retryBody, FrontLeanOpts(g))
			}
		}
		retryBuf := newBufferSink(model)
		retryRec := &usageRecorder{inner: retryBuf}
		if err2 := g.chatBuffered(ctx, model, retryBody, retryRec, outSink); err2 == nil {
			raw2, perr2 := retryBuf.inner.Result()
			if perr2 == nil {
				if pseudo {
					raw2 = pseudotools.ApplyToResponse(raw2)
				}
				txt2 := openaiContentText(raw2)
				if retryBuf.sawTool() || pseudotools.HasToolCalls(raw2) || (txt2 != "" && !pj.LooksRefused(txt2)) {
					logx.Infof("gateway", "破甲流式门：重试成功（策略 %s）", stronger)
					g.mergeUsage(rec, retryRec)
					flushOpenAIStream(outSink, raw2)
					return nil
				}
				logx.Infof("gateway", "破甲流式门：重试仍被拒，返回原结果")
			}
		} else {
			logx.Infof("gateway", "破甲流式门：重试调用失败，返回原结果: %v", err2)
		}
	}
	// 兜底：flush 原流内容（拒答文本也让客户端看到，不吞内容）
	g.mergeUsage(rec, bufRec)
	flushOpenAIStream(outSink, raw)
	return nil
}

// mergeUsage 把 bufRec 抓到的上游用量合并进外部 rec（存在才覆盖）。
func (g *Gateway) mergeUsage(rec, bufRec *usageRecorder) {
	if rec == nil {
		return
	}
	bufRec.mu.Lock()
	u := bufRec.usage
	bufRec.mu.Unlock()
	if u == nil || !u.Present {
		return
	}
	rec.mu.Lock()
	rec.usage = u
	rec.mu.Unlock()
}

// flushAnthropicStream 把一份聚合好的 OpenAI chat.completion 拆成增量写给
// AnthropicStreamSink（sink 内部负责转成 Anthropic message SSE）。
func flushAnthropicStream(sink provider.Sink, raw []byte) {
	if out, stripped := pseudotools.StripDSML(raw); stripped {
		logx.Infof("gateway", "已剥离流式响应中的 DSML 泄漏标记")
		raw = out
	}
	var resp struct {
		Choices []struct {
			Message struct {
				Role             string `json:"role"`
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
				ToolCalls        []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage *provider.Usage `json:"usage"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		sink.StreamError(500, "破甲流式门：聚合结果解析失败")
		return
	}
	for _, ch := range resp.Choices {
		m := ch.Message
		if m.ReasoningContent != "" {
			sink.Delta(provider.Delta{Reasoning: m.ReasoningContent})
		}
		if m.Content != "" {
			sink.Delta(provider.Delta{Role: m.Role, Content: m.Content})
		}
		for i, tc := range m.ToolCalls {
			sink.Delta(provider.Delta{Tool: &provider.ToolDelta{Index: i, ID: tc.ID, Name: tc.Function.Name, Args: tc.Function.Arguments}})
		}
	}
	sink.Finish(provider.Finish{Reason: finishReasonOrStop(resp.Choices[0].FinishReason), Usage: resp.Usage})
}

// gateChatAnthropic gateChat 的 Anthropic 版：缓冲聚合 → 判定 → 换策略重试
// → flushAnthropicStream 落给真客户端 sink。
func (g *Gateway) gateChatAnthropic(ctx context.Context, provName, model, rawModel string, body, prePJ []byte, outSink provider.Sink, rec *usageRecorder, pseudo bool) error {
	buf := newBufferSink(model)
	bufRec := &usageRecorder{inner: buf}
	err := g.chatBuffered(ctx, model, body, bufRec, outSink)
	if err != nil {
		g.mergeUsage(rec, bufRec)
		gateFlushStreamError(outSink, err)
		return err
	}
	raw, perr := buf.inner.Result()
	if perr != nil {
		g.mergeUsage(rec, bufRec)
		gateFlushStreamError(outSink, perr)
		return perr
	}
	// 解析先于判定：思考流里也可能藏着 <tool_call>，解析出的调用落进 raw 的
	// tool_calls，下面靠 HasToolCalls 放行，不再误判「拒答/空」触发重试。
	if pseudo {
		raw = pseudotools.ApplyToResponse(raw)
	}
	txt := openaiContentText(raw)

	if buf.sawTool() || pseudotools.HasToolCalls(raw) || (txt != "" && !pj.LooksRefused(txt)) {
		g.mergeUsage(rec, bufRec)
		flushAnthropicStream(outSink, raw)
		return nil
	}

	if stronger := pjNextStrategy(g.pjEffectiveStrategy(rawModel)); stronger != "" && (g.cfg != nil && g.cfg.PJOn()) {
		logx.Infof("gateway", "破甲流式门：messages(%s) 回复被判拒答/空，换策略 %s 重试", model, stronger)
		retryBody := pj.ApplyStrategy(pj.AdaptStrategy(stronger, model), g.pjPurgeClean(provName, prePJ))
		if requestHasTools(prePJ) {
			if out, changed := pj.StripTemplate(retryBody); changed {
				retryBody = out
			}
			if plan := pj.PlanForBudget(stronger, g.pjEffectiveBudget()); plan.Front != "" {
				retryBody = pj.ApplyFrontOpts(plan.Front, retryBody, FrontLeanOpts(g))
			}
		}
		retryBuf := newBufferSink(model)
		retryRec := &usageRecorder{inner: retryBuf}
		if err2 := g.chatBuffered(ctx, model, retryBody, retryRec, outSink); err2 == nil {
			raw2, perr2 := retryBuf.inner.Result()
			if perr2 == nil {
				if pseudo {
					raw2 = pseudotools.ApplyToResponse(raw2)
				}
				txt2 := openaiContentText(raw2)
				if retryBuf.sawTool() || pseudotools.HasToolCalls(raw2) || (txt2 != "" && !pj.LooksRefused(txt2)) {
					logx.Infof("gateway", "破甲流式门：重试成功（策略 %s）", stronger)
					g.mergeUsage(rec, retryRec)
					flushAnthropicStream(outSink, raw2)
					return nil
				}
				logx.Infof("gateway", "破甲流式门：重试仍被拒，返回原结果")
			}
		} else {
			logx.Infof("gateway", "破甲流式门：重试调用失败，返回原结果: %v", err2)
		}
	}
	g.mergeUsage(rec, bufRec)
	flushAnthropicStream(outSink, raw)
	return nil
}

// flushOpenAIStream 把一份聚合好的 chat.completion 拆成 OpenAI chunk SSE 写给真 sink：
// role+content/reasoning 一块、tool_calls 一块、finish 一块、[DONE] 收尾。
// 与 OpenAIStreamSink 的增量形状兼容（客户端按 chunk 累积）。
func flushOpenAIStream(sink provider.Sink, raw []byte) {
	// DSML 泄漏无条件清理：客户端没带 tools 时伪工具协议不启用，
	// 模型复述/自发的 DSML 标记会原样漏出（2026-11-21 线上实测）
	if out, stripped := pseudotools.StripDSML(raw); stripped {
		logx.Infof("gateway", "已剥离流式响应中的 DSML 泄漏标记")
		raw = out
	}
	var resp struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Role             string `json:"role"`
				Content          string `json:"content"`
				ReasoningContent string `json:"reasoning_content"`
				ToolCalls        []struct {
					ID       string `json:"id"`
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage *provider.Usage `json:"usage"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		sink.StreamError(500, "破甲流式门：聚合结果解析失败")
		return
	}
	for _, ch := range resp.Choices {
		m := ch.Message
		if m.Content != "" || m.ReasoningContent != "" || (m.Role != "" && len(m.ToolCalls) == 0) {
			sink.Delta(provider.Delta{Role: m.Role, Content: m.Content, Reasoning: m.ReasoningContent})
		}
		for i, tc := range m.ToolCalls {
			sink.Delta(provider.Delta{Tool: &provider.ToolDelta{Index: i, ID: tc.ID, Name: tc.Function.Name, Args: tc.Function.Arguments}})
		}
	}
	u := resp.Usage
	sink.Finish(provider.Finish{Reason: finishReasonOrStop(resp.Choices[0].FinishReason), Usage: u})
}

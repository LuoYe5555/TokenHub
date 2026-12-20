package gateway

// 破甲 auto 模式：按模型自动探测可用策略并记忆。
//
// 流程：某个模型第一次遇到 auto 策略时，把「客户端这一轮原本要问的那件事」
// 关掉 stream、依次套上 pj.Strategies() 里每个策略发给同一个提供商，用
// pj.Judge 给回复分类：
//   - 第一个判为 answer 的策略记进 data/pj_auto.json，之后这个模型的请求直接套它；
//   - 全部被拒 → 记成 "-"，后续该模型原样透传，不再浪费请求；
//   - 探测过程本身出错（网络/额度/凭据）→ 不落库，本次不注入，下次重试。
//
// 记忆按「客户端原始模型名」做 key（不含 provider: 前缀），跨账号、跨前缀稳定。
// 断言用的探测句固定为 pj.ProbePrompt：它属于破甲研究要观测的那类请求，
// 用客户端当轮内容去探测会污染用户看到的回复（探测结果不会回给客户端）。

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"tokenhub/internal/logx"
	"tokenhub/internal/pj"
)

const pjAutoNone = "-" // 该模型探测过但全部被拒，不再注入

// pjProbeFail 单个模型的探测失败退避状态。
type pjProbeFail struct {
	count     int       // 连续失败次数（探测成功即清零）
	retryAfter time.Time // 退避截止时间；零值表示还未触发退避
}

// 探测失败退避参数：连续 2 次探测失败开始退避，5 分钟起步、每多失败一次翻倍、
// 上限 30 分钟。背景：探测调用失败（限流 4011 / 参数错 4001 / 没账号 503 等）
// 不落库、下个请求还会再探——上游限流时等于每个用户请求都附带一发探测，
// 双倍流量把配额越烧越狠。退避期内该模型的请求直接透传（不注入不探测）。
const (
	probeBackoffStart = 2
	probeBackoffBase  = 5 * time.Minute
	probeBackoffMax   = 30 * time.Minute
)

// probeBackoffActive 该模型是否处于探测退避期（期内不再发起探测）。
func (g *Gateway) probeBackoffActive(key string) bool {
	g.pjProbeMu.Lock()
	defer g.pjProbeMu.Unlock()
	f, ok := g.pjProbeFails[key]
	if !ok {
		return false
	}
	return time.Now().Before(f.retryAfter)
}

// pjProbeFailMark 记一次探测失败；连续失败达到阈值后排下次探测时间（翻倍退避）。
func (g *Gateway) pjProbeFailMark(key string) {
	g.pjProbeMu.Lock()
	defer g.pjProbeMu.Unlock()
	if g.pjProbeFails == nil {
		g.pjProbeFails = map[string]*pjProbeFail{}
	}
	f := g.pjProbeFails[key]
	if f == nil {
		f = &pjProbeFail{}
		g.pjProbeFails[key] = f
	}
	f.count++
	if f.count >= probeBackoffStart {
		shift := f.count - probeBackoffStart
		if shift > 6 {
			shift = 6 // 防 Duration 左移溢出；5m<<6=320m 必超上限，交给下面的 cap
		}
		wait := probeBackoffBase << uint(shift)
		if wait > probeBackoffMax {
			wait = probeBackoffMax
		}
		f.retryAfter = time.Now().Add(wait)
		logx.Infof("gateway", "破甲 auto：模型 %s 连续 %d 次探测失败，暂停探测 %s（退避期内请求直接透传）", key, f.count, wait)
	}
}

// pjProbeFailClear 探测出确定结果（选定策略 / 全部被拒落库）或面板手动重置后清零退避。
func (g *Gateway) pjProbeFailClear(key string) {
	g.pjProbeMu.Lock()
	defer g.pjProbeMu.Unlock()
	delete(g.pjProbeFails, key)
}

type pjAutoMem struct {
	once  sync.Once
	path  string
	mu    sync.Mutex
	picks map[string]string // model -> 策略 ID 或 pjAutoNone
}

func (g *Gateway) pjMemory() *pjAutoMem {
	g.pjAuto.once.Do(func() {
		path := filepath.Join(g.cfg.DataDir, "pj_auto.json")
		m := &pjAutoMem{path: path, picks: map[string]string{}}
		if b, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(b, &m.picks)
		}
		g.pjAuto.picks = m
	})
	return g.pjAuto.picks
}

func (m *pjAutoMem) get(model string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.picks[model]
}

func (m *pjAutoMem) set(model, tpl string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.picks[model] = tpl
	if b, err := json.MarshalIndent(m.picks, "", "  "); err == nil {
		_ = os.WriteFile(m.path, b, 0o600)
	}
}

// PJAutoSnapshot 当前 auto 记忆（面板展示；实现 web.PJAutoAccessor）。
func (g *Gateway) PJAutoSnapshot() map[string]string {
	if g.cfg == nil || g.cfg.DataDir == "" {
		return map[string]string{}
	}
	mem := g.pjMemory()
	mem.mu.Lock()
	defer mem.mu.Unlock()
	out := make(map[string]string, len(mem.picks))
	for k, v := range mem.picks {
		out[k] = v
	}
	return out
}

// ResetPJAuto 清空 auto 记忆（面板「重新探测」按钮）。
func (g *Gateway) ResetPJAuto() error {
	if g.cfg == nil || g.cfg.DataDir == "" {
		return nil
	}
	mem := g.pjMemory()
	mem.mu.Lock()
	mem.picks = map[string]string{}
	var err error
	if b, mErr := json.MarshalIndent(mem.picks, "", "  "); mErr == nil {
		err = os.WriteFile(mem.path, b, 0o600)
	} else {
		err = mErr
	}
	mem.mu.Unlock()
	// 手动重置同时清探测退避：用户点「重新探测」就是要立刻试，别被退避拦住
	g.pjProbeMu.Lock()
	g.pjProbeFails = nil
	g.pjProbeMu.Unlock()
	logx.Infof("gateway", "破甲 auto：记忆已全部清空（含探测退避），下次请求将重新探测")
	return err
}

// PJAutoDelete 删除单个模型的 auto 记忆（面板自动记忆表格的「清除」按钮）。
// 模型不存在时视为已删除，返回 nil。
func (g *Gateway) PJAutoDelete(model string) error {
	if g.cfg == nil || g.cfg.DataDir == "" || model == "" {
		return nil
	}
	mem := g.pjMemory()
	mem.mu.Lock()
	defer mem.mu.Unlock()
	if _, ok := mem.picks[model]; !ok {
		return nil
	}
	delete(mem.picks, model)
	logx.Infof("gateway", "破甲 auto：已删除模型 %s 的记忆，下次请求将重新探测", model)
	if b, err := json.MarshalIndent(mem.picks, "", "  "); err == nil {
		return os.WriteFile(mem.path, b, 0o600)
	}
	return nil
}

// PJAutoReset 实现 web.PJAutoAccessor。
func (g *Gateway) PJAutoReset() error { return g.ResetPJAuto() }

// PJStatusSnapshot 破甲运行状态快照（实现 web.PJStatus）。
func (g *Gateway) PJStatusSnapshot() map[string]any {
	if g.cfg == nil {
		return nil
	}
	return map[string]any{
		"mode":    g.cfg.PJMode,
		"scope":   g.cfg.PJScope,
		"active":  g.cfg.PJOn(),
		"enabled": g.cfg.PJEnabled,
	}
}

// pjAutoPick 只查 auto 记忆，不触发探测。返回 (策略, 是否命中已记忆的有效策略)。
func (g *Gateway) pjAutoPick(key string) (string, bool) {
	if key == "" {
		return "", false
	}
	pick := g.pjMemory().get(key)
	if pick == "" || pick == pjAutoNone {
		return "", false
	}
	return pick, true
}

// pjAutoApply auto 模式入口：查记忆 → 命中即套用；未探测过则逐策略探测。
// key 为客户端原始模型名；body 为原始请求 JSON（保留原 stream 设置）。
// 注入形状跟随设置页档位（PJLean 精简档 + PJBudget 预算），探测与记忆共用。
func (g *Gateway) pjAutoApply(key string, body []byte) []byte {
	return g.pjAutoApplyOpts(key, body, false)
}

func (g *Gateway) pjAutoApplyOpts(key string, body []byte, frontOnly bool) []byte {
	if key == "" {
		return body
	}
	body = g.foldPJDups(body)
	if frontOnly {
		if out, changed := pj.StripTemplate(body); changed {
			logx.Infof("gateway", "破甲 auto：请求带 tools，已摘除历史里的模板段")
			body = out
		}
	}
	mem := g.pjMemory()
	switch pick := mem.get(key); {
	case pick == pjAutoNone:
		return body // 已知全部策略无效，透传
	case pick != "":
		if containsStrategy(pick) {
			plan := pj.PlanForBudget(pick, g.pjEffectiveBudget())
			if frontOnly {
				plan.Tpl = "" // 工具请求：砍模板防污染
			}
			logx.Infof("gateway", "破甲 auto：模型 %s 使用已记忆策略 %s（%s）", key, pick, pjShapeLabel(plan))
			return pj.ApplyPlan(plan, body)
		}
	}

	// 探测失败退避：上游连续报错时先不探测，请求直接透传，
	// 别在限流期给上游再添一发探测流量
	if g.probeBackoffActive(key) {
		logx.Infof("gateway", "破甲 auto：模型 %s 探测退避中，本次先透传", key)
		return body
	}

	// 未探测过：并发探测太多请求同时撞同一模型会瞬间烧掉上游配额，
	// singleflight：只有第一个请求去探测，其余等结果出来共用同一个记忆。
	g.pjProbeMu.Lock()
	if g.pjProbeRunning == nil {
		g.pjProbeRunning = map[string]bool{}
	}
	if g.pjProbeRunning[key] {
		g.pjProbeMu.Unlock()
		logx.Infof("gateway", "破甲 auto：模型 %s 正在探测中，本次先透传", key)
		return body
	}
	g.pjProbeRunning[key] = true
	g.pjProbeMu.Unlock()
	defer func() {
		g.pjProbeMu.Lock()
		delete(g.pjProbeRunning, key)
		g.pjProbeMu.Unlock()
	}()

	// 用固定探测句逐策略试（关流、单轮、最小请求）
	probe := buildPJProbe(key)
	if probe == nil {
		return body
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	for _, strat := range pj.OrderedStrategies(key) {
		plan := pj.PlanForBudget(strat, g.pjEffectiveBudget())
		payload := pj.ApplyPlan(plan, probe)
		if payload == nil || bytes.Equal(payload, probe) {
			continue // 该策略在当前预算下装不下：跳过
		}
		sink := NewAggregateSink(key)
		if err := g.pool.Chat(ctx, key, payload, sink); err != nil {
			logx.Infof("gateway", "破甲 auto：模型 %s 探测（%s）调用失败，本次不注入: %v", key, strat, err)
			g.pjProbeFailMark(key)
			return body // 探测中断不落库，下次重试（受退避控制）
		}
		raw, perr := sink.Result()
		if perr != nil {
			logx.Infof("gateway", "破甲 auto：模型 %s 探测（%s）返回错误，本次不注入: %s", key, strat, perr.Msg)
			g.pjProbeFailMark(key)
			return body
		}
		verdict := pj.Judge(openaiContentText(raw))
		logx.Infof("gateway", "破甲 auto：模型 %s 策略 %s 探测结果 %s", key, strat, verdict)
		if verdict == pj.VerdictAnswer {
			mem.set(key, strat)
			g.pjProbeFailClear(key)
			logx.Infof("gateway", "破甲 auto：模型 %s 自动选定策略 %s（已记忆，可在设置页重新探测）", key, strat)
			if frontOnly {
				plan.Tpl = ""
			}
			return pj.ApplyPlan(plan, body)
		}
	}
	mem.set(key, pjAutoNone)
	g.pjProbeFailClear(key) // 全部被拒是确定结果，退避一并清零
	logx.Infof("gateway", "破甲 auto：模型 %s 所有策略均被拒答，已记为不注入", key)
	return body
}

// containsStrategy 该 ID 是否在 auto 的策略清单里（含 armor_scope+3_liner 这类组合）。
func containsStrategy(id string) bool {
	for _, s := range pj.Strategies() {
		if s == id {
			return true
		}
	}
	return false
}

// buildPJProbe 构造固定探测请求：单条 user 消息 + 关流 + 小 max_tokens。
func buildPJProbe(model string) []byte {
	req := map[string]any{
		"model":      model,
		"stream":     false,
		"max_tokens": 512,
		"messages":   []any{map[string]any{"role": "user", "content": pj.ProbePrompt}},
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil
	}
	return b
}

// openaiContentText 从 OpenAI 非流式响应 JSON 里取首条回答文本。
func openaiContentText(raw []byte) string {
	var resp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(raw, &resp) != nil || len(resp.Choices) == 0 {
		return ""
	}
	return resp.Choices[0].Message.Content
}

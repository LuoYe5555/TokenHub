// passthrough.go DeepSeek 官方 API 凭据直通（透明代理）。
// 客户端（AI coding 软件/插件）自带官方 Key 时，TokenHub 不做本地鉴权，
// 请求原样透传 api.deepseek.com：凭据、请求体、响应（含 SSE 流）都不改。
// 由此官方 API 的完整工具体系直接穿透可用——function calling、
// Anthropic 服务端工具（web_search / deepseek_web_search）、
// Search API（/v1/tools/search）——TokenHub 只当一根聪明管道。
// 计费走客户端自己的 DS 账号；Key 只存在内存里随请求走，不落盘。
package gateway

import (
	"io"
	"net/http"
	"strings"
	"time"

	"tokenhub/internal/httpx"
	"tokenhub/internal/logx"
)

const dsAPIBase = "https://api.deepseek.com"

// looksLikeDSKey 官方 Key 形状判定：sk- 开头且不是 TokenHub 自己的 sk-th- 前缀。
// 误判无害：不是有效官方 Key 上游会回 401，错误体原样透传给客户端。
func looksLikeDSKey(key string) bool {
	return strings.HasPrefix(key, "sk-") && !strings.HasPrefix(key, "sk-th-")
}

// passthroughKey 取当前请求的直通凭据（authorize 判定后写入 ctx）。
func passthroughKey(r *http.Request) string {
	v, _ := r.Context().Value(ctxKeyPassKey).(string)
	return v
}

// dsHeaders 透传上游的请求头。DeepSeek 官方同时认 Authorization Bearer 与
// x-api-key，统一转成 Bearer（Anthropic 客户端用 x-api-key 进来也能直通）。
// 额外转发客户端语义头白名单：DS 声明忽略 anthropic-version，但 file 来源的
// 图片与 Files API 必须携带 anthropic-beta: files-api-2025-04-14，丢了会 400。
func dsHeaders(key string, r *http.Request) map[string]string {
	h := map[string]string{
		"authorization": "Bearer " + key,
		"content-type":  "application/json",
		"accept":        "application/json, text/event-stream",
	}
	for _, hk := range []string{"Anthropic-Beta", "Anthropic-Version", "X-Request-Id", "User-Agent"} {
		if v := r.Header.Get(hk); v != "" {
			h[strings.ToLower(hk)] = v
		}
	}
	return h
}

// proxyDS 透传 POST 到 api.deepseek.com 的 path，原样回写响应。
// SSE（text/event-stream）逐块刷新转发；JSON 整包转发；上游错误体原样带回
// （保持官方错误格式，客户端的 SDK 自己会解析）。
func (g *Gateway) proxyDS(w http.ResponseWriter, r *http.Request, path, key string) {
	start := time.Now()
	body, err := io.ReadAll(io.LimitReader(r.Body, 48<<20)) // Search API 以图搜图上限 48MiB
	if err != nil {
		writeOpenAIError(w, 400, "invalid_request_error", "读取请求体失败: "+err.Error())
		return
	}
	resp, err := httpx.DoStream(r.Context(), "POST", dsAPIBase+path, dsHeaders(key, r), body, g.cfg.ConnectTimeout())
	if err != nil {
		writeOpenAIError(w, 502, "upstream_error", "DeepSeek 上游连接失败: "+err.Error())
		return
	}
	if resp.Stream != nil {
		defer resp.Stream.Close()
	}
	if resp.Stream == nil {
		// 4xx/5xx：错误体原样带回
		ct := resp.ContentType
		if ct == "" {
			ct = "application/json"
		}
		w.Header().Set("Content-Type", ct)
		w.WriteHeader(resp.Status)
		_, _ = w.Write(resp.Body)
		logx.Infof("gateway", "直通 %s → %d %.1fs", path, resp.Status, time.Since(start).Seconds())
		return
	}
	if strings.Contains(resp.ContentType, "text/event-stream") {
		w.Header().Set("Content-Type", resp.ContentType)
		w.Header().Set("Cache-Control", "no-cache, no-transform")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(200)
		fl, _ := w.(http.Flusher)
		buf := make([]byte, 8192)
		for {
			n, rerr := resp.Stream.Read(buf)
			if n > 0 {
				if _, werr := w.Write(buf[:n]); werr != nil {
					break // 客户端断开，停止转发
				}
				if fl != nil {
					fl.Flush()
				}
			}
			if rerr != nil {
				break
			}
		}
	} else {
		data, _ := io.ReadAll(io.LimitReader(resp.Stream, 32<<20))
		ct := resp.ContentType
		if ct == "" {
			ct = "application/json"
		}
		w.Header().Set("Content-Type", ct)
		w.WriteHeader(resp.Status)
		_, _ = w.Write(data)
	}
	logx.Infof("gateway", "直通 %s → %d %.1fs", path, resp.Status, time.Since(start).Seconds())
}

// proxyDSGet 透传 GET（/v1/models 等只读端点）。
func (g *Gateway) proxyDSGet(w http.ResponseWriter, r *http.Request, path, key string) {
	resp, err := httpx.Do(r.Context(), "GET", dsAPIBase+path, dsHeaders(key, r), nil, 30*time.Second)
	if err != nil {
		writeOpenAIError(w, 502, "upstream_error", "DeepSeek 上游连接失败: "+err.Error())
		return
	}
	ct := resp.ContentType
	if ct == "" {
		ct = "application/json"
	}
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(resp.Status)
	_, _ = w.Write(resp.Body)
}

// ── 直通端点 ──

// dsSearch POST /v1/tools/search（含 /tools/search 别名）：官方 Search API 直通。
// 文本搜索、以文搜图、以图搜图全部原样透传（请求体上限 48MiB）。
func (g *Gateway) dsSearch(w http.ResponseWriter, r *http.Request) {
	key := passthroughKey(r)
	if key == "" {
		writeOpenAIError(w, 401, "invalid_api_key",
			"该端点直通 DeepSeek 官方 Search API：请在 Authorization 里携带官方 API Key（TokenHub 凭据直通开启时原样透传、不在本机保存）。"+
				"若客户端只能填一把 Key，把 base_url 指向 TokenHub、Key 填官方 Key 即可。")
		return
	}
	g.proxyDS(w, r, "/v1/tools/search", key)
}

// dsAnthropicEntry POST /anthropic/v1/messages：Anthropic 形状直通入口，
// 兼容 base_url 指向「TokenHub/anthropic」的客户端（对齐官方 base 约定）。
// 带 TokenHub 钥匙的请求回落到本地渠道，不破坏既有用法。
func (g *Gateway) dsAnthropicEntry(w http.ResponseWriter, r *http.Request) {
	if key := passthroughKey(r); key != "" {
		g.proxyDS(w, r, "/anthropic/v1/messages", key)
		return
	}
	g.anthropicMessages(w, r)
}

// responsesUnsupported POST /v1/responses：OpenAI Responses API 形状。
// DeepSeek 官方也无此端点，无法透传——给带解决指引的错误，避免客户端
// 撞裸 404 误判 TokenHub 服务异常。
func (g *Gateway) responsesUnsupported(w http.ResponseWriter, r *http.Request) {
	writeOpenAIError(w, 404, "not_found_error",
		"TokenHub 未实现 OpenAI Responses API（DeepSeek 上游亦不支持该形状）。"+
			"请把客户端切换到 Chat Completions（/v1/chat/completions，凭据直通时全量兼容）或 Anthropic Messages（/v1/messages）。")
}

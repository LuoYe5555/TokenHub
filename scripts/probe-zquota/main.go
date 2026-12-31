// probe-zquota 诊断 ZCode 额度识别问题：直接用账号凭据调用额度相关上游
// 接口，转储原始 JSON——定位「WEEKEND BUILD 活动包为何没进额度快照」。
// 用法: go run ./scripts/probe-zquota [数据目录]
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tokenhub/internal/config"
	"tokenhub/internal/httpx"
	"tokenhub/internal/provider"
	"tokenhub/internal/provider/zcode"
	"tokenhub/internal/store"
)

func main() {
	dataDir := `C:\Users\30955\Desktop\TokensAPI\data`
	if len(os.Args) > 1 {
		dataDir = os.Args[1]
	}
	b, err := os.ReadFile(filepath.Join(dataDir, "accounts.json"))
	if err != nil {
		fmt.Println("read accounts:", err)
		os.Exit(1)
	}
	var accts []store.Account
	if err := json.Unmarshal(b, &accts); err != nil {
		fmt.Println("parse accounts:", err)
		os.Exit(1)
	}
	var acct *store.Account
	for i := range accts {
		if accts[i].Provider == store.PZCode {
			acct = &accts[i]
			break
		}
	}
	if acct == nil {
		fmt.Println("no zcode account")
		os.Exit(1)
	}
	fmt.Println("account:", acct.ID, acct.DisplayedName())

	// 解密候选 token（复刻 quotaTokens 逻辑，额外把加密的 extra 值也解开）
	home := ""
	if lp, ok := zcode.ResolveLocalPaths(); ok {
		home = lp.Home
	}
	secret := zcode.DefaultSecret(home)
	var cred map[string]any
	_ = json.Unmarshal([]byte(acct.ExtraGet(store.ExtraZCodeCredentials)), &cred)
	dec := func(v string) string {
		if strings.HasPrefix(v, "enc:") {
			return zcode.SafeDecrypt(v, secret)
		}
		return v
	}
	var toks []string
	add := func(t string) {
		t = strings.TrimSpace(t)
		if len(t) > 20 {
			toks = append(toks, t)
		}
	}
	add(acct.AccessToken)
	if s, ok := cred["zcodejwttoken"].(string); ok {
		add(dec(s))
	}
	add(dec(acct.ExtraGet(store.ExtraZCodeBigmodelAT)))
	add(dec(acct.ExtraGet(store.ExtraZCodeZaiAT)))
	fmt.Println("token candidates:", len(toks))

	cfg, _ := config.Load(dataDir)
	prov := zcode.New(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	ver := zcode.AppVersion()
	if ver == "" {
		ver = "3.14.3"
	}
	if ev := os.Getenv("ZPROBE_VER"); ev != "" {
		ver = ev // 手动指定版本（沙箱禁 reg.exe 时用）
	}
	fmt.Println("app_version:", ver)
	_ = ver

	out := map[string]any{}
	get := func(key, url string, h map[string]string) {
		var v any
		if _, err := httpx.DoJSON(ctx, "GET", url, h, nil, &v, 25*time.Second); err != nil {
			out[key] = map[string]any{"error": err.Error()}
		} else {
			out[key] = v
		}
	}
	for i, t := range toks {
		get(fmt.Sprintf("bigmodel_quota_limit[%d]", i), "https://open.bigmodel.cn/api/monitor/usage/quota/limit", bigmodelHeaders(t))
		get(fmt.Sprintf("bigmodel_subscription[%d]", i), "https://open.bigmodel.cn/api/biz/subscription/list", bigmodelHeaders(t))
	}
	for i, t := range toks {
		h := billingHeaders(t, acct.ExtraGet(store.ExtraZCodeDeviceMid))
		get(fmt.Sprintf("billing_balance[%d]", i), fmt.Sprintf("https://zcode.z.ai/api/v1/zcode-plan/billing/balance?app_version=%s", ver), h)
		get(fmt.Sprintf("billing_current[%d]", i), fmt.Sprintf("https://zcode.z.ai/api/v1/zcode-plan/billing/current?app_version=%s", ver), h)
		get(fmt.Sprintf("billing_preview[%d]", i), fmt.Sprintf("https://zcode.z.ai/api/v1/zcode-plan/billing/preview?app_version=%s&platform=%s", ver, "windows-x64"), h)
		// 营销横幅/活动快照（NEW YEAR 活动走这里）
		mh := map[string]string{
			"X-Device-Mid":        acct.ExtraGet(store.ExtraZCodeDeviceMid),
			"X-Client-Language":   "zh-CN",
			"X-ZCode-App-Version": ver,
			"Authorization":       "Bearer " + t,
			"Accept":              "application/json",
		}
		get(fmt.Sprintf("marketing_touch[%d]", i), "https://zcode.z.ai/api/v1/marketing/touch?seq=1", mh)
	}

	// ── 端到端：TokenHub 真实的可领取列表（preview + 营销横幅合并结果）──
	if plans, err := prov.ClaimPlans(ctx, acct); err != nil {
		out["claim_plans"] = map[string]any{"error": err.Error()}
	} else {
		out["claim_plans"] = plans
	}

	// ── 最小对话请求（复刻 Chat 路径）──
	// 客户端已升级 4.0.0，验证形状注入后的可用性
	cp := map[string]any{}
	for _, v := range []string{"4.0.0"} {
		cp[v] = chatVariants(ctx, toks[0], acct.ExtraGet(store.ExtraZCodeDeviceMid), v)
	}
	out["chat_probe"] = cp

	enc, _ := json.MarshalIndent(out, "", "  ")
	wf := filepath.Join(dataDir, "reqdump", "zquota-raw.json")
	_ = os.MkdirAll(filepath.Dir(wf), 0o755)
	_ = os.WriteFile(wf, enc, 0o644)
	fmt.Println("saved:", wf)
	fmt.Println(string(enc)[:min(3000, len(enc))])
}

// chatVariants 对话形状对照实验：找出哪种请求能拿到真内容。
func chatVariants(ctx context.Context, token, deviceMid, ver string) map[string]any {
	endpoint := "https://zcode.z.ai/api/v1/zcode-plan/anthropic/v1/messages"
	// 官方 4.0.0 形状块（网关对 system 提示词逐字校验，块0+块1 必须原样出现）
	var shape []map[string]any
	if raw, err := os.ReadFile(filepath.Join("internal", "provider", "zcode", "zcodePlanShape.json")); err == nil {
		var sj struct {
			System []map[string]any `json:"system"`
		}
		if json.Unmarshal(raw, &sj) == nil {
			shape = sj.System
		}
	}
	sysKey := "with_system"
	var sysBody map[string]any
	if len(shape) >= 2 {
		sysKey = "shape_system"
		sysBody = map[string]any{
			"model": "glm-5.3-flash", "max_tokens": 64, "stream": true,
			"system": shape, "metadata": map[string]any{
				"user_id": `{"account_uuid":"","session_id":"ses_probe0000"}`,
			},
			"messages": []any{map[string]any{"role": "user", "content": "hi"}},
		}
	} else {
		sysBody = map[string]any{
			"model": "glm-5.3-flash", "max_tokens": 64, "stream": true,
			"system": "You are a helpful assistant.",
			"messages": []any{map[string]any{"role": "user", "content": "hi"}},
		}
	}
	variants := map[string]map[string]any{
		sysKey: sysBody,
	}
	res := map[string]any{}
	for name, body := range variants {
		cb, _ := json.Marshal(body)
		resp, err := httpx.DoStream(ctx, "POST", endpoint, chatHeaders(token, deviceMid, ver), cb, 60*time.Second)
		if err != nil {
			res[name] = map[string]any{"error": err.Error()}
			continue
		}
		var head string
		if resp.Stream != nil {
			buf, _ := io.ReadAll(resp.Stream) // 读完整流：排除「JSON 信封后跟 SSE」的情况
			head = string(buf)
			if len(head) > 1200 {
				head = head[:1200] + fmt.Sprintf("…(total %d bytes)", len(buf))
			}
			resp.Stream.Close()
		}
		res[name] = map[string]any{
			"status":       resp.Status,
			"content_type": resp.ContentType,
			"head":         head,
			"error_body":   string(resp.Body),
		}
		time.Sleep(300 * time.Millisecond)
	}
	return res
}

func chatHeaders(token, deviceMid, ver string) map[string]string {
	h := map[string]string{
		"Content-Type":         "application/json",
		"Accept":               "*/*",
		"User-Agent":           fmt.Sprintf("ZCode/%s ai-sdk/provider-utils/4.0.27 runtime/node.js/24", ver),
		"X-ZCode-App-Version":  ver,
		"X-ZCode-Agent":        "glm",
		"X-Title":              "Z Code@electron",
		"HTTP-Referer":         "https://zcode.z.ai",
		"X-Client-Language":    "zh-CN",
		"X-Client-Timezone":    "Asia/Shanghai",
		"X-Platform":           "windows-x64",
		"X-Os-Category":        "windows",
		"X-Os-Version":         "10.0.26300",
		"X-Release-Channel":    "production",
		"x-zcode-session-type": "main",
		"x-zcode-query-source": "main_turn",
		"x-zcode-trace-id":     provider.NewUUID(),
		"x-query-id":           provider.NewUUID(),
		"x-session-id":         provider.NewUUID(),
		"x-request-id":         provider.NewUUID(),
		"anthropic-version":    "2023-06-01",
		"Authorization":        "Bearer " + token,
		"x-api-key":            token,
	}
	if deviceMid != "" {
		h["X-Device-Mid"] = deviceMid
	}
	return h
}

func bigmodelHeaders(token string) map[string]string {
	return map[string]string{
		"Authorization": "Bearer " + token,
		"Content-Type":  "application/json",
		"Accept":        "application/json",
		"User-Agent":    "ZCode/3.14.3",
	}
}

func billingHeaders(token, deviceMid string) map[string]string {
	ver := zcode.AppVersion()
	if ver == "" {
		ver = "3.14.3"
	}
	h := map[string]string{
		"User-Agent":          fmt.Sprintf("ZCode/%s", ver),
		"HTTP-Referer":        "https://zcode.z.ai",
		"X-Title":             "Z Code@electron",
		"X-ZCode-App-Version": ver,
		"X-Platform":          "windows-x64",
		"X-Release-Channel":   "stable",
		"X-Client-Language":   "zh-CN",
		"X-Client-Timezone":   "Asia/Shanghai",
		"X-Os-Category":       "windows",
		"Authorization":       "Bearer " + token,
		"x-request-id":        provider.NewUUID(),
		"Content-Type":        "application/json",
		"Accept":              "application/json",
	}
	if deviceMid != "" {
		h["X-Device-Mid"] = deviceMid
	}
	return h
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

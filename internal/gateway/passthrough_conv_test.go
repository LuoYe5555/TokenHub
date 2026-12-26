// passthrough_conv_test.go 转换层修补的行为验证：服务端工具过滤、
// tool_choice none、search_result 保留、is_error 标记、会话中段 system。
package gateway

import "testing"

func TestAnthropicToOpenAIServerToolFiltered(t *testing.T) {
	src := map[string]any{
		"model": "deepseek-flash",
		"tools": []any{
			map[string]any{"type": "web_search_20250305", "name": "web_search", "max_uses": 1},
			map[string]any{"type": "deepseek_web_search", "name": "deepseek_web_search"},
			map[string]any{"name": "read_file", "description": "读文件", "input_schema": map[string]any{"type": "object"}},
		},
	}
	out := anthropicToOpenAI(src)
	tools, _ := out["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("服务端工具应被过滤只剩客户端工具，得到 %d 个: %v", len(tools), out["tools"])
	}
}

func TestAnthropicToOpenAIToolChoiceNone(t *testing.T) {
	src := map[string]any{
		"model":       "deepseek-flash",
		"tool_choice": map[string]any{"type": "none"},
	}
	out := anthropicToOpenAI(src)
	if v, _ := out["tool_choice"].(string); v != "none" {
		t.Fatalf("tool_choice none 应映射为 none，得到 %v", out["tool_choice"])
	}
}

func TestBlocksToOpenAISearchResultKept(t *testing.T) {
	blocks := []any{
		map[string]any{
			"type":  "search_result",
			"title": "DeepSeek 发布",
			"url":   "https://example.com/a",
			"content": []any{
				map[string]any{"type": "text", "text": "正文内容"},
			},
		},
	}
	out := blocksToOpenAI(blocks, true)
	// 单条 text 会被折叠成纯字符串（既有行为）
	var txt string
	switch v := out.(type) {
	case string:
		txt = v
	case []any:
		m := v[0].(map[string]any)
		txt, _ = m["text"].(string)
	default:
		t.Fatalf("search_result 应转为 text 保留，得到 %T", out)
	}
	if txt == "" || !contains(txt, "example.com") || !contains(txt, "正文内容") {
		t.Fatalf("搜索结果来源/正文应保留，得到 %q", txt)
	}
}

func TestBlocksToOpenAIIsErrorMarked(t *testing.T) {
	blocks := []any{
		map[string]any{"type": "tool_result", "tool_use_id": "c1", "is_error": true, "content": "boom"},
	}
	out := blocksToOpenAI(blocks, true)
	arr := out.([]any)
	m := arr[0].(map[string]any)
	txt, _ := m["content"].(string)
	if !contains(txt, "[error]") {
		t.Fatalf("is_error 应前缀 [error] 标记，得到 %q", txt)
	}
}

func TestAnthropicToOpenAIMidSystemKept(t *testing.T) {
	src := map[string]any{
		"model": "deepseek-flash",
		"messages": []any{
			map[string]any{"role": "user", "content": "hi"},
			map[string]any{"role": "assistant", "content": "hello"},
			map[string]any{"role": "system", "content": "中途新指令：改用中文"},
			map[string]any{"role": "user", "content": "继续"},
		},
	}
	out := anthropicToOpenAI(src)
	msgs := out["messages"].([]any)
	sysCount := 0
	for _, mv := range msgs {
		if m, ok := mv.(map[string]any); ok && m["role"] == "system" {
			sysCount++
		}
	}
	if sysCount != 1 {
		t.Fatalf("会话中段 system 应保留 1 条，得到 %d（msgs=%v）", sysCount, msgs)
	}
}

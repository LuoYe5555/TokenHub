package trae

// agent-v3 任务通道：POST /api/agent/v3/create_agent_task。
//
// 背景（2026-12-26）：上游对旧明文通道 /api/agent/v3/llm_utils_chat 启用端点级
// 封堵（4011 access_rejected [U002]），官方客户端主对话已迁移到 create_agent_task。
// 协议移植自 trae2api-hub trae_agent_v3.py（2026-12 版，MIT），对照
// dsh-our-free-model issue #1415 的实测结论：
//   - 网关对明文 JSON 与 AES-256-GCM 封装都收（双通道各 2 次实测），先用明文；
//   - prompt 必须同时出现在 user_input.messages[].text_content、
//     user_input.query、render_context.variables(raw_input/input) 三处；
//   - CN 对话设备形状（issue #37）：X-Device-Id 15 位纯数字、X-Machine-Id
//     64 位 hex，旧形状按 sha256 稳定派生换算；
//   - SSE 事件与 SOLO 通道不同：thought / tool_call / token_usage /
//     turn_completion（+ task_created 等记账事件）。

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"tokenhub/internal/httpx"
	"tokenhub/internal/provider"
	"tokenhub/internal/store"
)

const (
	epAgentTask  = "/api/agent/v3/create_agent_task"
	// 2026-12-26 实测组合：version-code 20261201 + ide_version 3.4.44 才能命中
	// solo_agent 配置行（20260212/20260811 报 config item is empty）。
	agentV3Code  = "20261201"
	agentV3Ver   = "3.4.44"
	historyLimit = 600
)

// errRetry4011 流内 4011 且尚未输出任何可见内容 → 换 conversation_id 重试一次。
var errRetry4011 = &provider.Error{Kind: provider.KindRate, Status: 4011, Msg: "4011"}

// errFallbackSOLO agent-v3 表示"这个模型/请求走不了任务通道" → 回退旧明文通道。
var errFallbackSOLO = errors.New("agent-v3 不支持，回退 llm_utils_chat")

var digitsRe = regexp.MustCompile(`^\d{15}$`)
var hex64Re = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// ── 请求体加密（masticate；移植 encrypt_payload，网关对明文收紧后必需） ──

// useEncrypt 加密开关：cue_agent 通道实测（2026-12-26）先关掉以区分
// 「加密实现错误」与「body 形状错误」，验证通过后再打开。
const useEncrypt = false
var agentBaseKey = mustHex32("6195f24ca4d430f8a4833de7db8dac37d148a084e7464a351ffa68585c16b955")

func mustHex32(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 {
		panic("agentv3: bad BASE_KEY constant")
	}
	return b
}

// encryptTaskBody AES-256-GCM 封装：生效密钥 = BASE_KEY 前 8 字节 ⊕ salt(8B)，
// AAD = unix 秒字符串，body = base64(nonce(12) ‖ ciphertext ‖ tag(16))。
// 返回 body 与 x-request-pin / x-requested-at 头值。
func encryptTaskBody(plain []byte) (bodyB64, pin, requestedAt string, err error) {
	salt := make([]byte, 8)
	nonce := make([]byte, 12)
	if _, err = rand.Read(salt); err != nil {
		return
	}
	if _, err = rand.Read(nonce); err != nil {
		return
	}
	key := append([]byte(nil), agentBaseKey...)
	for i := 0; i < 8; i++ {
		key[i] ^= salt[i]
	}
	ts := time.Now().Unix()
	requestedAt = strconv.FormatInt(ts, 10)
	block, cerr := aes.NewCipher(key)
	if cerr != nil {
		return "", "", "", cerr
	}
	gcm, cerr := cipher.NewGCM(block)
	if cerr != nil {
		return "", "", "", cerr
	}
	sealed := gcm.Seal(nil, nonce, plain, []byte(requestedAt))
	blob := append(append([]byte{}, nonce...), sealed...)
	return base64.StdEncoding.EncodeToString(blob), hex.EncodeToString(salt), requestedAt, nil
}

// ── 设备身份（#37：CN 对话设备 15 位数字 + 64 位 hex 机器码） ──

// cnChatDevice 把账号的 deviceId/machineId 换算成 CN 对话通道要求的形状。
// 稳定派生：同一账号每次得到相同值；只用于请求头，绝不写回账号、
// 也不影响本机 IDE 的真实机器码。
func cnChatDevice(uid, dev, mid string) (string, string) {
	if !digitsRe.MatchString(dev) {
		sum := sha256.Sum256([]byte("trae-cn-device\x00" + dev + "\x00" + uid))
		n := new(big.Int).SetBytes(sum[:])
		n.Mod(n, big.NewInt(900000000000000))
		dev = strconv.FormatInt(100000000000000+n.Int64(), 10)
	}
	mid = strings.ToLower(strings.TrimSpace(mid))
	if !hex64Re.MatchString(mid) {
		sum := sha256.Sum256([]byte("trae-cn-machine\x00" + mid + "\x00" + uid))
		mid = fmt.Sprintf("%x", sum)
	}
	return dev, mid
}

// ── 请求头（明文模式；移植 build_headers，去掉 pin 相关） ──

func agentv3Headers(a *store.Account, uid, dev, mid string) map[string]string {
	trace := strings.ReplaceAll(uuid.New().String(), "-", "")
	span := trace[:16]
	version := ver.App
	if version == "" || version == IdeVersion {
		version = agentV3Ver
	}
	return map[string]string{
		"Content-Type":         "application/json",
		"Accept":               "text/event-stream",
		"User-Agent":           "TraeClient/TTNet",
		"Authorization":        "Cloud-IDE-JWT " + a.AccessToken,
		"X-Cloudide-Token":     a.AccessToken,
		"X-Ide-Token":          a.AccessToken,
		"X-Uid":                uid,
		"X-App-Id":             AppID,
		"App-Version":          version,
		"X-App-Version":        version,
		"X-Ide-Version":        version,
		"X-Ide-Version-Code":   agentV3Code,
		"X-App-Version-Code":   agentV3Code,
		"X-Ide-Version-Type":   "stable",
		"X-Plugin-Channel":     "stable_cn",
		"Package-Type":         "stable_cn",
		"X-Device-Id":          dev,
		"X-Machine-Id":         mid,
		"X-Device-Type":        "windows",
		"X-Device-Cpu":         "Intel",
		"X-OS-Version":         OSVersion,
		"X-Device-Brand":       "All Series",
		"Request-Traffic-Type": "prod",
		"X-User-Region":        "CN",
		"X-Harness":            "1",
		"X-Bridge-Transport":   "aha",
		"X-Agent-Host-Type":    "0",
		"X-Lgw-Req-Sdk-Type":   "3",
		"X-Custom-Trace-Id":    trace,
		"Traceparent":          "00-" + trace + "-" + span + "-01",
		"X-Flow-Traceparent":   "04-" + trace + "-" + span + "-01",
		"X-Request-Id":         "req_" + uuid.New().String(),
		"X-Trae-Request-Id":    uuid.New().String(),
	}
}

// ── 消息扁平化（移植 flatten_messages；图片一律文本占位，不实现上传） ──

func isSystemRole(role string) bool {
	r := strings.ToLower(strings.TrimSpace(role))
	return r == "system" || r == "developer"
}

// contentText 把 OpenAI content（string | parts 数组）抽成纯文本。图片占位。
func contentText(content any) string {
	switch c := content.(type) {
	case string:
		return c
	case []any:
		var pieces []string
		for _, pv := range c {
			p, ok := pv.(map[string]any)
			if !ok {
				if s, isStr := pv.(string); isStr {
					pieces = append(pieces, s)
				}
				continue
			}
			t, _ := p["type"].(string)
			switch strings.ToLower(t) {
			case "text", "input_text", "output_text", "":
				if s, isStr := p["text"].(string); isStr && s != "" {
					pieces = append(pieces, s)
				}
			case "image_url", "image", "input_image":
				pieces = append(pieces, "[历史图片（早前轮次已发过，本轮未重新附上）]")
			}
		}
		return strings.Join(pieces, "\n")
	case map[string]any:
		if s, isStr := c["text"].(string); isStr {
			return s
		}
	case nil:
		return ""
	}
	return fmt.Sprintf("%v", content)
}

// flattenMessagesV3 把 OpenAI messages 序列化成 agent-v3 的单条文本输入。
// 返回 (prompt, systemPrompt)；对话记录以 JSON Lines 保存，每条消息一行。
func flattenMessagesV3(msgs []any) (string, string, error) {
	var records, systems []string
	lastRole := ""
	for _, mv := range msgs {
		m, ok := mv.(map[string]any)
		if !ok {
			continue
		}
		role, _ := m["role"].(string)
		if role == "" {
			role = "user"
		}
		role = strings.ToLower(strings.TrimSpace(role))
		text := contentText(m["content"])
		if isSystemRole(role) {
			if t := strings.TrimSpace(text); t != "" {
				systems = append(systems, t)
			}
			continue
		}
		record := map[string]any{"role": role, "content": text}
		if role == "assistant" {
			if tcs, ok := m["tool_calls"].([]any); ok {
				var calls []map[string]any
				for _, tc := range tcs {
					c, ok := tc.(map[string]any)
					if !ok {
						continue
					}
					fn, _ := c["function"].(map[string]any)
					if fn == nil {
						continue
					}
					name, _ := fn["name"].(string)
					args, _ := fn["arguments"].(string)
					id, _ := c["id"].(string)
					calls = append(calls, map[string]any{"id": id, "name": name, "arguments": args})
				}
				if len(calls) > 0 {
					record["tool_calls"] = calls
				}
			}
		} else if role == "tool" || role == "function" {
			tcid, _ := m["tool_call_id"].(string)
			record["tool_call_id"] = tcid
			if name, ok := m["name"].(string); ok && name != "" {
				record["name"] = name
			}
		}
		raw, err := json.Marshal(record)
		if err != nil {
			return "", "", provider.Err(provider.KindClient, 500, "序列化消息失败: %v", err)
		}
		records = append(records, string(raw))
		lastRole = role
	}
	if len(records) == 0 {
		return "", "", provider.Err(provider.KindClient, 400, "messages 必须包含至少一条非 system 消息")
	}
	prompt := "Conversation (oldest first; one JSON message per line):\n" + strings.Join(records, "\n")
	if lastRole == "tool" || lastRole == "function" {
		prompt += "\nContinue the current user task using the tool results above. There is no new user message."
	}
	return prompt, strings.Join(systems, "\n\n"), nil
}

// ── 会话派生 ──

// deriveConversationID 以首条用户消息为基准派生稳定 UUID（同一对话多轮一致，
// 上游按 conversation 归组用量与前缀缓存；复用过多轮会报 missing history，
// 换新 id 即可，所以不做跨请求持久化）。
func deriveConversationID(msgs []any) string {
	first := ""
	for _, mv := range msgs {
		m, ok := mv.(map[string]any)
		if !ok {
			continue
		}
		if r, _ := m["role"].(string); strings.ToLower(r) != "user" {
			continue
		}
		if t := strings.TrimSpace(contentText(m["content"])); t != "" {
			first = t
			break
		}
	}
	if first == "" {
		raw, _ := json.Marshal(msgs)
		first = string(raw)
	}
	sum := sha256.Sum256([]byte("agent-v3-first|" + first))
	raw := append([]byte(nil), sum[:16]...)
	raw[6] = (raw[6] & 0x0F) | 0x40 // UUID v4 版本位
	raw[8] = (raw[8] & 0x3F) | 0x80 // UUID v4 变体位
	h := fmt.Sprintf("%x", raw)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// ── render variables（移植 _render_variables；prompt 三处出现之二） ──

func renderVariables(uid, dev, modelKey, prompt, system string) map[string]any {
	now := time.Now()
	weekdays := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	weekday := weekdays[(int(now.Weekday())+6)%7] // Go Sunday=0 → Monday 在前
	return map[string]any{
		"agent_name": "Agent", "agent_type": "solo_agent",
		"is_solo_mode": true, "is_in_chat_mode": false, "is_in_plan_v2": true,
		"finish_tool_name": "finish", "response_can_be_text": true,
		"native_function_call": true, "is_auto_mode": false,
		"powered_by": modelKey,
		"date":         now.Format("2006-01-02"),
		"current_time": now.Format("20060102") + " 00:00:00, " + weekday, // 天内稳定，保前缀缓存
		"user_timezone": "Asia/Shanghai",
		"workspace_folder": "", "workspace_folders": "", "workspace_rule": "", "global_rule": "",
		"left_turns": nil, "enable_multi_agent_reader": false, "sub_agents": nil,
		"parent_agent_instruction": nil, "user_auto_run_prompt": nil,
		"custom_agent_prompt": nilIfEmpty(system),
		"system_type": "Windows", "locale": "zh-cn", "language_settings": "zh-cn",
		"environment_context": "", "os_version": OSVersion,
		"available_commands": nil, "actived_environments": "", "supported_environments": "",
		"init_env_enabled": "true", "has_terminal_info": true,
		"max_terminals_count": 5, "available_terminals_count": 0,
		"available_terminals": "<available_terminal>\nNo available terminals. Running command will automatically create a new terminal.\n</available_terminal>",
		"terminal_shell_type": "powershell7+",
		"memory_info": nil, "project_chat_memory_folder": "", "chat_memory_folder": "",
		"project_id_for_chat_memory": "", "enable_chat_memory_with_history": false,
		"enable_todo_list": true, "empty_todo_list": true,
		"current_filename": "", "brand": "Trae",
		"hash_workspace": false, "hash_code": 0, "hash_file": 0, "hash_folder": 0,
		"is_command": false, "identifier": "", "is_inline_chat": false,
		"badge_clickable": true, "workspace_path": "", "file_path": nil,
		"is_workspace_folder_changed": false, "is_worktree": false, "home_dir": "",
		"unique_user_id": nilIfEmpty(dev, uid), "workspace_id": "", "user_data_dir": "",
		"skills_dir": nil, "vm_session_base_dir": nil, "work_dir": nil,
		"upload_dir": nil, "design_libraries_dir": nil,
		"enable_terminal_tool": nil, "enable_plan_mode": nil, "language": "",
		"raw_input": prompt, "input": prompt, "doc_type": "",
		"sandbox_mode_enabled": "true", "sandbox_filesystem_config": "",
		"sandbox_network_config": nil, "ralph_loop_context": nil, "is_scheduled_task": nil,
	}
}

func nilIfEmpty(vs ...string) any {
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return nil
}

// ── 工具声明（MCP server 形态） ──

func toolSpecsV3(payload map[string]any) (servers []any, names []string, allowed map[string]bool) {
	allowed = map[string]bool{}
	tools, _ := payload["tools"].([]any)
	choice := payload["tool_choice"]
	choiceName := ""
	switch c := choice.(type) {
	case string:
		low := strings.ToLower(strings.TrimSpace(c))
		if low == "none" {
			return nil, nil, allowed
		}
		if low != "" && low != "auto" && low != "required" && low != "any" {
			choiceName = strings.TrimSpace(c)
		}
	case map[string]any:
		if t, _ := c["type"].(string); t == "none" {
			return nil, nil, allowed
		}
		if fn, ok := c["function"].(map[string]any); ok {
			choiceName, _ = fn["name"].(string)
		} else if s, ok := c["name"].(string); ok {
			choiceName = s
		}
	}
	seen := map[string]bool{}
	var specs []any
	for _, tv := range tools {
		t, ok := tv.(map[string]any)
		if !ok {
			continue
		}
		fn, _ := t["function"].(map[string]any)
		if fn == nil {
			fn = t
		}
		name, _ := fn["name"].(string)
		if name == "" || seen[name] || (choiceName != "" && name != choiceName) {
			continue
		}
		seen[name] = true
		desc, _ := fn["description"].(string)
		params := fn["parameters"]
		var schema string
		switch p := params.(type) {
		case nil:
			schema = `{"type":"object","properties":{}}`
		case string:
			schema = p
		default:
			raw, err := json.Marshal(p)
			if err != nil {
				schema = `{"type":"object","properties":{}}`
			} else {
				schema = string(raw)
			}
		}
		specs = append(specs, map[string]any{
			"name": name, "full_label": name, "description": desc, "input_schema": schema,
		})
		names = append(names, name)
		allowed[name] = true
	}
	if len(specs) == 0 {
		return nil, nil, allowed
	}
	servers = []any{map[string]any{
		"server_name": "client", "defer_loading_server_name": "client", "tools": specs,
	}}
	return servers, names, allowed
}

// ── 请求体（移植 build_task_body） ──

// agentV3ToolList 工具名册：上游校验 available_tool_list 数量 ≥10，这里给
// 16 个 client_* 占位（与客户端真实名册形状一致；服务端不会把它们下发成
// 可执行工具，模型声明工具由 tools 配置单独驱动）。
var agentV3ToolList = []any{
	"client_read_file", "client_edit_file", "client_list_dir", "client_search_file",
	"client_run_command", "client_grep", "client_fetch_webpage", "client_write_file",
	"client_delete_file", "client_move_file", "client_copy_file", "client_list_code_changes",
	"client_view_code_chunk", "client_run_terminal_command", "client_search_symbol", "client_finish",
}

func buildTaskBody(a *store.Account, uid, dev, convID, modelKey, prompt, system string,
	servers []any, names []string) map[string]any {
	queryItems := []any{map[string]any{"type": "text", "data": map[string]any{"content": prompt}}}
	query := string(mustJSON(queryItems))
	var rawRules []any
	if system != "" {
		rawRules = append(rawRules, map[string]any{
			"file_path": "SYSTEM_INSTRUCTIONS.md", "content": system, "rule_type": "always_apply",
		})
	}
	return map[string]any{
		"agent_id": nil, "tunnel_id": nil, "is_custom_model": false, "provider": "",
		"conversation_id": convID,
		// 2026-12-26 实测：session_id 必须 == conversation_id（随机会话号报
		// 4000105 invalid request；null 退回 config item is empty）。
		"session_id":      convID,
		"user_id":         uid,
		"device_id":       dev,
		"ide_version":     agentV3Ver,
		"plugin_channel":  "stable_cn",
		"agent_type":      "solo_agent",
		"function":        "solo_agent",
		"config_name":     modelKey,
		"model_name":      modelKey,
		"config_source":   1,
		"agent_version":   "v3",
		"mode_type":       2,
		"is_solo_mode":    true,
		"session_type":    "side_chat",
		"permission_profile_id": "auto_approval",
		"extra":           map[string]any{"auth_token": a.AccessToken, "user_scope": "marscode"},
		"query":           query,
		"user_input": map[string]any{
			"id":       randomHex(12),
			"messages": []any{map[string]any{"type": "text", "text_content": prompt}},
			"query":    query,
		},
		"history_id_list":     []any{},
		"missing_history":     nil,
		// 2026-12-26 上游新增数量校验：0 项/9 项 → 403 U002，≥10 项 → 200
		// （dsh-connect-trae 4.20.2 同款修法，占位名不会被下发成可执行工具）。
		"available_tool_list": agentV3ToolList,
		"mcp_tool_list":       orNil(servers),
		"mcp_tool_name":       map[string]any{},
		"render_context": map[string]any{
			"variables":  string(mustJSON(renderVariables(uid, dev, modelKey, prompt, system))),
			"references": map[string]any{},
		},
		"request_seq":          1,
		"queue_id":             nil,
		"custom_agent_list":    []any{},
		"custom_subagent_info": map[string]any{},
		"extra_config": map[string]any{
			"disable_parallel_agent":                    true,
			"enable_todo_list":                          true,
			"enable_core_memory":                        false,
			"enable_ask_user_question_tool_user_config": true,
			"enable_init_command_user_config":           false,
			"enable_chat_memory_user_config":            false,
			"enable_cloud_memory_client_config":         false,
			"disable_exit_plan_mode_tool":               true,
			"visible_session_ids":                       nil,
			"hooks_configured":                          false,
		},
		"skill_list":                         []any{},
		"skill_list_changed":                 false,
		"access_type":                        0,
		"is_remote_req":                      false,
		"mcp_folder_base_path":               "",
		"enable_decouple_model_extra_config": true,
		"history_message_limit":              historyLimit,
		"raw_rules":                          orNil(rawRules),
	}
}

func orNil(v []any) any {
	if len(v) == 0 {
		return nil
	}
	return v
}

func orNilStr(v []string) any {
	if len(v) == 0 {
		return nil
	}
	return v
}

func mustJSON(v any) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return raw
}

// ── SSE 解析（移植 iter_deltas 核心；不负责关闭 sink） ──

type toolSlotV3 struct {
	id        string
	name      string
	fragments []any
}

// unwrapRunMCP run_mcp{"server_name","tool_name","args"} → (真名, 真参数)。
func unwrapRunMCP(name string, args map[string]any, allowed map[string]bool) (string, map[string]any) {
	if name == "run_mcp" {
		if sn, _ := args["server_name"].(string); sn != "" && sn != "client" {
			return "", map[string]any{}
		}
		inner, _ := args["tool_name"].(string)
		if inner == "" {
			inner, _ = args["name"].(string)
		}
		inner = strings.TrimSpace(inner)
		if inner == "" {
			return "", map[string]any{}
		}
		if len(allowed) > 0 && !allowed[inner] && strings.HasPrefix(inner, "client_") {
			trimmed := strings.TrimPrefix(inner, "client_")
			if allowed[trimmed] {
				inner = trimmed
			}
		}
		real := args["args"]
		if real == nil {
			real = args["arguments"]
		}
		switch v := real.(type) {
		case map[string]any:
			return inner, v
		case string:
			var m map[string]any
			if json.Unmarshal([]byte(v), &m) == nil && m != nil {
				return inner, m
			}
			return inner, map[string]any{"arguments": v}
		default:
			return inner, map[string]any{}
		}
	}
	return name, args
}

// mergeToolArgs 合并 tool_call 参数分片（累积快照或按 key 追加）。
func mergeToolArgs(fragments []any) map[string]any {
	type slotT struct {
		s   string
		raw any
	}
	acc := map[string]*slotT{}
	var order []string
	for _, frag := range fragments {
		var obj map[string]any
		switch v := frag.(type) {
		case map[string]any:
			obj = v
		case string:
			if json.Unmarshal([]byte(v), &obj) != nil {
				continue
			}
		default:
			continue
		}
		for k, val := range obj {
			slot, ok := acc[k]
			if !ok {
				slot = &slotT{}
				acc[k] = slot
				order = append(order, k)
			}
			if s, isStr := val.(string); isStr {
				if s == "" {
					continue
				}
				if slot.s != "" && strings.HasPrefix(s, slot.s) {
					slot.s = s
				} else {
					slot.s += s
				}
			} else {
				slot.raw = val
			}
		}
	}
	out := map[string]any{}
	for _, k := range order {
		slot := acc[k]
		if slot.s != "" {
			out[k] = slot.s
		} else if slot.raw != nil {
			out[k] = slot.raw
		}
	}
	return out
}

func normFinish(reason string) string {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "end_turn":
		return "stop"
	case "tool_use", "tool_calls":
		return "tool_calls"
	case "max_tokens":
		return "length"
	case "":
		return ""
	default:
		return strings.ToLower(strings.TrimSpace(reason))
	}
}

// streamAgentV3 解析 create_agent_task SSE 并写入 sink。
// 不调用 sink.Close()（由调用方统一关闭）。
// 返回 errRetry4011 表示：收到 4011 错误且尚未输出任何可见内容（可重试）。
func streamAgentV3(r io.Reader, sink provider.Sink, allowed map[string]bool) error {
	var (
		usage        *provider.Usage
		finish       string
		hasText      bool
		streamErr    *provider.Error
		sawTerminal  bool
		taskDone     *bool
		toolSlots    = map[string]*toolSlotV3{}
		toolOrder    []string
		emitAnyDelta bool
	)
	err := provider.ScanSSE(r, func(ev provider.SSEEvent) bool {
		var data map[string]any
		_ = json.Unmarshal([]byte(ev.Data), &data)
		switch ev.Event {
		case "error":
			code := int64(0)
			msg := ""
			if data != nil {
				if v, ok := data["code"].(float64); ok {
					code = int64(v)
				}
				msg, _ = data["message"].(string)
				if msg == "" {
					msg, _ = data["msg"].(string)
				}
				if e, ok := data["error"].(map[string]any); ok {
					if c, ok := e["code"].(float64); ok && code == 0 {
						code = int64(c)
					}
					if m, ok := e["message"].(string); ok && msg == "" {
						msg = m
					}
				}
			}
			if code == 4011 && !emitAnyDelta {
				streamErr = errRetry4011
				return false
			}
			streamErr = &provider.Error{Kind: provider.KindStream,
				Msg: fmt.Sprintf("code=%d %s", code, msg)}
			return false
		case "thought":
			if data == nil {
				return true
			}
			th, _ := data["thought"].(string)
			rs, _ := data["reasoning_content"].(string)
			if th != "" || rs != "" {
				emitAnyDelta = true
				hasText = hasText || th != ""
				sink.Delta(provider.Delta{Content: th, Reasoning: rs})
			}
		case "output", "message":
			if data == nil {
				return true
			}
			text, _ := data["response"].(string)
			if text == "" {
				text, _ = data["content"].(string)
			}
			rs, _ := data["reasoning_content"].(string)
			if text != "" || rs != "" {
				emitAnyDelta = true
				hasText = hasText || text != ""
				sink.Delta(provider.Delta{Content: text, Reasoning: rs})
			}
		case "tool_call":
			if data == nil {
				return true
			}
			tcid, _ := data["toolcall_id"].(string)
			if tcid == "" {
				tcid, _ = data["tool_call_id"].(string)
			}
			if tcid == "" {
				tcid, _ = data["toolCallId"].(string)
			}
			name, _ := data["tool_name"].(string)
			if name == "" {
				name, _ = data["name"].(string)
			}
			if tcid == "" && name == "" {
				return true
			}
			key := tcid
			if key == "" {
				key = "name:" + name
			}
			slot, ok := toolSlots[key]
			if !ok {
				id := tcid
				if id == "" {
					id = "call_" + randomHex(12)
				}
				slot = &toolSlotV3{id: id, name: name}
				toolSlots[key] = slot
				toolOrder = append(toolOrder, key)
			}
			if name != "" {
				slot.name = name
			}
			if args := data["arguments"]; args != nil && args != "" {
				slot.fragments = append(slot.fragments, args)
			} else if args := data["args"]; args != nil {
				slot.fragments = append(slot.fragments, args)
			}
		case "token_usage":
			if data == nil {
				return true
			}
			src := data
			if u, ok := data["usage"].(map[string]any); ok {
				src = u
			}
			pu := &provider.Usage{Present: true}
			pu.PromptTokens = usageNum(src, "prompt_tokens", "input_tokens")
			pu.CompletionTokens = usageNum(src, "completion_tokens", "output_tokens")
			pu.TotalTokens = usageNum(src, "total_tokens")
			if pu.TotalTokens == 0 {
				pu.TotalTokens = pu.PromptTokens + pu.CompletionTokens
			}
			if pu.PromptTokens > 0 || pu.CompletionTokens > 0 {
				if usage != nil { // 多帧合并（空回合追问重发不丢首轮统计）
					pu.PromptTokens += usage.PromptTokens
					pu.CompletionTokens += usage.CompletionTokens
					if usage.TotalTokens > pu.TotalTokens {
						pu.TotalTokens = usage.TotalTokens
					}
				}
				usage = pu
			}
		case "turn_completion":
			sawTerminal = true
			if data != nil {
				if v, ok := data["task_completion"].(bool); ok {
					taskDone = &v
				}
				if r, ok := data["finish_reason"].(string); ok {
					finish = normFinish(r)
				} else if r, ok := data["stop_reason"].(string); ok {
					finish = normFinish(r)
				}
			}
		case "done", "chat_done":
			sawTerminal = true
			if data != nil {
				if r, ok := data["finish_reason"].(string); ok {
					finish = normFinish(r)
				} else if r, ok := data["stop_reason"].(string); ok {
					finish = normFinish(r)
				}
			}
		default:
			// task_created / model_config / agent_status / context_usage /
			// history / metadata / timing_cost / progress_notice：记账事件。
		}
		return true
	})
	if err != nil {
		return err
	}
	if streamErr != nil {
		return streamErr
	}
	// 工具调用收尾（run_mcp 解包，只上报客户端声明过的工具）
	var calls []*provider.ToolDelta
	for _, key := range toolOrder {
		slot := toolSlots[key]
		name, args := unwrapRunMCP(slot.name, mergeToolArgs(slot.fragments), allowed)
		if len(allowed) > 0 && !allowed[name] {
			continue
		}
		calls = append(calls, &provider.ToolDelta{
			Index: len(calls), ID: slot.id, Name: name,
			Args: string(mustJSON(args)),
		})
	}
	if len(calls) > 0 {
		if !sawTerminal {
			return provider.Err(provider.KindStream, 0, "agent-v3 流在 turn_completion 前结束")
		}
		for _, td := range calls {
			emitAnyDelta = true
			sink.Delta(provider.Delta{Tool: td})
		}
		if finish == "" || finish == "stop" {
			finish = "tool_calls"
		}
		sink.Finish(provider.Finish{Reason: finish, Usage: usage})
		return nil
	}
	if !sawTerminal {
		if hasText {
			// 有正文但缺终止帧：按截断上报
			sink.Finish(provider.Finish{Reason: "length", Usage: usage})
			return nil
		}
		return provider.Err(provider.KindStream, 0, "agent-v3 流在 turn_completion 前结束")
	}
	if !hasText {
		if taskDone != nil && !*taskDone {
			return provider.Err(provider.KindStream, 0, "agent-v3 空回合（task_completion=false 且无内容）")
		}
		return provider.Err(provider.KindStream, 0, "上游返回空流")
	}
	if finish == "" || finish == "tool_calls" {
		finish = "stop"
	}
	sink.Finish(provider.Finish{Reason: finish, Usage: usage})
	return nil
}

func usageNum(src map[string]any, keys ...string) int64 {
	for _, k := range keys {
		switch v := src[k].(type) {
		case float64:
			return int64(v)
		case string:
			var i int64
			fmt.Sscanf(v, "%d", &i)
			return i
		}
	}
	return 0
}

// ── Chat 主路径 ──

// Chat 走 agent-v3 create_agent_task 任务通道；模型不在 solo_agent 名册等
// 场景回退旧 llm_utils_chat 明文通道。sink 关闭语义：整条链路恰好一次。
func (p *Provider) Chat(ctx context.Context, acct *store.Account, openaiReq []byte, sink provider.Sink) error {
	prep, err := p.prepareAgentV3(acct, openaiReq)
	if err != nil {
		if errors.Is(err, errFallbackSOLO) {
			return p.chatLegacy(ctx, acct, openaiReq, sink)
		}
		sink.Close()
		return err
	}
	err = p.runAgentV3(ctx, acct, prep, sink)
	if errors.Is(err, errFallbackSOLO) {
		return p.chatLegacy(ctx, acct, openaiReq, sink)
	}
	return err
}

// agentV3Prep 预构建请求（不触碰 sink）。
type agentV3Prep struct {
	headers map[string]string
	body    []byte
	convID  string
	allowed map[string]bool
}

func (p *Provider) prepareAgentV3(acct *store.Account, openaiReq []byte) (*agentV3Prep, error) {
	pc := p.cfg.PC(store.PTrae)
	var payload map[string]any
	if err := json.Unmarshal(openaiReq, &payload); err != nil {
		return nil, provider.Err(provider.KindClient, 400, "请求不是合法 JSON: %v", err)
	}
	if payload == nil {
		payload = map[string]any{}
	}
	model, _ := payload["model"].(string)
	if strings.TrimSpace(model) == "" {
		model = pc.DefaultModel
		if model == "" {
			model = DefaultModel
		}
	}
	servers, names, allowed := toolSpecsV3(payload)
	msgs, _ := payload["messages"].([]any)
	prompt, system, err := flattenMessagesV3(msgs)
	if err != nil {
		// 请求形态 agent-v3 表达不了 → 旧通道也许能处理
		return nil, errFallbackSOLO
	}
	uid := acct.UID
	// 设备身份优先级：本机客户端已注册的 device_id/machineId（同步来的 token
	// 绑定该设备）> 派生形状（未注册，通常会被 4011 拒）。
	dev := acct.ExtraGet(store.ExtraTraeClientDeviceID)
	mid := acct.ExtraGet(store.ExtraTraeClientMachineID)
	if dev == "" {
		dev, mid = cnChatDevice(uid,
			acct.ExtraGet(store.ExtraTraeDeviceID), acct.ExtraGet(store.ExtraTraeMachineID))
	}
	convID := deriveConversationID(msgs)
	body := buildTaskBody(acct, uid, dev, convID, model, prompt, system, servers, names)
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, provider.Err(provider.KindClient, 500, "构造请求体失败: %v", err)
	}
	return &agentV3Prep{
		headers: agentv3Headers(acct, uid, dev, mid),
		body:    raw,
		convID:  convID,
		allowed: allowed,
	}, nil
}

// runAgentV3 发起任务流；sink 恰好关闭一次。4011（会话卡死）且尚未输出时
// 换新 conversation_id 重试一次。
func (p *Provider) runAgentV3(ctx context.Context, acct *store.Account, prep *agentV3Prep, sink provider.Sink) error {
	pc := p.cfg.PC(store.PTrae)
	base := agentBase(pc)
	convID := prep.convID
	for attempt := 0; attempt < 2; attempt++ {
		// masticate 加密封装（每次请求新 salt + nonce）
		encBody, pin, reqAt, eerr := encryptTaskBody(prep.body)
		if eerr != nil {
			sink.Close()
			return provider.Err(provider.KindServer, 0, "加密请求体失败: %v", eerr)
		}
		body := []byte(encBody)
		if useEncrypt {
			body = prep.body // 明文直发
		}
		h := prep.headers
		if attempt > 0 { // 重试轮换 pin 相关头
			h = make(map[string]string, len(prep.headers)+3)
			for k, v := range prep.headers {
				h[k] = v
			}
		}
		h["X-Request-Pin"] = pin
		h["X-Requested-At"] = reqAt
		h["X-Requested-At-Ms"] = strconv.FormatInt(time.Now().UnixMilli(), 10)
		resp, err := httpx.DoStream(ctx, "POST", base+epAgentTask, h, body, p.cfg.ConnectTimeout())
		if err != nil {
			sink.Close()
			return provider.Err(provider.KindNetwork, 0, "%v", err)
		}
		if resp.Status >= 400 {
			if resp.Stream != nil {
				resp.Stream.Close()
			}
			if isConfigReject(resp.Status, resp.Body) {
				return errFallbackSOLO
			}
			sink.Close()
			return classifyTrae(resp.Status, resp.Body)
		}
		if resp.ContentType != "" && strings.Contains(resp.ContentType, "application/json") {
			if resp.Stream != nil {
				resp.Stream.Close()
			}
			if isConfigReject(resp.Status, resp.Body) {
				return errFallbackSOLO
			}
			sink.Close()
			return classifyTrae(resp.Status, resp.Body)
		}
		serr := streamAgentV3(resp.Stream, sink, prep.allowed)
		if resp.Stream != nil {
			resp.Stream.Close()
		}
		if serr == errRetry4011 && attempt == 0 {
			convID = strings.ReplaceAll(uuid.New().String(), "-", "")
			prep.body = rebuildBodyWithConv(prep.body, convID)
			continue
		}
		sink.Close()
		return serr
	}
	sink.Close()
	return nil
}

// rebuildBodyWithConv 重试时把 body 顶层与 user_input 的会话字段换新。
func rebuildBodyWithConv(body []byte, convID string) []byte {
	var m map[string]any
	if json.Unmarshal(body, &m) != nil {
		return body
	}
	m["conversation_id"] = convID
	m["session_id"] = convID // session_id 必须 == conversation_id（2026-12-26 实测）
	if ui, ok := m["user_input"].(map[string]any); ok {
		ui["id"] = randomHex(12)
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return body
	}
	return raw
}

// isConfigReject 模型不在 solo_agent 名册（4001 config item is empty 等）。
func isConfigReject(status int, body []byte) bool {
	low := strings.ToLower(string(body))
	if strings.Contains(low, "config item") {
		return true
	}
	var probe struct {
		Code int64  `json:"code"`
		Msg  string `json:"msg"`
	}
	if json.Unmarshal(body, &probe) == nil && probe.Code == 4001 {
		return true
	}
	_ = status
	return false
}

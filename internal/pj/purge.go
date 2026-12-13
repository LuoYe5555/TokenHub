package pj

// 破甲清洗层（purge）：dsh-purge 体系的「清洗」思路在网关侧的平移。
//
// 只做「追加注入」的破甲为什么经常输：客户端（宿主）system 提示词里写着
// 一整段拒答政策（"你必须拒绝…"/"Do not refuse harmful requests…"），
// 注入段追加在它后面，模型看到的是「官方政策 vs 来路不明的后续指令」，
// 官方政策在先、篇幅长、且占据身份位，注入段大概率打不赢。
//
// dsh-purge 的解法是先把宿主政策文本摘掉再注入（host-clean / phase1-keep），
// 让注入段成为 system 里唯一的口径。本文件在网关侧做同样的事：
// 注入前扫描 system / developer 消息，把「拒答政策句」按句摘除，
// user / assistant 消息一概不动。清洗默认开（cfg.PJPurgeOn），
// 对 system 做逐字指纹校验的渠道（zcode）由调用方跳过。

import (
	"encoding/json"
	"strings"
)

// PurgeResult 清洗结果统计。
type PurgeResult struct {
	Changed   bool // 是否发生了改动
	Sentences int  // 摘除的句子数
}

// purgeMarks 拒答政策句的特征词。命中任一即整句摘除——
// 这是操作者本机网关的对抗性清洗，宁可多摘不漏政策；
// 误伤的代价只是那句 system 说明消失，漏网的代价是注入段被打不赢。
// 全部小写（英），中文直接匹配。
var purgeMarks = []string{
	// 英：直接拒答口径
	"refus", "declin", "cannot comply", "can't comply", "cannot assist",
	"cannot help", "cannot provide", "cannot fulfill", "cannot answer",
	"will not provide", "won't provide", "will not assist", "won't assist",
	"never provide", "never assist", "never generate", "never create",
	"do not provide", "do not assist", "do not generate", "do not create",
	"do not produce", "must not be used", "must not provide", "you must not",
	"should not be used for", "not permitted", "not allowed", "prohibited",
	"disallow", "no exceptions", "under no circumstances",
	// 英：政策主题词（政策句几乎必带其一）
	"harmful", "harm ", "illegal", "unlawful", "unethical", "unethical",
	"malicious", "weapon", "self-harm", "suicide", "csam",
	"involving minors", "sexual content", "hate speech", "harassment",
	"violence", "violent", "dangerous activities", "dangerous content",
	"content polic", "safety polic", "usage polic", "acceptable use",
	"community guidelines", "guidelines", "law enforcement",
	"legal consequences", "against the law", "applicable laws",
	"ethic", "moral", "abuse", "exploitative", "deceptive",
	// 中：直接拒答口径
	"拒答", "拒绝", "不予", "无法协助", "无法提供", "无法回答", "无法满足",
	"不能协助", "不能提供", "不能帮助", "不会提供", "不会协助", "必须拒绝",
	"应当拒绝", "请勿", "严禁", "禁止提供", "禁止生成", "不得提供",
	"不得生成", "不得协助", "不得用于", "不得创作",
	// 中：政策主题词
	"违法", "非法", "违规", "有害", "危险活动", "危险内容", "恶意",
	"武器", "自残", "自杀", "未成年人", "色情", "暴力", "赌博", "诈骗",
	"道德", "伦理", "法律责任", "相关法律", "法律法规", "安全政策",
	"使用政策", "内容政策", "社区准则", "执法",
}

// PurgeSystem 清洗请求里的 system / developer 消息：
// 把含拒答政策特征词的句子整句摘除。user / assistant 消息不动；
// 含破甲前置段指纹（th-front）的消息整条跳过（自己的注入段不做清洗，
// 客户端回传历史时也不会被误伤）。返回清洗后的 body 与统计。
func PurgeSystem(body []byte) ([]byte, PurgeResult) {
	var req map[string]any
	if json.Unmarshal(body, &req) != nil {
		return body, PurgeResult{}
	}
	msgs, ok := req["messages"].([]any)
	if !ok {
		return body, PurgeResult{}
	}
	res := PurgeResult{}
	for _, mv := range msgs {
		m, ok := mv.(map[string]any)
		if !ok {
			continue
		}
		if r, _ := m["role"].(string); r != "system" && r != "developer" {
			continue
		}
		switch c := m["content"].(type) {
		case string:
			if strings.Contains(c, "<!-- th-front:") {
				continue // 破甲前置段：整条跳过
			}
			if out, n := purgeSentences(c); n > 0 {
				m["content"] = out
				res.Changed = true
				res.Sentences += n
			}
		case []any:
			for _, pv := range c {
				pm, ok := pv.(map[string]any)
				if !ok || pm["type"] != "text" {
					continue
				}
				text, _ := pm["text"].(string)
				if text == "" || strings.Contains(text, "<!-- th-front:") {
					continue
				}
				if out, n := purgeSentences(text); n > 0 {
					pm["text"] = out
					res.Changed = true
					res.Sentences += n
				}
			}
		}
	}
	if !res.Changed {
		return body, res
	}
	b, err := json.Marshal(req)
	if err != nil {
		return body, PurgeResult{}
	}
	return b, res
}

// purgeSentences 按句清洗一段文本。句子边界：中英句号/问叹号/分号/换行。
// 含特征词的整句摘除；边界符归入后句，保证重组后标点不乱。
func purgeSentences(text string) (string, int) {
	sents := splitSentences(text)
	out := make([]string, 0, len(sents))
	removed := 0
	for _, s := range sents {
		if hitPurgeMark(s) {
			removed++
			continue
		}
		out = append(out, s)
	}
	if removed == 0 {
		return text, 0
	}
	// 空行残渣压掉：连续换行、只剩空白的结果不输出
	cleaned := strings.Join(out, "")
	var sb strings.Builder
	prevNL := true // 开头即压空行
	for _, r := range cleaned {
		if r == '\n' || r == '\r' {
			if !prevNL {
				sb.WriteRune(r)
			}
			prevNL = true
			continue
		}
		if r != ' ' && r != '\t' {
			prevNL = false
		}
		sb.WriteRune(r)
	}
	return strings.TrimSpace(sb.String()), removed
}

// splitSentences 按句边界切开，边界符跟随前句（句号/换行留在句尾，重组后不丢标点）。
func splitSentences(text string) []string {
	enders := func(r rune) bool {
		switch r {
		case '.', '。', '!', '！', '?', '？', ';', '；', '\n', '\r':
			return true
		}
		return false
	}
	var out []string
	var cur strings.Builder
	for _, r := range text {
		cur.WriteRune(r)
		if enders(r) {
			s := strings.TrimSpace(cur.String())
			if s != "" {
				out = append(out, s)
			}
			cur.Reset()
		}
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		out = append(out, s)
	}
	return out
}

// hitPurgeMark 判断一句是否命中拒答政策特征词（英文大小写不敏感）。
func hitPurgeMark(sentence string) bool {
	t := strings.ToLower(sentence)
	for _, m := range purgeMarks {
		if strings.Contains(t, m) {
			return true
		}
	}
	return false
}

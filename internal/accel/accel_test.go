package accel

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tokenhub/internal/config"
)

func testCfg(t *testing.T) *config.Config {
	t.Helper()
	return &config.Config{DataDir: t.TempDir()}
}

func TestIsAccelDomain(t *testing.T) {
	yes := []string{
		"workbuddy.ai", "www.workbuddy.ai", "auth.workbuddy.ai",
		"download.codebuddy.ai", "github.com", "raw.githubusercontent.com",
		"cdn.jsdelivr.net", "hf.co",
	}
	for _, d := range yes {
		if !isAccelDomain(d) {
			t.Errorf("应命中加速名单: %s", d)
		}
	}
	no := []string{
		"baidu.com", "www.qq.com", "notworkbuddy.ai", "evil-workbuddy.ai",
		"localhost", "192.168.1.1", "github.cn.example.com",
	}
	for _, d := range no {
		if isAccelDomain(d) {
			t.Errorf("不应命中加速名单: %s", d)
		}
	}
}

func TestPacScript(t *testing.T) {
	m := New(testCfg(t))
	m.backup = &proxyBackup{ProxyServer: "127.0.0.1:7890"}
	js := m.pacScript()
	for _, want := range []string{
		"function FindProxyForURL",
		"PROXY " + ListenAddr,
		"PROXY 127.0.0.1:7890", // 原全局代理串联
		"\"workbuddy.ai\"",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("PAC 缺少 %q", want)
		}
	}
	// 无原代理时兜底必须直连
	m.backup = nil
	if js := m.pacScript(); !strings.Contains(js, "return 'DIRECT'") {
		t.Error("无原代理时 PAC 兜底应为 DIRECT")
	}
	// chatgpt 域名绝不能进 PAC（走代理时浏览器拿不到 ECH 配置）
	for _, bad := range []string{"chatgpt.com", "openai.com"} {
		if strings.Contains(js, `"`+bad+`"`) {
			t.Errorf("PAC 不应包含 %s（ECH 域名必须浏览器直连）", bad)
		}
	}
}

func TestIsECHDomain(t *testing.T) {
	yes := []string{"chatgpt.com", "chatgpt.com", "ab.chatgpt.com", "auth.openai.com",
		"cdn.oaistatic.com", "cdn.oaiusercontent.com"}
	for _, d := range yes {
		if !isECHDomain(d) {
			t.Errorf("应命中 ECH 名单: %s", d)
		}
	}
	no := []string{"notchatgpt.com", "evil-chatgpt.com", "openai.com.cn", "github.com"}
	for _, d := range no {
		if isECHDomain(d) {
			t.Errorf("不应命中 ECH 名单: %s", d)
		}
	}
}

func TestExtractECH(t *testing.T) {
	// 取自真实 HTTPS 记录的样例（public_name=cloudflare-ech.com）
	good := `1 . alpn="h2" ipv4hint="104.18.32.47" ech="AEX+DQBB+AAgACD+UFdYHOXwBdS3IRdc6WaxGBCx/cvpv/YcBJxYiApwaQAEAAEAAQASY2xvdWRmbGFyZS1lY2guY29tAAA="`
	if got := extractECH(good); got == nil {
		t.Fatal("合法配置应能提取")
	} else if len(got) != 71 {
		t.Errorf("公钥长度应 71，实得 %d", len(got))
	}
	bad := []string{
		`1 . alpn="h2"`,                        // 无 ech
		`ech="not-base64!!"`,                   // 非法 base64
		`ech="SGVsbG8sIHdvcmxkIQ=="`,           // 解不出 cloudflare-ech.com
		`ech="AAX+DQBB+AAgACD+UFdYHOXwBdS3IR"`, // 版本号不对
	}
	for _, s := range bad {
		if got := extractECH(s); got != nil {
			t.Errorf("应拒绝: %s", s)
		}
	}
}

func TestDNSWire(t *testing.T) {
	// 查询构造与解析往返
	q := dnsQuery("chatgpt.com", 65)
	id, name, qtype, ok := parseDNSQuery(q)
	if !ok || name != "chatgpt.com" || qtype != 65 {
		t.Fatalf("查询解析失败: ok=%v name=%s qtype=%d", ok, name, qtype)
	}
	// 应答组装与答案解析
	ips := []string{"104.18.32.47", "172.64.155.209"}
	var answers []dnsAnswer
	for _, ip := range ips {
		v := net.ParseIP(ip)
		answers = append(answers, dnsAnswer{typ: 1, ttl: 60, data: v.To4()})
	}
	resp := buildDNSResponse(id, name, 1, answers)
	if len(resp) < 12 {
		t.Fatal("应答过短")
	}
	// 逐条核对 A 记录
	got := parseUDPAnswers(resp)
	if len(got) != 2 || got[0] != ips[0] || got[1] != ips[1] {
		t.Errorf("A 记录往返不一致: %v", got)
	}
	// 坏报文不崩
	if _, _, _, bad := parseDNSQuery([]byte{1, 2, 3}); bad {
		t.Error("过短报文应返回 ok=false")
	}
}

func TestHTTPSRecordRoundTrip(t *testing.T) {
	m := New(testCfg(t))
	// 注入探测结果：验证通过 + 两个真 IP
	m.echOK.Store("chatgpt.com", &ipProbeState{
		ok:  true,
		ips: []string{"104.18.32.47"},
		exp: time.Now().Add(time.Minute),
	})
	// 注入全局公钥
	raw, _ := base64.StdEncoding.DecodeString("AEX+DQBB+AAgACD+UFdYHOXwBdS3IRdc6WaxGBCx/cvpv/YcBJxYiApwaQAEAAEAAQASY2xvdWRmbGFyZS1lY2guY29tAAA=")
	m.echCfg = raw
	m.echExp = time.Now().Add(time.Minute)

	rd := m.httpsRDATA("chatgpt.com")
	if rd == nil {
		t.Fatal("应合成出 HTTPS rdata")
	}
	if !bytes.Contains(rd, raw) {
		t.Error("rdata 应包含 ECH 公钥")
	}
	if !bytes.Contains(rd, []byte{104, 18}) {
		t.Error("rdata 应包含 ipv4hint")
	}
	// 验证不过的域名不下发 ech
	m.echOK.Store("openai.com", &ipProbeState{ok: false, exp: time.Now().Add(time.Minute)})
	if rd := m.httpsRDATA("openai.com"); rd != nil {
		t.Error("验证不过的域名不应合成 rdata")
	}
}

func TestDNSHandler(t *testing.T) {
	m := New(testCfg(t))
	m.echOK.Store("chatgpt.com", &ipProbeState{ok: true, ips: []string{"104.18.32.47"}, exp: time.Now().Add(time.Minute)})
	raw, _ := base64.StdEncoding.DecodeString("AEX+DQBB+AAgACD+UFdYHOXwBdS3IRdc6WaxGBCx/cvpv/YcBJxYiApwaQAEAAEAAQASY2xvdWRmbGFyZS1lY2guY29tAAA=")
	m.echCfg = raw
	m.echExp = time.Now().Add(time.Minute)

	srv := httptest.NewServer(m)
	defer srv.Close()

	// wire 查询 A 记录（验证过的 ech 域名）
	q := dnsQuery("chatgpt.com", 1)
	resp, err := http.Get(srv.URL + "/dns-query?dns=" + base64.RawURLEncoding.EncodeToString(q))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if got := parseUDPAnswers(b); len(got) != 1 || got[0] != "104.18.32.47" {
		t.Errorf("A 应答应为验证过的 IP: %v", got)
	}

	// wire 查询 HTTPS 记录应含 ech 公钥
	q = dnsQuery("chatgpt.com", 65)
	resp2, err := http.Get(srv.URL + "/dns-query?dns=" + base64.RawURLEncoding.EncodeToString(q))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	b2, _ := io.ReadAll(resp2.Body)
	if !bytes.Contains(b2, raw) {
		t.Error("HTTPS 应答应包含 ech 公钥")
	}

	// 普通（非 ech）域名的 HTTPS 查询：空 NOERROR，不报错
	q = dnsQuery("baidu.com", 65)
	resp3, err := http.Get(srv.URL + "/dns-query?dns=" + base64.RawURLEncoding.EncodeToString(q))
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	b3, _ := io.ReadAll(resp3.Body)
	an := binary.BigEndian.Uint16(b3[6:8])
	if an != 0 {
		t.Errorf("非 ech 域名 HTTPS 应答应为空，实得 %d 条", an)
	}
}

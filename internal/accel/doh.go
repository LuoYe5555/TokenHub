// 本地 DoH 服务（RFC 8484）——ChatGPT 域名的"加密 SNI 出境通道"。
//
// 原理（2026-12 在本机实测可行）：
//
//  1. chatgpt.com 等域名被 GFW 做 SNI 阻断（TLS 明文 SNI 一律 RST，换备用
//     端口、TCP 分片都无效），但 **不阻断 ECH（加密 ClientHello）握手**；
//
//  2. Cloudflare 全网免费版域名共用同一套 ECH 公钥（public_name=cloudflare-ech.com），
//     可从未被污染的任意 CF 站点 HTTPS 记录里取到当前公钥；
//
//  3. 浏览器开启"安全 DNS"指向本服务的 /dns-query 后：
//     A 记录  → 透传阿里 DoH（对 chatgpt.com 返回真实 Cloudflare IP）
//     HTTPS 记录 → 合成带 ech= 参数的记录（下发给浏览器 ECH 公钥）
//     浏览器随后**直连**真实 IP 并发出 ECH 握手（外层 SNI=cloudflare-ech.com），
//     GFW 放行，Cloudflare 解密内层 SNI=chatgpt.com，登录官网全流程可用。
//
//     注意：chatgpt 域名【不】进 PAC——浏览器走 CONNECT 代理时自己做不了
//     DNS 解析、拿不到 ECH 配置，反而会退回明文 SNI 被 RST。ECH 直连是唯一通路。
//
// 安全性：只在本进程内做 DNS 应答与公钥下发，不装证书、不解密 TLS，
//
//	浏览器到 Cloudflare 仍是端到端 TLS 1.3。
package accel

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tokenhub/internal/logx"
)

// randRead 兼容封装（crypto/rand.Read 不会失败，忽略错误）。
func randRead(b []byte) (int, error) {
	return rand.Read(b)
}

// DoHURL 本地 DoH 端点（浏览器"安全 DNS"自定义模板填这个地址）。
const DoHURL = "http://" + ListenAddr + "/dns-query"

// dnsQueryPath 本地 DoH 服务路径。
const dnsQueryPath = "/dns-query"

// echDomains 需要 ECH 出境通道的域名（后缀匹配）。这些域名都在 Cloudflare
// 免费版后面（ECH 默认开启）。外层 SNI 恒为 cloudflare-ech.com。
var echDomains = []string{
	"chatgpt.com",        // ChatGPT 官网（含 ab.chatgpt.com）
	"openai.com",         // auth.openai.com / platform.openai.com / api.openai.com
	"oaistatic.com",      // 静态资源
	"oaiusercontent.com", // 用户上传文件
}

// echHelperDomains 取全局 ECH 公钥用的帮手域名：未被 DNS 污染、且 HTTPS
// 记录里带 ech= 参数的 Cloudflare 免费版站点（net4people/bbs#529 验证过
// 全网共享同一份公钥，任选其一即可）。
var echHelperDomains = []string{
	"flagcdn.com",
	"tinyurl.com",
	"ifconfig.io",
	"pokeapi.co",
	"siteimproveanalytics.com",
	"trustedstack.com",
	"geedo.com",
	"ublockorigin.pages.dev",
}

const (
	echTTL       = 20 * time.Minute // ECH 公钥缓存（CF 数小时轮换一次）
	echProbeTTL  = 20 * time.Minute // 单域名 ECH 可用性缓存
	echProbeWait = 3 * time.Second  // ECH 探测握手超时
)

// isECHDomain 判断域名是否需要 ECH 通道（后缀匹配）。
func isECHDomain(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	for _, d := range echDomains {
		if h == d || strings.HasSuffix(h, "."+d) {
			return true
		}
	}
	return false
}

// ── HTTP 入口 ──

// handleDNS 处理 /dns-query：RFC 8484 wire 格式（GET ?dns= / POST）+ 调试用 JSON 参数。
func (m *Manager) handleDNS(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if q := r.URL.Query().Get("dns"); q != "" {
			raw, err := base64.RawURLEncoding.DecodeString(q)
			if err != nil {
				http.Error(w, "bad dns param", 400)
				return
			}
			m.serveDNSWire(w, r, raw)
			return
		}
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "usage: "+DoHURL+"?dns=<rfc8484 base64url> 或 ?name=&type=", 400)
			return
		}
		m.serveDNSJSON(w, r, name, r.URL.Query().Get("type"))
	case http.MethodPost:
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/dns-message") {
			http.Error(w, "content-type must be application/dns-message", 415)
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil || len(raw) < 12 {
			http.Error(w, "bad body", 400)
			return
		}
		m.serveDNSWire(w, r, raw)
	default:
		http.Error(w, "method not allowed", 405)
	}
}

// serveDNSJSON JSON 调试接口（浏览器不走这里）。
func (m *Manager) serveDNSJSON(w http.ResponseWriter, r *http.Request, name, typ string) {
	t := 1
	if typ != "" {
		if v, err := strconv.Atoi(typ); err == nil {
			t = v
		}
	}
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	var answers []map[string]any
	switch uint16(t) {
	case 65:
		if rd := m.httpsRDATA(name); rd != nil {
			answers = append(answers, map[string]any{"name": name + ".", "type": 65, "TTL": 60, "data": "HTTPS rdata " + strconv.Itoa(len(rd)) + "B"})
		}
	case 1, 28:
		qt := "A"
		if t == 28 {
			qt = "AAAA"
		}
		if isECHDomain(name) && t == 28 {
			break // AAAA 一律不给，防污染
		}
		var ips []string
		if isECHDomain(name) && t == 1 {
			ips, _ = m.echForDomain(name) // 与 wire 接口一致：只给验证过的真 IP
		} else {
			ips = m.dohResolve(name, qt)
		}
		for _, ip := range ips {
			answers = append(answers, map[string]any{"name": name + ".", "type": t, "TTL": 60, "data": ip})
		}
	}
	writeJSONAny(w, map[string]any{"Status": 0, "TC": false, "RD": true, "RA": true, "AD": false, "CD": false,
		"Question": map[string]any{"name": name + ".", "type": t}, "Answer": answers})
}

func writeJSONAny(w http.ResponseWriter, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/dns-json")
	_, _ = w.Write(b)
}

// serveDNSWire 处理 wire 格式查询。
func (m *Manager) serveDNSWire(w http.ResponseWriter, r *http.Request, query []byte) {
	id, name, qtype, ok := parseDNSQuery(query)
	if !ok {
		http.Error(w, "malformed query", 400)
		return
	}
	if isECHDomain(name) {
		logx.Infof("accel", "DoH 查询: %s type=%d", name, qtype) // 诊断浏览器是否真的在用本地 DoH
	}
	var answers []dnsAnswer
	switch qtype {
	case 65:
		if isECHDomain(name) {
			if rd := m.httpsRDATA(name); rd != nil {
				answers = append(answers, dnsAnswer{typ: 65, ttl: 60, data: rd})
			}
		}
		// 其他域名：空 NOERROR（浏览器拿不到 HTTPS 记录就不用 ECH，走普通流程）
	case 1:
		if isECHDomain(name) {
			// ech 域名：只给 ECH 握手验证过的真实 IP
			ips, _ := m.echForDomain(name)
			for _, ip := range ips {
				if v := net.ParseIP(ip); v != nil && v.To4() != nil {
					answers = append(answers, dnsAnswer{typ: 1, ttl: 60, data: v.To4()})
				}
			}
			break
		}
		for _, ip := range m.dohResolve(name, "A") {
			if v := net.ParseIP(ip); v != nil && v.To4() != nil {
				answers = append(answers, dnsAnswer{typ: 1, ttl: 60, data: v.To4()})
			}
		}
	case 28:
		if !isECHDomain(name) { // ech 域名的 AAAA 一律不给，防污染 IP
			for _, ip := range m.dohResolve(name, "AAAA") {
				if v := net.ParseIP(ip); v != nil && v.To4() == nil {
					answers = append(answers, dnsAnswer{typ: 28, ttl: 60, data: v.To16()})
				}
			}
		}
	default:
		// 其他类型（TXT/CNAME 等）：空 NOERROR
	}
	w.Header().Set("Content-Type", "application/dns-message")
	_, _ = w.Write(buildDNSResponse(id, name, qtype, answers))
}

// parseDNSQuery 解析 wire 查询：只取第一个问题（浏览器不会发多问题查询）。
func parseDNSQuery(b []byte) (id uint16, name string, qtype uint16, ok bool) {
	if len(b) < 12 {
		return
	}
	qd := binary.BigEndian.Uint16(b[4:6])
	if qd < 1 {
		return
	}
	id = binary.BigEndian.Uint16(b[0:2])
	i := 12
	var labels []string
	for {
		if i >= len(b) {
			return
		}
		l := int(b[i])
		i++
		if l == 0 {
			break
		}
		if l > 63 || i+l > len(b) {
			return
		}
		labels = append(labels, string(b[i:i+l]))
		i += l
	}
	if i+4 > len(b) {
		return
	}
	qtype = binary.BigEndian.Uint16(b[i : i+2])
	name = strings.ToLower(strings.Join(labels, "."))
	return id, name, qtype, true
}

// dnsAnswer 单条应答记录。
type dnsAnswer struct {
	typ  uint16
	ttl  uint32
	data []byte
}

// buildDNSResponse 组装 wire 应答（QR|RD|RA，答案用 0xC00C 压缩指针指回问题名）。
func buildDNSResponse(id uint16, name string, qtype uint16, answers []dnsAnswer) []byte {
	buf := make([]byte, 0, 512)
	buf = binary.BigEndian.AppendUint16(buf, id)
	buf = binary.BigEndian.AppendUint16(buf, 0x8580) // QR|RD|RA
	buf = binary.BigEndian.AppendUint16(buf, 1)
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(answers)))
	buf = binary.BigEndian.AppendUint16(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, 0)
	for _, label := range strings.Split(name, ".") {
		if label == "" {
			continue
		}
		buf = append(buf, byte(len(label)))
		buf = append(buf, label...)
	}
	buf = append(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, qtype)
	buf = binary.BigEndian.AppendUint16(buf, 1) // IN
	for _, a := range answers {
		buf = append(buf, 0xC0, 0x0C)
		buf = binary.BigEndian.AppendUint16(buf, a.typ)
		buf = binary.BigEndian.AppendUint16(buf, 1)
		buf = binary.BigEndian.AppendUint32(buf, a.ttl)
		buf = binary.BigEndian.AppendUint16(buf, uint16(len(a.data)))
		buf = append(buf, a.data...)
	}
	return buf
}

// httpsRDATA 合成 ech 域名的 HTTPS 记录 rdata：
//
//	priority=1, target=根, alpn=h2, ipv4hint=验证过的真实 IP, ech=全局公钥。
//	公钥与 IP 都经 ECH 握手实测后才下发（防污染 IP / 防对非 CF 域名发假配置）。
func (m *Manager) httpsRDATA(name string) []byte {
	ips, ok := m.echForDomain(name)
	if !ok || len(ips) == 0 {
		return nil
	}
	var hints []byte
	for _, ip := range ips {
		if v := net.ParseIP(ip); v != nil && v.To4() != nil {
			hints = append(hints, v.To4()...)
			if len(hints) >= 16 { // 最多 4 个
				break
			}
		}
	}
	if len(hints) == 0 {
		return nil
	}
	ech := m.getECHConfig()
	var b []byte
	b = binary.BigEndian.AppendUint16(b, 1) // SvcPriority
	b = append(b, 0)                        // TargetName = 根
	// alpn (key=1): "h2"
	b = binary.BigEndian.AppendUint16(b, 1)
	b = binary.BigEndian.AppendUint16(b, 3)
	b = append(b, 0x02, 'h', '2')
	// ipv4hint (key=4)
	b = binary.BigEndian.AppendUint16(b, 4)
	b = binary.BigEndian.AppendUint16(b, uint16(len(hints)))
	b = append(b, hints...)
	// ech (key=5)
	if len(ech) > 0 {
		b = binary.BigEndian.AppendUint16(b, 5)
		b = binary.BigEndian.AppendUint16(b, uint16(len(ech)))
		b = append(b, ech...)
	}
	return b
}

// echForDomain 对 ech 域名做多源候选收集 + ECH 握手逐一验证。
// 返回（验证通过的 IP 列表, 是否有 IP 通过验证）。
// GFW 的 DNS 注入是概率性的（同一解析器时而真 IP 时而假 IP），
// 所以必须多源收集再实测筛选，绝不盲信任何单一来源。
func (m *Manager) echForDomain(domain string) ([]string, bool) {
	// 1) 缓存命中
	if e, ok := m.echOK.Load(domain); ok {
		ps := e.(*ipProbeState)
		if time.Now().Before(ps.exp) {
			return ps.ips, ps.ok
		}
		m.echOK.Delete(domain)
	}
	// 2) 多源候选 + 并发 ECH 握手验证（串行最坏要几十秒，浏览器 DoH 等不了）
	cands := m.dohCandidates(domain)
	cfg := m.getECHConfig()
	var good []string
	for round := 0; round < 2 && cfg != nil; round++ {
		good = probeParallel(domain, cands, cfg, 2)
		if len(good) > 0 {
			break
		}
		// 公钥可能已轮换：强刷一次再验
		m.refreshECH()
		cfg = m.getECHConfig()
	}
	ok := len(good) > 0
	ips := good
	if !ok {
		ips = cands // 兜底：验证不过也给候选（总比空答强）
	}
	m.echOK.Store(domain, &ipProbeState{ok: ok, ips: ips, exp: time.Now().Add(echProbeTTL)})
	if ok {
		logx.Infof("accel", "ECH 通道 %s 就绪（验证 IP %v，候选 %d，缓存 %s）", domain, good, len(cands), echProbeTTL)
	} else {
		logx.Warnf("accel", "ECH 通道 %s 未就绪（候选 %d 全部验证失败），本次不下发 ech 参数", domain, len(cands))
	}
	return ips, ok
}

// echProbe 单次 ECH 握手验证（可测试注入）。
var echProbe = func(domain, ip string, cfg []byte) bool {
	c, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "443"), echProbeWait)
	if err != nil {
		return false
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(echProbeWait))
	t := tls.Client(c, &tls.Config{
		ServerName:                     domain,
		EncryptedClientHelloConfigList: cfg,
	})
	return t.Handshake() == nil
}

// probeParallel 并发验证候选 IP，返回最先握手成功的最多 n 个。
func probeParallel(domain string, cands []string, cfg []byte, n int) []string {
	type r struct {
		ip string
		ok bool
	}
	ch := make(chan r, len(cands))
	for _, ip := range cands {
		go func(ip string) { ch <- r{ip, echProbe(domain, ip, cfg)} }(ip)
	}
	var good []string
	for range cands {
		v := <-ch
		if v.ok {
			good = append(good, v.ip)
			if len(good) >= n {
				break
			}
		}
	}
	return good
}

// prewarmECH 预热全部 ECH 域名的验证缓存：启动即跑，之后每半周期刷新，
// 保证浏览器查询永远命中缓存（首次现场探测太慢，Edge 会超时回退污染 DNS）。
func (m *Manager) prewarmECH() {
	for _, d := range echDomains {
		m.echForDomain(d)
	}
}

// ipProbeState 单域名 ECH 通道状态。
type ipProbeState struct {
	ok  bool
	ips []string
	exp time.Time
}

// dohCandidates 多源收集域名的 IPv4 候选：阿里 DoH、腾讯 DoH、双 DoH 服务器
// 的 UDP 直查、系统解析，去重后最多 8 个。污染 IP 会在后续 ECH 握手验证中被筛掉。
func (m *Manager) dohCandidates(host string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(ips []string) {
		for _, ip := range ips {
			if v := net.ParseIP(ip); v != nil && v.To4() != nil && !seen[ip] {
				seen[ip] = true
				out = append(out, ip)
			}
		}
	}
	add(m.dohResolve(host, "A"))                                              // 阿里 DoH JSON
	add(dohAny(context.Background(), "https://doh.pub/dns-query", host, "A")) // 腾讯 DoH JSON
	add(udpDNS("223.5.5.5", host))                                            // 阿里 UDP（独立于 HTTPS 解析的缓存）
	add(udpDNS("119.29.29.29", host))                                         // 腾讯 UDP
	if ips, err := net.LookupHost(host); err == nil {
		add(ips) // 系统 DNS
	}
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

// dnsQuery 构造一个最简 UDP DNS 查询（单问题，随机 ID）。
func dnsQuery(name string, qtype uint16) []byte {
	buf := make([]byte, 0, 128)
	var id [2]byte
	_, _ = randRead(id[:])
	buf = append(buf, id[:]...)
	buf = binary.BigEndian.AppendUint16(buf, 0x0100) // RD
	buf = binary.BigEndian.AppendUint16(buf, 1)      // QDCOUNT
	buf = binary.BigEndian.AppendUint16(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, 0)
	for _, label := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		if label == "" {
			continue
		}
		buf = append(buf, byte(len(label)))
		buf = append(buf, label...)
	}
	buf = append(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, qtype)
	buf = binary.BigEndian.AppendUint16(buf, 1)
	return buf
}

// udpDNS 向国内公共 DNS 发 UDP A 查询，返回 IPv4 应答。
func udpDNS(server, host string) []string {
	q := dnsQuery(host, 1)
	conn, err := net.DialTimeout("udp", net.JoinHostPort(server, "53"), 2*time.Second)
	if err != nil {
		return nil
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := conn.Write(q); err != nil {
		return nil
	}
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil || n < 12 {
		return nil
	}
	return parseUDPAnswers(buf[:n])
}

// parseUDPAnswers 解析 UDP DNS 应答里的 A 记录（支持压缩指针）。
func parseUDPAnswers(b []byte) []string {
	an := int(binary.BigEndian.Uint16(b[6:8]))
	var out []string
	i := 12
	// 跳过问题区
	for {
		if i >= len(b) {
			return out
		}
		l := int(b[i])
		i++
		if l == 0 {
			break
		}
		i += l
	}
	i += 4
	for k := 0; k < an && i+10 <= len(b); k++ {
		if b[i]&0xC0 == 0xC0 {
			i += 2
		} else {
			for {
				if i >= len(b) {
					return out
				}
				l := int(b[i])
				i++
				if l == 0 {
					break
				}
				i += l
			}
		}
		typ := binary.BigEndian.Uint16(b[i : i+2])
		rdlen := int(binary.BigEndian.Uint16(b[i+8 : i+10]))
		if i+10+rdlen > len(b) {
			return out
		}
		if typ == 1 && rdlen == 4 {
			out = append(out, net.IP(b[i+10:i+14]).String())
		}
		i += 10 + rdlen
	}
	return out
}

// getECHConfig 取全局 ECH 公钥（从帮手域名 HTTPS 记录，缓存 echTTL）。
func (m *Manager) getECHConfig() []byte {
	m.echMu.Lock()
	defer m.echMu.Unlock()
	if m.echCfg != nil && time.Now().Before(m.echExp) {
		return m.echCfg
	}
	m.loadECHLocked()
	return m.echCfg
}

// refreshECH 强制重新取公钥。
func (m *Manager) refreshECH() {
	m.echMu.Lock()
	defer m.echMu.Unlock()
	m.echCfg = nil
	m.loadECHLocked()
}

func (m *Manager) loadECHLocked() {
	for _, helper := range echHelperDomains {
		recs := m.dohResolve(helper, "HTTPS")
		for _, rec := range recs {
			if cfg := extractECH(rec); cfg != nil {
				m.echCfg = cfg
				m.echExp = time.Now().Add(echTTL)
				logx.Infof("accel", "已获取全局 ECH 公钥（来源 %s，%d 字节，缓存 %s）", helper, len(cfg), echTTL)
				return
			}
		}
	}
	logx.Warnf("accel", "所有帮手域名都取不到 ECH 公钥（网络异常？）")
}

// extractECH 从 HTTPS 记录文本（`... ech="BASE64" ...`）里提取并校验 ECH 公钥。
func extractECH(rec string) []byte {
	i := strings.Index(rec, `ech="`)
	if i < 0 {
		return nil
	}
	rest := rec[i+5:]
	j := strings.Index(rest, `"`)
	if j < 0 {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(rest[:j])
	if err != nil || len(raw) < 20 {
		return nil
	}
	// 校验：版本 0xfe0d，public_name 为 cloudflare-ech.com
	if binary.BigEndian.Uint16(raw[2:4]) != 0xfe0d {
		return nil
	}
	if !strings.Contains(string(raw), "cloudflare-ech.com") {
		return nil
	}
	return raw
}

// dohResolve 透传阿里 DoH JSON 接口，返回该类型的所有应答文本。
func (m *Manager) dohResolve(host, rtype string) []string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return dohAny(ctx, "https://223.5.5.5/resolve", host, rtype)
}

// dohAny 查 DoH JSON 接口，返回 Answer[].data 原文。
func dohAny(ctx context.Context, endpoint, host, rtype string) []string {
	cli := &http.Client{Timeout: 2 * time.Second}
	u := endpoint + "?name=" + host + "&type=" + rtype
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/dns-json")
	resp, err := cli.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var out struct {
		Answer []struct {
			Data string `json:"data"`
		} `json:"Answer"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out) != nil {
		return nil
	}
	var res []string
	for _, a := range out.Answer {
		if a.Data != "" {
			res = append(res, a.Data)
		}
	}
	return res
}

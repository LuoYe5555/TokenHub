// 探针：验证 TLS ClientHello 分片能否绕过对 chatgpt.com 的 SNI 阻断。
// 用法: go run ./scripts/probe-sni <模式> [ip]
//
//	模式: plain | frag1 | fragN
//	  plain  = 正常 TLS 握手（对照组，预期被 RST）
//	  frag1  = ClientHello 拆成 1字节 + 剩余（两段发送）
//	  fragN  = ClientHello 拆成多个 8 字节小段
package main

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tokenhub/internal/accel"
	"tokenhub/internal/config"
)

// fragConn 首包分片包装：把第一个 Write（即 ClientHello）拆成多个 TCP 段发送。
type fragConn struct {
	net.Conn
	mode   string
	writes int
}

func (c *fragConn) Write(b []byte) (int, error) {
	c.writes++
	if c.writes > 1 || c.mode == "plain" {
		return c.Conn.Write(b)
	}
	if tc, ok := c.Conn.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
	}
	if c.mode == "frag1" {
		if _, err := c.Conn.Write(b[:1]); err != nil {
			return 0, err
		}
		time.Sleep(30 * time.Millisecond)
		_, err := c.Conn.Write(b[1:])
		return len(b), err
	}
	// fragN: 按 8 字节切段，逐段发送
	n := 0
	for len(b) > 0 {
		sz := 8
		if sz > len(b) {
			sz = len(b)
		}
		if _, err := c.Conn.Write(b[:sz]); err != nil {
			return n, err
		}
		b = b[sz:]
		n += sz
		time.Sleep(15 * time.Millisecond)
	}
	return n, nil
}

func try(mode string, ip string) {
	d := &net.Dialer{Timeout: 8 * time.Second}
	raw, err := d.Dial("tcp", ip+":443")
	if err != nil {
		fmt.Printf("[%s] TCP 连接失败: %v\n", mode, err)
		return
	}
	defer raw.Close()
	var conn net.Conn = raw
	if mode != "plain" {
		conn = &fragConn{Conn: raw, mode: mode}
	}
	t := tls.Client(conn, &tls.Config{ServerName: "chatgpt.com"})
	_ = raw.SetDeadline(time.Now().Add(12 * time.Second))
	if err := t.Handshake(); err != nil {
		fmt.Printf("[%s] TLS 握手失败: %v\n", mode, err)
		return
	}
	fmt.Printf("[%s] TLS 握手成功!\n", mode)
	if _, err := t.Write([]byte("GET / HTTP/1.1\r\nHost: chatgpt.com\r\nUser-Agent: Mozilla/5.0\r\nAccept: */*\r\nConnection: close\r\n\r\n")); err != nil {
		fmt.Printf("[%s] 请求发送失败: %v\n", mode, err)
		return
	}
	buf := make([]byte, 4096)
	n, _ := t.Read(buf)
	if n > 0 {
		line := buf[:n]
		for i, c := range line {
			if c == '\r' {
				line = line[:i]
				break
			}
		}
		fmt.Printf("[%s] 响应: %s\n", mode, string(line))
	} else {
		fmt.Printf("[%s] 无响应\n", mode)
	}
}

func main() {
	mode := "plain"
	ip := "104.18.32.47"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	if len(os.Args) > 2 {
		ip = os.Args[2]
	}
	if mode == "ech" {
		tryECH(ip)
		return
	}
	if mode == "ech3" {
		cfg := ""
		if len(os.Args) > 2 {
			cfg = os.Args[2]
		}
		echIP := ip
		if len(os.Args) > 3 {
			echIP = os.Args[3]
		}
		tryECH3(cfg, echIP)
		return
	}
	if mode == "e2e" {
		tryE2E()
		return
	}
	try(mode, ip)
}

// tryE2E 完整模拟浏览器：启动本地加速器 → DoH 查 A/HTTPS → 用返回的
// IP 和 ECH 公钥直连 chatgpt.com 握手 → 请求 /cdn-cgi/trace。
func tryE2E() {
	m := accel.New(&config.Config{DataDir: filepath.Join(os.TempDir(), "accel-e2e-test")})
	if err := m.Start(); err != nil {
		fmt.Printf("[e2e] 启动本地加速器失败: %v\n", err)
		return
	}
	defer m.Stop()
	fmt.Printf("[e2e] 本地加速器已启动，DoH=%s\n", accel.DoHURL)

	// 1) wire 查询 chatgpt.com A 记录
	ips := dohQuery("chatgpt.com", 1)
	fmt.Printf("[e2e] A 记录: %v\n", ips)
	if len(ips) == 0 {
		fmt.Println("[e2e] 拿不到 A 记录，中止")
		return
	}
	// 2) wire 查询 HTTPS 记录，抽 ech 参数
	ech := dohQueryECH("chatgpt.com")
	if ech == nil {
		fmt.Println("[e2e] HTTPS 记录里没有 ech 参数，中止")
		return
	}
	fmt.Printf("[e2e] 拿到 ech 公钥 %d 字节\n", len(ech))
	// 3) 直连 ECH 握手
	for _, ipstr := range ips {
		if v := net.ParseIP(ipstr); v == nil || v.To4() == nil {
			continue
		}
		raw, err := net.DialTimeout("tcp", net.JoinHostPort(ipstr, "443"), 8*time.Second)
		if err != nil {
			continue
		}
		_ = raw.SetDeadline(time.Now().Add(12 * time.Second))
		t := tls.Client(raw, &tls.Config{
			ServerName:                     "chatgpt.com",
			EncryptedClientHelloConfigList: ech,
		})
		if err := t.Handshake(); err != nil {
			fmt.Printf("[e2e] %s ECH 握手失败: %v\n", ipstr, err)
			raw.Close()
			continue
		}
		if _, err := t.Write([]byte("GET /cdn-cgi/trace HTTP/1.1\r\nHost: chatgpt.com\r\nUser-Agent: Mozilla/5.0\r\nAccept: */*\r\nConnection: close\r\n\r\n")); err == nil {
			b := make([]byte, 8192)
			n, _ := t.Read(b)
			s := string(b[:max(0, n)])
			if i := strings.Index(s, "sni="); i >= 0 {
				fmt.Printf("[e2e] %s 握手成功，trace: sni=%s\n", ipstr, s[i+4:min(i+40, n)])
			} else {
				fmt.Printf("[e2e] %s 握手成功，响应前 120 字节: %.120s\n", ipstr, s)
			}
		}
		raw.Close()
		return
	}
	fmt.Println("[e2e] 所有 IP 均握手失败")
}

// dohQuery 向本地 DoH 发 wire 查询，返回 A/AAAA 应答文本。
func dohQuery(name string, qtype uint16) []string {
	q := dnsQuery(name, qtype)
	u := accel.DoHURL + "?dns=" + base64.RawURLEncoding.EncodeToString(q)
	resp, err := http.Get(u)
	if err != nil {
		fmt.Printf("[e2e] DoH 请求失败: %v\n", err)
		return nil
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return parseDNSAnswers(b, qtype)
}

// dohQueryECH 向本地 DoH 查 HTTPS 记录并抽取 ech 参数。
func dohQueryECH(name string) []byte {
	q := dnsQuery(name, 65)
	u := accel.DoHURL + "?dns=" + base64.RawURLEncoding.EncodeToString(q)
	resp, err := http.Get(u)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	for _, rd := range parseDNSAnswers(b, 65) {
		// rdata: SvcPriority(2) + TargetName(变长) + SvcParams TLV(key 2B len 2B val)
		if len(rd) < 4 {
			continue
		}
		i := 2
		for { // 跳过 TargetName 标签
			if i >= len(rd) {
				break
			}
			l := int(rd[i])
			i++
			if l == 0 {
				break
			}
			i += l
		}
		for i+4 <= len(rd) {
			key := int(rd[i])<<8 | int(rd[i+1])
			ln := int(rd[i+2])<<8 | int(rd[i+3])
			if i+4+ln > len(rd) {
				break
			}
			if key == 5 {
				return []byte(rd[i+4 : i+4+ln])
			}
			i += 4 + ln
		}
	}
	return nil
}

// parseDNSAnswers 解析 wire 应答里的 rdata（hex 文本形式返回 A 记录 IP，HTTPS 原样字节）。
func parseDNSAnswers(b []byte, qtype uint16) []string {
	if len(b) < 12 {
		return nil
	}
	an := int(binary.BigEndian.Uint16(b[6:8]))
	var out []string
	i := 12
	// 跳过问题区
	for {
		if i >= len(b) {
			return nil
		}
		l := int(b[i])
		i++
		if l == 0 {
			break
		}
		i += l
	}
	i += 4
	for k := 0; k < an && i+12 <= len(b); k++ {
		// 名字压缩指针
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
		rdata := b[i+10 : i+10+rdlen]
		i += 10 + rdlen
		if typ != qtype {
			continue
		}
		switch typ {
		case 1:
			if len(rdata) == 4 {
				out = append(out, net.IP(rdata).String())
			}
		default:
			out = append(out, string(rdata))
		}
	}
	return out
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// tryECH3 用给定的 ECHConfigList（base64）对 chatgpt.com 做 ECH 握手。
func tryECH3(cfgB64, ip string) {
	ech, err := base64.StdEncoding.DecodeString(cfgB64)
	if err != nil {
		fmt.Printf("[ech3] 配置解码失败: %v\n", err)
		return
	}
	fmt.Printf("[ech3] 配置 %d 字节，握手 chatgpt.com@%s...\n", len(ech), ip)
	raw, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "443"), 8*time.Second)
	if err != nil {
		fmt.Printf("[ech3] TCP 连接失败: %v\n", err)
		return
	}
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(12 * time.Second))
	t := tls.Client(raw, &tls.Config{
		ServerName:                     "chatgpt.com",
		EncryptedClientHelloConfigList: ech,
	})
	if err := t.Handshake(); err != nil {
		fmt.Printf("[ech3] ECH 握手失败: %v\n", err)
		return
	}
	fmt.Printf("[ech3] 握手成功! ECHAccepted=%v\n", t.ConnectionState().ECHAccepted)
	if _, err := t.Write([]byte("GET /cdn-cgi/trace HTTP/1.1\r\nHost: chatgpt.com\r\nUser-Agent: Mozilla/5.0\r\nAccept: */*\r\nConnection: close\r\n\r\n")); err != nil {
		fmt.Printf("[ech3] 请求发送失败: %v\n", err)
		return
	}
	b := make([]byte, 8192)
	n2, _ := t.Read(b)
	if n2 > 0 {
		s := string(b[:n2])
		fmt.Printf("[ech3] 响应前 400 字节:\n%.400s\n", s)
	}
}

// ── ECH 模式：从权威 NS 拿真实 HTTPS 记录里的 ECH 配置，再带 ECH 握手 ──

// dnsQuery 构造一个最简 UDP DNS 查询（单问题）。
func dnsQuery(name string, qtype uint16) []byte {
	buf := make([]byte, 0, 128)
	var id [2]byte
	buf = append(buf, id[:]...)
	buf = binary.BigEndian.AppendUint16(buf, 0x0100) // RD
	buf = binary.BigEndian.AppendUint16(buf, 1)      // QDCOUNT
	buf = binary.BigEndian.AppendUint16(buf, 0)      // ANCOUNT
	buf = binary.BigEndian.AppendUint16(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, 0)
	for _, label := range splitName(name) {
		buf = append(buf, byte(len(label)))
		buf = append(buf, label...)
	}
	buf = append(buf, 0)
	buf = binary.BigEndian.AppendUint16(buf, qtype)
	buf = binary.BigEndian.AppendUint16(buf, 1)
	return buf
}

func splitName(name string) []string {
	var out []string
	cur := ""
	for _, c := range name {
		if c == '.' {
			out = append(out, cur)
			cur = ""
		} else {
			cur += string(c)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// parseECH 从 DNS 应答里解析第一条 HTTPS 记录的 ech svcparam（key=5），返回 ECHConfigList。
func parseECH(resp []byte) []byte {
	if len(resp) < 12 {
		return nil
	}
	qd := binary.BigEndian.Uint16(resp[4:6])
	an := binary.BigEndian.Uint16(resp[6:8])
	if qd != 1 || an == 0 {
		return nil
	}
	// 跳过问题区
	i := 12
	for {
		if i >= len(resp) {
			return nil
		}
		l := int(resp[i])
		i++
		if l == 0 {
			break
		}
		i += l
	}
	i += 4 // qtype + qclass
	// 第一条应答：名字（压缩指针或标签）
	if i >= len(resp) {
		return nil
	}
	if resp[i]&0xC0 == 0xC0 {
		i += 2
	} else {
		for {
			if i >= len(resp) {
				return nil
			}
			l := int(resp[i])
			i++
			if l == 0 {
				break
			}
			i += l
		}
	}
	if i+10 > len(resp) {
		return nil
	}
	rdlen := int(binary.BigEndian.Uint16(resp[i+8 : i+10]))
	rdata := resp[i+10 : i+10+rdlen]
	// svcparams TLV: key(2) len(2) value
	for len(rdata) >= 4 {
		key := binary.BigEndian.Uint16(rdata[0:2])
		ln := int(binary.BigEndian.Uint16(rdata[2:4]))
		if 4+ln > len(rdata) {
			break
		}
		if key == 5 { // ech
			return rdata[4 : 4+ln]
		}
		rdata = rdata[4+ln:]
	}
	return nil
}

func tryECH(ip string) {
	// 1) 走 TCP 向权威 NS 查 HTTPS 记录（UDP 会被 GFW 注入假应答，TCP 不会）
	q := dnsQuery("chatgpt.com", 65)
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "53"), 6*time.Second)
	if err != nil {
		fmt.Printf("[ech] 连权威 NS TCP:53 失败: %v\n", err)
		return
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(8 * time.Second))
	tcpq := binary.BigEndian.AppendUint16(nil, uint16(len(q)))
	if _, err := conn.Write(append(tcpq, q...)); err != nil {
		fmt.Printf("[ech] NS 查询发送失败: %v\n", err)
		return
	}
	var lbuf [2]byte
	if _, err := io.ReadFull(conn, lbuf[:]); err != nil {
		fmt.Printf("[ech] NS 应答长度读取失败: %v\n", err)
		return
	}
	resp := make([]byte, binary.BigEndian.Uint16(lbuf[:]))
	if _, err := io.ReadFull(conn, resp); err != nil {
		fmt.Printf("[ech] NS 应答读取失败: %v\n", err)
		return
	}
	ech := parseECH(resp)
	if ech == nil {
		fmt.Printf("[ech] 权威 NS 应答里没有 ech 参数（原始 hex 前 200 字节: %x）\n", resp[:min(len(resp), 200)])
		return
	}
	fmt.Printf("[ech] 拿到 ECHConfigList %d 字节: %s...\n", len(ech), hex.EncodeToString(ech[:min(len(ech), 16)]))

	// 2) ECH 握手（外层 SNI 会用 ECHConfig 里的 public_name）
	raw, err := net.DialTimeout("tcp", "104.18.32.47:443", 8*time.Second)
	if err != nil {
		fmt.Printf("[ech] TCP 连接失败: %v\n", err)
		return
	}
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(12 * time.Second))
	t := tls.Client(raw, &tls.Config{
		ServerName:                     "chatgpt.com",
		EncryptedClientHelloConfigList: ech,
	})
	if err := t.Handshake(); err != nil {
		fmt.Printf("[ech] ECH 握手失败: %v\n", err)
		return
	}
	fmt.Printf("[ech] 握手成功! ECH 已使用=%v\n", t.ConnectionState().ECHAccepted)
	if _, err := t.Write([]byte("GET / HTTP/1.1\r\nHost: chatgpt.com\r\nUser-Agent: Mozilla/5.0\r\nAccept: */*\r\nConnection: close\r\n\r\n")); err != nil {
		fmt.Printf("[ech] 请求发送失败: %v\n", err)
		return
	}
	b := make([]byte, 4096)
	n2, _ := t.Read(b)
	if n2 > 0 {
		line := b[:n2]
		for i, c := range line {
			if c == '\r' {
				line = line[:i]
				break
			}
		}
		fmt.Printf("[ech] 响应: %s\n", string(line))
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

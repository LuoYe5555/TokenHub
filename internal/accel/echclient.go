// ECH 出站 HTTP 传输：TokenHub 自己作为客户端访问被 SNI 阻断的官方域
// （api.openai.com / chatgpt.com 等）。
//
// 与本地 DoH 服务（doh.go，给浏览器用）共享同一套机制：多源收集候选 IP +
// ECH 握手逐一验证（echForDomain），请求时直连验证过的真实 Cloudflare IP，
// TLS ClientHello 携带 ECH 配置（外层 SNI=cloudflare-ech.com，GFW 不阻断），
// Cloudflare 解密内层 SNI 后转发给官方服务。
//
// 端到端 TLS 到官方服务器：不装证书、不解密、无境外中间节点——这不是代理，
// 是 TLS 隐私特性（RFC 9250 生态的标准能力，Chrome/Firefox 全局默认开启）。
// codex-mixin 2026-09-30 实测两个官方域名均接受 ECH；判活标准同为
// 「无凭据 GET /v1/models 得 401 = 通道可达」。
package accel

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	defMu      sync.RWMutex
	defaultMgr *Manager

	echTptMu sync.Mutex
	echTpts  = map[string]*http.Transport{} // host(小写) -> 复用连接池的传输
)

// SetDefault 注册进程级默认 Manager（main 启动时调用一次）。
// ECH 出站只需要它的 DoH 解析与公钥管理，与「网络加速」开关无关。
func SetDefault(m *Manager) {
	defMu.Lock()
	defaultMgr = m
	defMu.Unlock()
}

func defaultManager() *Manager {
	defMu.RLock()
	defer defMu.RUnlock()
	return defaultMgr
}

// IsECHDomain 判断 host 是否需要 ECH 出站通道（后缀匹配 openai.com/chatgpt.com 等）。
func IsECHDomain(host string) bool { return isECHDomain(host) }

// ECHTransport 返回指定 host 的 ECH 出站 HTTP Transport（按 host 缓存，连接池复用）。
// host 不属于 ECH 域名、或默认 Manager 未注册时返回 nil（调用方走普通传输）。
func ECHTransport(host string) *http.Transport {
	if !isECHDomain(host) {
		return nil
	}
	if defaultManager() == nil {
		return nil
	}
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	echTptMu.Lock()
	defer echTptMu.Unlock()
	if t, ok := echTpts[h]; ok {
		return t
	}
	m := defaultManager()
	t := &http.Transport{
		// 必须用 DialTLSContext（返回已完成 ECH 握手的 *tls.Conn）：
		// 走 DialContext 的话 Transport 会在外面再包一层 TLS，TLS 套 TLS 必挂。
		DialTLSContext:     m.echDialTLS(h),
		ForceAttemptHTTP2:  true,
		MaxIdleConns:       16,
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:    90 * time.Second,
	}
	echTpts[h] = t
	return t
}

// echDialTLS ECH 拨号：忽略系统 DNS，直连 echForDomain 验证过的真实 IP，
// TLS 握手携带 ECH 配置，返回已握手的 *tls.Conn（ALPN 协商 h2/http1.1）。
// 验证过的 IP 全部握手失败时按「公钥轮换」处理：
// 强刷公钥 + 重验 IP 再来一轮（与 echForDomain 的两轮探测同一策略）。
func (m *Manager) echDialTLS(host string) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network != "tcp" {
			return nil, fmt.Errorf("ECH 通道仅支持 tcp，收到 %s", network)
		}
		_, port, _ := net.SplitHostPort(addr)
		if port == "" {
			port = "443"
		}
		ips, _ := m.echForDomain(host)
		cfg := m.getECHConfig()
		if cfg == nil {
			return nil, errors.New("ECH 公钥未就绪（帮手域名全部不可达）")
		}
		var lastN int
		for round := 0; round < 2; round++ {
			lastN = len(ips)
			for _, ip := range ips {
				c, err := (&net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}).
					DialContext(ctx, "tcp", net.JoinHostPort(ip, port))
				if err != nil {
					continue
				}
				t := tls.Client(c, &tls.Config{
					ServerName:                     host,
					NextProtos:                     []string{"h2", "http/1.1"},
					EncryptedClientHelloConfigList: cfg,
				})
				if err := t.HandshakeContext(ctx); err != nil {
					c.Close()
					continue
				}
				return t, nil
			}
			// 本轮全败：公钥可能已轮换或 IP 缓存过期，强刷后重验
			m.refreshECH()
			cfg = m.getECHConfig()
			if cfg == nil {
				break
			}
			m.echOK.Delete(host) // 强制重新验证 IP
			ips, _ = m.echForDomain(host)
		}
		return nil, fmt.Errorf("ECH 直连 %s 失败（候选 IP %d 个全部握手未通过）", host, lastN)
	}
}

// exitproxy — 面板服用的带鉴权 socks5 出口代理。
//
// 场景：Pterodactyl 面板服（海外节点）只有一个对外端口，把它变成
// 本地 TokenHub ocProxies 的海外出口，给 opencode 渠道解锁地区限制。
//
// 安全约定：
//   - 强制 SOCKS5 用户名/密码鉴权（RFC 1929），无凭据一律拒绝——
//     这个端口暴露在公网，没有鉴权几小时内就会被扫描器吃干抹净；
//   - 只支持 CONNECT（TCP 出站），不开本地转发、不开 UDP；
//   - 并发上限 64，超出直接拒（面板服 4GB 内存够用就行）。
//
// 配置来源：-user/-pass/-listen 命令行参数优先，否则读 -config 指定的
// JSON（默认 ./proxy.json，与二进制同目录上传）。
package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"sync/atomic"
	"time"
)

// Config 与二进制一起上传的 proxy.json。
type Config struct {
	Listen  string `json:"listen"`
	User    string `json:"user"`
	Pass    string `json:"pass"`
	Backend string `json:"backend"` // 非空 = 复用模式：非 SOCKS5 流量转发到此（如本机论坛）
}

// maxConns 并发连接上限。
const maxConns = 64

// dialTimeout 上游拨号超时；建连后不设读写超时（SSE 长连接）。
const dialTimeout = 15 * time.Second

var (
	conns    atomic.Int64
	cfg      Config
	logEvery = log.New(os.Stdout, "", log.LstdFlags)
)

func main() {
	var cfgPath, listen, user, pass string
	flag.StringVar(&cfgPath, "config", "proxy.json", "配置文件路径（默认 ./proxy.json）")
	flag.StringVar(&listen, "listen", "", "监听地址，覆盖配置文件")
	flag.StringVar(&user, "user", "", "socks5 用户名，覆盖配置文件")
	flag.StringVar(&pass, "pass", "", "socks5 密码，覆盖配置文件")
	flag.Parse()

	if raw, err := os.ReadFile(cfgPath); err == nil {
		if err := json.Unmarshal(raw, &cfg); err != nil {
			log.Fatalf("配置文件 %s 解析失败: %v", cfgPath, err)
		}
	}
	if listen == "" {
		listen = cfg.Listen
	}
	if user == "" {
		user = cfg.User
	}
	if pass == "" {
		pass = cfg.Pass
	}
	if listen == "" {
		listen = ":23352"
	}
	if user == "" || pass == "" {
		log.Fatal("缺少鉴权凭据（-user/-pass 或 proxy.json），拒绝裸奔启动")
	}

	ln, err := net.Listen("tcp", listen)
	if err != nil {
		log.Fatalf("监听 %s 失败: %v", listen, err)
	}
	mode := "socks5"
	if cfg.Backend != "" {
		mode = "复用(socks5+" + cfg.Backend + ")"
	}
	logEvery.Printf("exitproxy 就绪: 监听 %s, 用户 %q, 模式 %s, 并发上限 %d", listen, user, mode, maxConns)
	for {
		conn, err := ln.Accept()
		if err != nil {
			logEvery.Printf("accept 失败: %v", err)
			time.Sleep(time.Second)
			continue
		}
		if conns.Load() >= maxConns {
			conn.Close()
			continue
		}
		go handle(conn, user, pass, cfg.Backend)
	}
}

// handle 单连接全流程：首字节嗅探分流 → 握手 → 鉴权 → CONNECT → 双向转发。
// 复用模式：首字节 0x05 是 SOCKS5 握手，其余（HTTP 方法字母等）转给 backend。
func handle(conn net.Conn, user, pass, backend string) {
	conns.Add(1)
	defer conns.Add(-1)
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(dialTimeout))
	head := make([]byte, 1)
	if _, err := io.ReadFull(conn, head); err != nil {
		return
	}
	if backend != "" && head[0] != 5 {
		upstream, err := net.DialTimeout("tcp", backend, dialTimeout)
		if err != nil {
			logEvery.Printf("backend %s 拨号失败: %v", backend, err)
			return
		}
		defer upstream.Close()
		upstream.Write(head)
		conn.SetDeadline(time.Time{})
		upstream.SetDeadline(time.Time{})
		relay(conn, upstream)
		return
	}

	if err := auth(conn, head[0], user, pass); err != nil {
		logEvery.Printf("鉴权失败 %s: %v", conn.RemoteAddr(), err)
		return
	}

	target, err := readConnect(conn)
	if err != nil {
		logEvery.Printf("CONNECT 解析失败 %s: %v", conn.RemoteAddr(), err)
		return
	}

	upstream, err := net.DialTimeout("tcp", target, dialTimeout)
	if err != nil {
		logEvery.Printf("出站 %s 失败: %v", target, err)
		replyConnect(conn, 5) // connection refused
		return
	}
	defer upstream.Close()

	if err := replyConnect(conn, 0); err != nil {
		return
	}
	conn.SetDeadline(time.Time{})
	upstream.SetDeadline(time.Time{})

	logEvery.Printf("隧道建立 %s -> %s", conn.RemoteAddr(), target)
	relay(conn, upstream)
	logEvery.Printf("隧道关闭 %s -> %s", conn.RemoteAddr(), target)
}

// auth SOCKS5 方法协商 + RFC 1929 用户名/密码鉴权。
// 只接受 0x02（user/pass）；客户端只肯裸连就按协议回 0xFF 拒绝。
// ver 是调用方已读出的协议版本字节。
func auth(conn net.Conn, ver byte, user, pass string) error {
	head := make([]byte, 1)
	if _, err := io.ReadFull(conn, head); err != nil {
		return err
	}
	if ver != 5 {
		return fmt.Errorf("协议版本 %d 不是 SOCKS5", ver)
	}
	methods := make([]byte, head[1])
	if _, err := io.ReadFull(conn, methods); err != nil {
		return err
	}
	supportsAuth := false
	for _, m := range methods {
		if m == 0x02 {
			supportsAuth = true
			break
		}
	}
	if !supportsAuth {
		conn.Write([]byte{5, 0xFF})
		return errors.New("客户端未提供 user/pass 鉴权方法")
	}
	if _, err := conn.Write([]byte{5, 0x02}); err != nil {
		return err
	}

	aver := make([]byte, 1)
	if _, err := io.ReadFull(conn, aver); err != nil {
		return err
	}
	if aver[0] != 1 {
		return fmt.Errorf("鉴权子协商版本 %d 不是 1", aver[0])
	}
	name, err := readLVPayload(conn)
	if err != nil {
		return err
	}
	pwd, err := readLVPayload(conn)
	if err != nil {
		return err
	}
	if string(name) != user || string(pwd) != pass {
		conn.Write([]byte{1, 1})
		return errors.New("用户名或密码错误")
	}
	if _, err := conn.Write([]byte{1, 0}); err != nil {
		return err
	}
	return nil
}

// readLVPayload 读一个 [1 字节长度][payload] 段。
func readLVPayload(conn net.Conn) ([]byte, error) {
	l := make([]byte, 1)
	if _, err := io.ReadFull(conn, l); err != nil {
		return nil, err
	}
	buf := make([]byte, int(l[0]))
	if _, err := io.ReadFull(conn, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// readConnect 解析 CONNECT 请求，返回目标 "host:port"。
func readConnect(conn net.Conn) (string, error) {
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return "", err
	}
	if head[0] != 5 {
		return "", fmt.Errorf("协议版本 %d 不是 SOCKS5", head[0])
	}
	if head[1] != 1 { // CONNECT only
		return "", errors.New("只支持 CONNECT，不支持 BIND/UDP")
	}
	var host string
	switch head[3] {
	case 1: // IPv4
		buf := make([]byte, 4)
		if _, err := io.ReadFull(conn, buf); err != nil {
			return "", err
		}
		host = net.IP(buf).String()
	case 3: // 域名
		buf, err := readLVPayload(conn)
		if err != nil {
			return "", err
		}
		host = string(buf)
	case 4: // IPv6
		buf := make([]byte, 16)
		if _, err := io.ReadFull(conn, buf); err != nil {
			return "", err
		}
		host = net.IP(buf).String()
	default:
		return "", fmt.Errorf("未知地址类型 %d", head[3])
	}
	port := make([]byte, 2)
	if _, err := io.ReadFull(conn, port); err != nil {
		return "", err
	}
	return net.JoinHostPort(host, fmt.Sprintf("%d", binary.BigEndian.Uint16(port))), nil
}

// replyConnect 回 CONNECT 应答；code 0 成功。
func replyConnect(conn net.Conn, code byte) error {
	// VER REP RSV ATYP(IPv4) BND.ADDR BND.PORT
	_, err := conn.Write([]byte{5, code, 0, 1, 0, 0, 0, 0, 0, 0})
	return err
}

// relay 双向转发，任一方向出错即整体断开。
func relay(down, up net.Conn) {
	done := make(chan struct{}, 2)
	go func() { io.Copy(up, down); done <- struct{}{} }()
	go func() { io.Copy(down, up); done <- struct{}{} }()
	<-done
}

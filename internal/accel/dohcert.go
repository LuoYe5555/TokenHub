package accel

// 本地 DoH 的 HTTPS 支持。
//
// 为什么需要证书：Edge/Chrome 的「安全 DNS」自定义模板实际只信任 https://，
// 填 http://127.0.0.1 会被静默忽略——而「安全 DNS」开着且指定源不可用时
// 浏览器所有解析都失败（表现为所有网站 DNS_PROBE_FINISHED_NXDOMAIN）。
// 解决：本地自签一张 10 年期证书（SAN=127.0.0.1/localhost），一键装入
// Windows 当前用户 Root 存储（certutil -user -addstore Root，会弹一次
// 系统确认框），之后浏览器信任 https://127.0.0.1:18688/dns-query。

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"tokenhub/internal/logx"
)

const (
	DoHTLSAddr = "127.0.0.1:18688" // 本地 DoH 的 HTTPS 监听
	DoHTLSURL  = "https://" + DoHTLSAddr + "/dns-query"
	certCN     = "TokenHubDoH" // 证书 CN（卸载时按它删除）
)

// certPaths 证书 PEM / 私钥 / DER(.cer，给 certutil 用) 的存放路径。
func (m *Manager) certPaths() (pemPath, keyPath, cerPath string) {
	dir := m.cfg.DataDir
	return filepath.Join(dir, "accel_doh.pem"),
		filepath.Join(dir, "accel_doh.key"),
		filepath.Join(dir, "accel_doh.cer")
}

// ensureDoHCert 加载已生成的证书；没有则现场生成（10 年期自签）。
func (m *Manager) ensureDoHCert() (tls.Certificate, error) {
	pemPath, keyPath, cerPath := m.certPaths()
	if cer, err := tls.LoadX509KeyPair(pemPath, keyPath); err == nil {
		return cer, nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(20261219),
		Subject:               pkix.Name{CommonName: certCN, Organization: []string{"TokenHub"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true, // 自签证书直接作为信任锚
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(pemPath, certPEM, 0o644); err != nil {
		return tls.Certificate{}, err
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return tls.Certificate{}, err
	}
	// DER .cer 给 certutil -addstore 用
	if err := os.WriteFile(cerPath, der, 0o644); err != nil {
		return tls.Certificate{}, err
	}
	logx.Infof("accel", "已生成本地 DoH 证书 %s（CN=%s，10 年期）", certCN, certCN)
	return tls.X509KeyPair(certPEM, keyPEM)
}

// InstallDoHCert 把证书装入当前用户 Root 存储。Windows 会弹出一次确认框，
// 用户点「是」即完成；无需管理员权限。
func (m *Manager) InstallDoHCert() error {
	_, _, cerPath := m.certPaths()
	if _, err := os.Stat(cerPath); err != nil {
		if _, err := m.ensureDoHCert(); err != nil {
			return fmt.Errorf("生成证书失败: %w", err)
		}
	}
	out, err := exec.Command("certutil", "-user", "-addstore", "Root", cerPath).CombinedOutput()
	if err != nil {
		// 已存在也当作成功（certutil 报重复时 err 仍为 nil 常见，稳妥兜底）
		if strings.Contains(string(out), certCN) {
			return nil
		}
		return fmt.Errorf("certutil -addstore: %s", strings.TrimSpace(string(out)))
	}
	logx.Infof("accel", "本地 DoH 证书已装入 Windows 用户 Root 存储（CN=%s）", certCN)
	return nil
}

// RemoveDoHCert 从用户 Root 存储移除证书（关闭加速或卸载时用）。
func (m *Manager) RemoveDoHCert() error {
	out, err := exec.Command("certutil", "-user", "-delstore", "Root", certCN).CombinedOutput()
	if err != nil {
		return fmt.Errorf("certutil -delstore: %s", strings.TrimSpace(string(out)))
	}
	m.certExp = time.Time{}
	return nil
}

// DoHCertInstalled 检查证书是否已装入用户 Root 存储（结果短缓存）。
func (m *Manager) DoHCertInstalled() bool {
	m.certMu.Lock()
	defer m.certMu.Unlock()
	if time.Now().Before(m.certExp) {
		return m.certCached
	}
	installed := false
	if out, err := exec.Command("certutil", "-user", "-store", "Root").CombinedOutput(); err == nil {
		installed = strings.Contains(string(out), certCN)
	}
	m.certCached = installed
	m.certExp = time.Now().Add(30 * time.Second)
	return installed
}

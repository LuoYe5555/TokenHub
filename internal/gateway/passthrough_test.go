// passthrough_test.go 凭据直通链路验证：未知官方 Key 形状的凭据应进入直通分支
// 而不是 401；TokenHub 钥匙形状（sk-th-）保持原有鉴权行为。
package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"tokenhub/internal/config"
)

func newPTGateway(t *testing.T) (*Gateway, *http.ServeMux) {
	t.Helper()
	cfg := config.Default()
	cfg.APIKey = "sk-th-0123456789abcdef01234567"
	g := New(cfg, nil, nil, nil)
	mux := http.NewServeMux()
	g.Register(mux)
	return g, mux
}

// 未知 sk- Key + /v1/tools/search：应进直通分支打到上游（假 Key 上游会拒，
// 但绝不能是 TokenHub 的「invalid_api_key」鉴权 401 文案）。
func TestPassthroughSearchReachUpstream(t *testing.T) {
	_, mux := newPTGateway(t)
	req := httptest.NewRequest("POST", "/v1/tools/search", nil)
	req.Header.Set("Authorization", "Bearer sk-deadbeefdeadbeefdeadbeefdeadbeef")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	body := rec.Body.String()
	if rec.Code == 401 && contains(body, "invalid_api_key") {
		t.Fatalf("直通分支未生效，被本地鉴权拦下: %s", body)
	}
	if rec.Code == 0 {
		t.Fatal("无响应")
	}
	// 无网络/假 Key 时可能是 502（连接失败）或 401（上游错误透传），都不该是本地 401 文案
	t.Logf("code=%d body=%.160s", rec.Code, body)
}

// /status 属于面板端点：直通 Key 不应放行。
func TestPassthroughBlockedOnPanelEndpoint(t *testing.T) {
	_, mux := newPTGateway(t)
	req := httptest.NewRequest("GET", "/status", nil)
	req.Header.Set("Authorization", "Bearer sk-deadbeefdeadbeefdeadbeefdeadbeef")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("面板端点应对直通 Key 返回 401，得到 %d", rec.Code)
	}
}

// TokenHub 主 Key 正常鉴权不受影响。
func TestMasterKeyStillWorks(t *testing.T) {
	g, mux := newPTGateway(t)
	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("Authorization", "Bearer "+g.cfg.APIKey)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("主 Key healthz 应 200，得到 %d", rec.Code)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

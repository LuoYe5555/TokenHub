// Package web 内嵌 Web 面板：账号管理、登录流、额度、日志、配置。
package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"tokenhub/internal/accel"
	"tokenhub/internal/autoslide"
	"tokenhub/internal/config"
	"tokenhub/internal/localimport"
	"tokenhub/internal/logx"
	"tokenhub/internal/plugins"
	"tokenhub/internal/pj"
	"tokenhub/internal/pool"
	"tokenhub/internal/pricing"
	"tokenhub/internal/provider"
	"tokenhub/internal/provider/custom"
	"tokenhub/internal/provider/qwen"
	"tokenhub/internal/provider/workbuddy"
	"tokenhub/internal/provider/zcode"
	"tokenhub/internal/scheduler"
	"tokenhub/internal/shares"
	"tokenhub/internal/store"
	"tokenhub/internal/traemigrate"
	"tokenhub/internal/traeswitch"
	"tokenhub/internal/tunnel"
	"tokenhub/internal/updater"
	"tokenhub/internal/usagelog"
)

// Panel 管理面板。
type Panel struct {
	cfg    *config.Config
	store  *store.Store
	pl     *pool.Pool
	sched  *scheduler.Scheduler
	shares *shares.Manager
	tunnel *tunnel.Manager
	accel  *accel.Manager
	ulog   *usagelog.Log
	prices *pricing.Table
	upd    *updater.Manager
	plugins *plugins.Manager // 插件系统（可为 nil：初始化失败不阻塞面板）
	pj     PJStatus       // 破甲状态源（gateway 在 main 里注入，可为 nil）
	pjAuto PJAutoAccessor // 破甲 auto 记忆的读取/重置（可为 nil）

	mu            sync.Mutex
	wbStates      map[string]string              // state → realm
	zcodeSess     map[string]*zcode.LoginSession // flowID → session
	trae          map[string]*traePending        // pendingID → pending
	traeCBStarted bool

	wvDispatch func(func()) // webview UI 线程派发器（窗口模式才非空）
	wvEval     func(string) // 在 webview 里执行 JS（须先 Dispatch）
	wvHwnd     uintptr      // 主窗口句柄（SendInput 前置聚焦）
}

// SetWebview 窗口模式下注入 webview 桥：自动领取撞到验证码时，
// 后端直接调起前端自动滑块流程，全程无需人工操作。
func (p *Panel) SetWebview(dispatch func(func()), eval func(string), hwnd uintptr) {
	p.mu.Lock()
	p.wvDispatch, p.wvEval, p.wvHwnd = dispatch, eval, hwnd
	p.mu.Unlock()
	if prov, ok := p.providerFor(store.PZCode).(*zcode.Provider); ok {
		prov.SetCaptchaTrigger(func() {
			if dispatch == nil || eval == nil {
				return
			}
			dispatch(func() { eval("window.zcAutoClaimPending && window.zcAutoClaimPending()") })
		})
	}
}

// handleZcodeSliderRect 前端把滑块 iframe 的屏幕物理坐标发过来，
// 后端用 SendInput 拟人拖拽（trusted 事件，风控视为真人）。
func (p *Panel) handleZcodeSliderRect(w http.ResponseWriter, r *http.Request) {
	var in struct {
		X1, Y1, X2, Y2 int
	}
	if err := readBody(r, &in); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if p.wvHwnd == 0 {
		writeErr(w, 400, "自动滑块仅窗口模式可用")
		return
	}
	autoslide.FocusWindow(p.wvHwnd)
	if err := autoslide.Drag(in.X1, in.Y1, in.X2, in.Y2); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

type traePending struct {
	machineID string
	deviceID  string
	apiHost   string
	state     string // pending | success | failed
	accountID string
	uid       string
	nickname  string
	errMsg    string
	createdAt time.Time
}

func NewPanel(cfg *config.Config, st *store.Store, pl *pool.Pool, sched *scheduler.Scheduler, sh *shares.Manager, tn *tunnel.Manager, ac *accel.Manager, ul *usagelog.Log, prices *pricing.Table) *Panel {
	p := &Panel{
		cfg: cfg, store: st, pl: pl, sched: sched, shares: sh, tunnel: tn, accel: ac, ulog: ul, prices: prices,
		wbStates:  map[string]string{},
		zcodeSess: map[string]*zcode.LoginSession{},
		trae:      map[string]*traePending{},
	}
	// 插件系统：启动即加载已装插件；数据面给插件读模型目录
	p.plugins, _ = plugins.NewManager(cfg.DataDir)
	if p.plugins != nil {
		p.plugins.DataFn = func() any {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			out := map[string]any{}
			for prov, infos := range p.pl.AllModels(ctx) {
				list := make([]map[string]any, 0, len(infos))
				for _, mi := range infos {
					list = append(list, map[string]any{"id": mi.ID, "name": mi.Name})
				}
				out[prov] = list
			}
			return out
		}
	}
	return p
}

func randHex32() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// providerFor 取提供商接口。
func (p *Panel) providerFor(name string) provider.Provider {
	return p.pl.Provider(name)
}

func (p *Panel) poolModels(ctx context.Context) map[string][]provider.ModelInfo {
	return p.pl.AllModels(ctx)
}

// Register 挂载面板路由。
func (p *Panel) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", p.serveIndex)
	mux.HandleFunc("GET /app.js", p.serveAppJS)
	mux.HandleFunc("GET /captcha.js", p.serveCaptchaJS)
	mux.HandleFunc("GET /favicon.svg", p.serveFavicon)
	mux.HandleFunc("GET /icons/{name}", p.serveIcon)

	api := func(path string, h http.HandlerFunc) {
		mux.HandleFunc(path, p.withPanelAuth(h))
	}
	api("GET /api/panel/overview", p.handleOverview)
	api("GET /api/panel/logs", p.handleLogs)
	api("GET /api/panel/logs/stream", p.handleLogStream)
	api("GET /api/panel/models", p.handleModels)
	api("POST /api/panel/checkin-pass", p.handleCheckinPass)
	api("POST /api/panel/refresh-quotas", p.handleRefreshQuotas)
	api("POST /api/panel/refresh-tokens", p.handleRefreshTokens)
	api("GET /api/panel/config", p.handleGetConfig)
	api("POST /api/panel/config", p.handleSaveConfig)
	api("GET /api/panel/accel", p.handleAccelStatus)
	api("POST /api/panel/accel", p.handleAccelToggle)
	api("POST /api/panel/accel/cert", p.handleAccelCertInstall)
	api("GET /api/panel/pj/status", p.handlePJStatus)
	api("POST /api/panel/pj/reset", p.handlePJReset)
	api("POST /api/panel/pj/auto/delete", p.handlePJAutoDelete)

	api("POST /api/panel/account", p.handleAccountAdd)
	api("PATCH /api/panel/account/{id}", p.handleAccountPatch)
	api("POST /api/panel/custom/test", p.handleCustomTest)
	api("DELETE /api/panel/account/{id}", p.handleAccountDelete)
	api("POST /api/panel/account/{id}/quota", p.handleAccountQuota)
	api("GET /api/panel/account/{id}/quota-raw", p.handleAccountQuotaRaw)
	api("POST /api/panel/account/{id}/checkin", p.handleAccountCheckin)
	api("POST /api/panel/account/{id}/refresh", p.handleAccountRefresh)
	api("GET /api/panel/account/{id}/refresh-token", p.handleGetRefreshToken)
	api("POST /api/panel/account/{id}/switch-trae", p.handleAccountSwitchTrae)
	api("POST /api/panel/account/{id}/capture-trae", p.handleAccountCaptureTrae)
	api("POST /api/panel/account/{id}/migrate-sessions", p.handleMigrateSessions)
	api("GET /api/panel/trae/migrate-status", p.handleMigrateStatus)
	api("GET /api/panel/trae/dbkey", p.handleGetDBKey)
	api("POST /api/panel/trae/dbkey", p.handleSetDBKey)

	api("POST /api/panel/login/workbuddy", p.handleWBLoginStart)
	api("GET /api/panel/login/workbuddy/poll", p.handleWBLoginPoll)
	api("POST /api/panel/login/trae", p.handleTraeLoginStart)
	api("GET /api/panel/login/trae/poll", p.handleTraeLoginPoll)
	api("POST /api/panel/login/trae/callback", p.handleTraeLoginCallback)
	api("POST /api/panel/login/zcode", p.handleZcodeLoginStart)
	api("GET /api/panel/login/zcode/poll", p.handleZcodeLoginPoll)
	api("POST /api/panel/qwen/browser/start", p.handleQwenBrowserStart)
	api("GET /api/panel/qwen/browser/poll", p.handleQwenBrowserPoll)
	api("POST /api/panel/qwen/verify/start", p.handleQwenVerifyStart)
	api("GET /api/panel/qwen/verify/poll", p.handleQwenVerifyPoll)
	api("POST /api/panel/ds/browser/start", p.handleDSBrowserStart)
	api("GET /api/panel/ds/browser/poll", p.handleDSBrowserPoll)

	// 千问风控回调：请求被 WAF punish 时把验证页地址记进账号，
	// 面板千问卡片随即出现「🛡 过验证」按钮
	qwen.OnPunish = func(acctID, punishURL string) {
		_ = p.store.Mutate(acctID, func(a *store.Account) {
			if a.Extra == nil {
				a.Extra = map[string]string{}
			}
			if a.Extra["punishURL"] != punishURL {
				logx.Warnf("qwen", "账号 %s 触发风控验证：面板卡片已提供「过验证」入口", a.ID)
			}
			a.Extra["punishURL"] = punishURL
		})
	}
	api("POST /api/panel/import-local/workbuddy", p.handleImportLocalWB)
	api("POST /api/panel/import/workbuddy-file", p.handleImportWBSwitch)
	api("POST /api/panel/import-local/trae", p.handleImportLocalTrae)
	api("POST /api/panel/import-local/zcode", p.handleZcodeImportLocal)
	api("POST /api/panel/zcode/import-local", p.handleZcodeImportLocal)
	api("GET /api/panel/zcode/plans", p.handleZcodePlans)
	api("GET /api/panel/zcode/pending", p.handleZcodePending)
	api("GET /api/panel/usage-summary", p.handleUsageSummary)
	api("POST /api/panel/zcode/claim", p.handleZcodeClaim)
	api("GET /api/panel/zcode/captcha-config", p.handleZcodeCaptchaConfig)
	api("POST /api/panel/zcode/slider-rect", p.handleZcodeSliderRect)

	// 公网分享（隧道）与分享钥匙
	api("POST /api/panel/tunnel/start", p.handleTunnelStart)
	api("POST /api/panel/tunnel/stop", p.handleTunnelStop)
	api("GET /api/panel/tunnel/status", p.handleTunnelStatus)
	api("GET /api/panel/shares", p.handleSharesList)
	api("POST /api/panel/shares", p.handleShareCreate)
	api("PATCH /api/panel/shares/{id}", p.handleSharePatch)
	api("DELETE /api/panel/shares/{id}", p.handleShareDelete)
	api("GET /api/panel/usage", p.handleUsageList)
	api("GET /api/panel/usage/stats", p.handleUsageStats)
	api("GET /api/panel/prices", p.handlePricesList)
	api("POST /api/panel/prices/refresh", p.handlePricesRefresh)
	api("GET /api/panel/update", p.handleUpdateStatus)
	api("POST /api/panel/update/check", p.handleUpdateCheck)

	// 插件系统
	api("GET /api/panel/plugins", p.handlePluginsList)
	api("GET /api/panel/plugins/market", p.handlePluginsMarket)
	api("POST /api/panel/plugins/install-local", p.handlePluginsInstallLocal)
	api("POST /api/panel/plugins/install-github", p.handlePluginsInstallGitHub)
	api("POST /api/panel/plugins/install-builtin", p.handlePluginsInstallBuiltin)
	api("POST /api/panel/plugins/toggle", p.handlePluginsToggle)
	api("POST /api/panel/plugins/uninstall", p.handlePluginsUninstall)
	api("POST /api/panel/plugins/{id}/rpc", p.handlePluginsRPC)
	// 插件卡片页静态资源（只服务 installed/<id>/ui/ 下白名单扩展名）
	mux.HandleFunc("GET /plugins-assets/{id}/{path...}", p.servePluginAssets)
}

// ── 模型价格页 ──

// handlePricesList 全量价格表（价格页展示/搜索用）。
func (p *Panel) handlePricesList(w http.ResponseWriter, r *http.Request) {
	if p.prices == nil {
		writeJSON(w, map[string]any{"models": []any{}, "updatedAt": 0, "rate": 7.2, "count": 0})
		return
	}
	up, rate, count := p.prices.Meta()
	writeJSON(w, map[string]any{"models": p.prices.All(), "updatedAt": up, "rate": rate, "count": count})
}

// handlePricesRefresh 手动立即刷新价格表（至少每日一更新由后台循环保证）。
func (p *Panel) handlePricesRefresh(w http.ResponseWriter, r *http.Request) {
	if p.prices == nil {
		writeErr(w, 500, "价格表未启用")
		return
	}
	if err := p.prices.Refresh(r.Context()); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	up, rate, count := p.prices.Meta()
	writeJSON(w, map[string]any{"ok": true, "updatedAt": up, "rate": rate, "count": count})
}

// ── 自动更新 ──

// ── 破甲 ──

// handlePJStatus 破甲运行状态：开关、策略、策略清单、生效范围、各提供商是否会被注入、
// auto 模式已记忆的策略。设置页顶部的「当前状态」就是它。
func (p *Panel) handlePJStatus(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{
		"enabled":    p.cfg.PJEnabled,
		"mode":       p.cfg.PJMode,
		"scope":      p.cfg.PJScope,
		"active":     p.cfg.PJOn(),
		"strategies": pj.Strategies(),
		"providers":  map[string]bool{},
	}
	for _, name := range config.AllProviders() {
		out["providers"].(map[string]bool)[name] = p.cfg.PJOn() &&
			(p.cfg.PJScope != config.PJScopeOllama || name == store.POllama)
	}
	if p.pj != nil {
		if snap := p.pj.PJStatusSnapshot(); snap != nil {
			out["gateway"] = snap
		}
	}
	if p.pjAuto != nil {
		out["auto"] = p.pjAuto.PJAutoSnapshot()
	}
	writeJSON(w, out)
}

// handlePJReset 清空 auto 模式的记忆，让下一次请求重新探测。
func (p *Panel) handlePJReset(w http.ResponseWriter, r *http.Request) {
	if p.pjAuto != nil {
		if err := p.pjAuto.PJAutoReset(); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	logx.Infof("panel", "破甲 auto 记忆已清空，下次请求将重新探测")
	writeJSON(w, map[string]any{"ok": true})
}

// handlePJAutoDelete 删除单个模型的 auto 记忆（面板自动记忆表格的「清除」按钮）。
// 模型名取 ?model= 查询参数，也兼容 {"model":"..."} JSON body。
func (p *Panel) handlePJAutoDelete(w http.ResponseWriter, r *http.Request) {
	model := strings.TrimSpace(r.URL.Query().Get("model"))
	if model == "" {
		var req struct {
			Model string `json:"model"`
		}
		if b, err := io.ReadAll(io.LimitReader(r.Body, 4096)); err == nil && json.Unmarshal(b, &req) == nil {
			model = strings.TrimSpace(req.Model)
		}
	}
	if model == "" {
		writeErr(w, 400, "missing model")
		return
	}
	if p.pjAuto != nil {
		if err := p.pjAuto.PJAutoDelete(model); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	logx.Infof("panel", "破甲 auto：已删除模型 %s 的记忆", model)
	writeJSON(w, map[string]any{"ok": true})
}

// SetUpdater 注入更新器（main 启动时调用）。
func (p *Panel) SetUpdater(u *updater.Manager) { p.upd = u }

// PJStatus 破甲状态的只读视图（由 gateway 实现，避免 web ↔ gateway 互相依赖）。
type PJStatus interface {
	PJStatusSnapshot() map[string]any
}

// PJAutoAccessor 破甲 auto 记忆的读取/重置/单条删除（由 gateway 实现）。
type PJAutoAccessor interface {
	PJAutoSnapshot() map[string]string
	PJAutoReset() error
	PJAutoDelete(model string) error
}

// SetPJ 注入破甲状态源与 auto 记忆（main 启动时调用）。
func (p *Panel) SetPJ(st PJStatus, auto PJAutoAccessor) {
	p.pj, p.pjAuto = st, auto
}

func (p *Panel) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	st := map[string]any{
		"version":  config.AppVersion,
		"commit":   config.GitCommit,
		"enabled":  p.cfg.AutoUpdate,
		"upToDate": false,
	}
	if p.upd != nil {
		s := p.upd.Status()
		st["latest"] = s.Latest
		st["checkedAt"] = s.CheckedAt
		st["lastState"] = s.LastState
		st["lastMsg"] = s.LastMsg
		st["upToDate"] = s.LastState == "up_to_date"
	}
	writeJSON(w, st)
}

// handleUpdateCheck 手动触发检查；?apply=1 时发现新版本直接下载替换并重启。
func (p *Panel) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	if p.upd == nil {
		writeErr(w, 500, "更新器未启用")
		return
	}
	apply := r.URL.Query().Get("apply") == "1"
	st := p.upd.CheckNow(apply)
	writeJSON(w, map[string]any{
		"latest": st.Latest, "checkedAt": st.CheckedAt,
		"lastState": st.LastState, "lastMsg": st.LastMsg,
	})
}

// ── 公网分享（隧道） ──

func (p *Panel) handleTunnelStart(w http.ResponseWriter, r *http.Request) {
	_ = p.tunnel.Start()
	st, url, errMsg := p.tunnel.Status()
	writeJSON(w, map[string]any{"state": st, "url": url, "error": errMsg})
}

func (p *Panel) handleTunnelStop(w http.ResponseWriter, r *http.Request) {
	p.tunnel.Stop()
	st, url, errMsg := p.tunnel.Status()
	writeJSON(w, map[string]any{"state": st, "url": url, "error": errMsg})
}

func (p *Panel) handleTunnelStatus(w http.ResponseWriter, r *http.Request) {
	st, url, errMsg := p.tunnel.Status()
	writeJSON(w, map[string]any{"state": st, "url": url, "error": errMsg})
}

// ── 分享钥匙 ──

func (p *Panel) handleSharesList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"shares": p.shares.All()})
}

// handleUsageList 用量日志（分页，新在前）。?page=1&page_size=50
func (p *Panel) handleUsageList(w http.ResponseWriter, r *http.Request) {
	if p.ulog == nil {
		writeJSON(w, map[string]any{"entries": []any{}, "total": 0, "page": 1, "pageSize": 15})
		return
	}
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("page_size"))
	if page < 1 {
		page = 1
	}
	if size < 10 || size > 200 {
		size = 15
	}
	all := p.ulog.List(0)
	total := len(all)
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	entries := all[start:end]
	if entries == nil {
		entries = []usagelog.Entry{}
	}
	writeJSON(w, map[string]any{"entries": entries, "total": total, "page": page, "pageSize": size})
}

// handleUsageStats 近 N 天按日×模型用量统计（趋势图/环形图用）。
func (p *Panel) handleUsageStats(w http.ResponseWriter, r *http.Request) {
	if p.ulog == nil {
		writeJSON(w, map[string]any{"days": []any{}, "models": []any{}, "total": 0})
		return
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	st := p.ulog.Stats(days)
	rate := 7.2
	if p.prices != nil {
		rate = p.prices.Rate()
	}
	writeJSON(w, map[string]any{
		"days": st.Days, "models": st.Models, "total": st.Total,
		"reqs": st.Reqs, "savedTotal": st.SavedTotal, "cost": st.Cost, "rate": rate,
	})
}

func (p *Panel) handleShareCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name      string                       `json:"name"`
		Providers map[string]*shares.ProvShare `json:"providers"`
	}
	if err := readBody(r, &in); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	s, err := p.shares.Create(strings.TrimSpace(in.Name), in.Providers)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	logx.Infof("panel", "创建分享钥匙 %s", s.Name)
	writeJSON(w, s)
}

func (p *Panel) handleSharePatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in struct {
		Enabled   *bool                        `json:"enabled"`
		Name      *string                      `json:"name"`
		Providers map[string]*shares.ProvShare `json:"providers"`
	}
	if err := readBody(r, &in); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	err := p.shares.Update(id, func(s *shares.Share) {
		if in.Enabled != nil {
			s.Enabled = *in.Enabled
		}
		if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
			s.Name = strings.TrimSpace(*in.Name)
		}
		for k, v := range in.Providers {
			if v == nil {
				continue
			}
			ps := s.Prov[k]
			if ps == nil {
				ps = &shares.ProvShare{Enabled: v.Enabled, Limit: v.Limit}
			} else {
				ps.Enabled = v.Enabled
				ps.Limit = v.Limit
			}
			// 模型白名单：nil 或空数组都视为不限
			ps.Models = v.Models
			s.Prov[k] = ps
		}
	})
	if err != nil {
		writeErr(w, 404, "分享钥匙不存在")
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (p *Panel) handleShareDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := p.shares.Delete(id); err != nil {
		writeErr(w, 404, "分享钥匙不存在")
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

// withPanelAuth 回环访问免鉴权，非回环要求 Bearer key。
func (p *Panel) withPanelAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		addr := r.RemoteAddr
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			host = addr
		}
		loopback := host == "127.0.0.1" || host == "::1" || strings.HasPrefix(host, "::ffff:127.")
		if loopback {
			next(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			key := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			// 兼容「Key · 兼容版」：_ 归一化为 - 再比对（与网关 authorize 同规则）
			if key == p.cfg.APIKey || strings.ReplaceAll(key, "_", "-") == p.cfg.APIKey {
				next(w, r)
				return
			}
		}
		writeErr(w, 401, "需要面板密钥")
	}
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": msg})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func readBody(r *http.Request, v any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, v)
}

// ── 静态资源 ──

func (p *Panel) serveIndex(w http.ResponseWriter, r *http.Request) {
	// app.js 引用带构建版本号：exe 更新后 URL 变化，WebView 强制拉新 JS，杜绝旧脚本缓存
	html := strings.ReplaceAll(string(indexHTML), "{{APPVER}}", config.GitCommit+"-"+config.AppVersion)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(html))
}

func (p *Panel) serveAppJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(appJS)
}

func (p *Panel) serveFavicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write([]byte(faviconSVG))
}

// ── 总览 / 日志 / 模型 / 配置 ──

type provSummary struct {
	Accounts int     `json:"accounts"`
	Active   int     `json:"active"`
	Remain   float64 `json:"remain"`
	Total    float64 `json:"total"`
	Unit     string  `json:"unit,omitempty"`
}

func (p *Panel) handleOverview(w http.ResponseWriter, r *http.Request) {
	accounts := p.store.All()
	sums := map[string]*provSummary{}
	for _, name := range config.AllProviders() {
		sums[name] = &provSummary{}
	}
	for _, a := range accounts {
		s := sums[a.Provider]
		if s == nil {
			continue
		}
		s.Accounts++
		if a.Enabled && !a.Dead {
			s.Active++
		}
		if a.LastQuota != nil {
			s.Remain += a.LastQuota.Remain
			s.Total += a.LastQuota.Total
			if s.Unit == "" {
				s.Unit = a.LastQuota.Unit
			}
		}
	}
	// 各客户端软件版本（总览卡片展示用；空串=未检测到）。
	// WorkBuddy 优先显示本机桌面客户端真实版本，读不到回退 API 模拟版本常量。
	wbVer := localimport.WorkBuddyLocalVersion()
	if wbVer == "" {
		wbVer = workbuddy.ClientVersion()
	}
	writeJSON(w, map[string]any{
		"app":      config.AppName,
		"version":  config.AppVersion,
		"apiKey":   p.cfg.APIKey,
		"host":     p.cfg.Host,
		"port":     p.cfg.Port,
		"accounts": accounts,
		"summary":  sums,
		"localIP":  localIP(),
		"clientVersions": map[string]string{
			store.PWorkBuddy: wbVer,
			store.PTrae:      localimport.TraeLocalVersion(),
			store.PZCode:     zcode.AppVersion(),
		},
		// 页面跑在内嵌 WebView 里（而非外部浏览器）时才允许自动滑块
		"webviewWindow": p.wvDispatch != nil,
	})
}

func localIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()

	return conn.LocalAddr().(*net.UDPAddr).IP.String()
}

func (p *Panel) handleLogs(w http.ResponseWriter, r *http.Request) {
	n := 300
	if v := r.URL.Query().Get("n"); v != "" {
		fmt.Sscanf(v, "%d", &n)
	}
	writeJSON(w, map[string]any{"entries": logx.Last(n)})
}

func (p *Panel) handleLogStream(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, 500, "stream unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	ch := logx.Subscribe()
	defer logx.Unsubscribe(ch)
	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case e := <-ch:
			raw, _ := json.Marshal(e)
			fmt.Fprintf(w, "data: %s\n\n", raw)
			fl.Flush()
		}
	}
}

func (p *Panel) handleModels(w http.ResponseWriter, r *http.Request) {
	// ?fresh=1 绕过 60s 缓存强制重打上游（面板「刷新」按钮）
	if r.URL.Query().Get("fresh") == "1" {
		p.pl.InvalidateModels()
	}
	writeJSON(w, map[string]any{"models": p.poolModels(r.Context())})
}

func (p *Panel) handleCheckinPass(w http.ResponseWriter, r *http.Request) {
	// 同步等待一轮签到完成（前端按钮显示进行中）；超时兜底防止请求悬挂。
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	p.sched.RunCheckinPass(ctx, true)
	writeJSON(w, map[string]any{"done": true})
}

func (p *Panel) handleRefreshQuotas(w http.ResponseWriter, r *http.Request) {
	// 同步等待全部额度刷新完成再返回，前端拿到响应时快照已落库。
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	p.sched.RunQuotaRefresh(ctx)
	writeJSON(w, map[string]any{"done": true})
}

// refreshTokResult 单账号批量刷新结果。
type refreshTokResult struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Err  string `json:"error,omitempty"`
}

// handleRefreshTokens 批量刷新全部账号 token（refreshToken 优先，缺失/失效回退本机同步）。
// 已停用账号跳过；凭据失效（Dead）的账号也尝试——本机同步成功即复活。
func (p *Panel) handleRefreshTokens(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	accts := p.store.All()
	sem := make(chan struct{}, 3) // 并发 3，与额度刷新一致
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]refreshTokResult, 0, len(accts))
	for _, acct := range accts {
		if !acct.Enabled {
			continue // 用户手动停用的不碰
		}
		prov := p.providerFor(acct.Provider)
		if prov == nil {
			continue
		}
		// 无 refreshToken 且提供商不支持本机同步 → 无刷新途径，跳过
		if acct.RefreshToken == "" {
			if _, ok := prov.(provider.LocalSyncer); !ok {
				continue
			}
		}
		wg.Add(1)
		go func(a *store.Account) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			err := p.pl.RefreshAccount(ctx, a)
			mu.Lock()
			defer mu.Unlock()
			res := refreshTokResult{ID: a.ID, Name: a.DisplayedName(), OK: err == nil}
			if err != nil {
				res.Err = err.Error()
			} else {
				if a.Dead { // 凭据已恢复，复活账号
					a.Dead = false
					a.DeadReason = ""
				}
				_ = p.store.Upsert(a)
			}
			results = append(results, res)
		}(acct)
	}
	wg.Wait()
	okN, failN := 0, 0
	for _, res := range results {
		if res.OK {
			okN++
		} else {
			failN++
		}
	}
	writeJSON(w, map[string]any{"results": results, "ok": okN, "failed": failN})
}

func (p *Panel) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, p.cfg)
}

func (p *Panel) handleSaveConfig(w http.ResponseWriter, r *http.Request) {
	var in map[string]any
	if err := readBody(r, &in); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	// 不允许通过面板修改数据目录
	delete(in, "DataDir")
	raw, _ := json.Marshal(in)
	if err := json.Unmarshal(raw, p.cfg); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	p.cfg.Normalize()
	if err := p.cfg.Save(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	logx.Infof("panel", "配置已保存（部分项重启后生效）")
	writeJSON(w, map[string]any{"ok": true})
}

// handleAccelStatus 网络加速状态。
func (p *Panel) handleAccelStatus(w http.ResponseWriter, r *http.Request) {
	st := map[string]any{"enabled": p.cfg.Accel}
	if p.accel != nil {
		for k, v := range p.accel.Status() {
			st[k] = v
		}
	}
	writeJSON(w, st)
}

// handleAccelToggle 网络加速开关：启停本地代理 + 接管/还原系统代理，
// 并把开关持久化（下次启动按此状态自启）。
func (p *Panel) handleAccelToggle(w http.ResponseWriter, r *http.Request) {
	if p.accel == nil {
		writeErr(w, 503, "加速模块不可用")
		return
	}
	var in struct {
		On bool `json:"on"`
	}
	if err := readBody(r, &in); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if in.On {
		if err := p.accel.Start(); err != nil {
			writeErr(w, 500, "加速代理启动失败: "+err.Error())
			return
		}
		if err := p.accel.EnableSystemProxy(true); err != nil {
			writeErr(w, 500, "系统代理设置失败: "+err.Error())
			return
		}
		logx.Infof("panel", "网络加速已开启（系统代理接管中）")
	} else {
		if err := p.accel.EnableSystemProxy(false); err != nil {
			logx.Warnf("panel", "系统代理还原失败: %v", err)
		}
		p.accel.Stop()
		logx.Infof("panel", "网络加速已关闭")
	}
	p.cfg.Accel = in.On
	if err := p.cfg.Save(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "status": p.accel.Status()})
}

// handleAccelCertInstall 一键安装本地 DoH 证书（Windows 会弹确认框，用户点「是」）。
func (p *Panel) handleAccelCertInstall(w http.ResponseWriter, r *http.Request) {
	if p.accel == nil {
		writeErr(w, 503, "加速模块不可用")
		return
	}
	if err := p.accel.InstallDoHCert(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

// ── 账号 CRUD ──

func (p *Panel) handleAccountAdd(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Provider     string            `json:"provider"`
		Realm        string            `json:"realm"`
		AccessToken  string            `json:"accessToken"`
		RefreshToken string            `json:"refreshToken"`
		UID          string            `json:"uid"`
		Nickname     string            `json:"nickname"`
		ExpiresAt    int64             `json:"expiresAt"`
		Extra        map[string]string `json:"extra"`
	}
	if err := readBody(r, &in); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if in.Provider != store.PWorkBuddy && in.Provider != store.PTrae && in.Provider != store.PZCode && in.Provider != store.PQwen && in.Provider != store.PCustom && in.Provider != store.PDeepSeek {
		writeErr(w, 400, "provider 必须是 workbuddy / trae / zcode / qwen / deepseek / custom")
		return
	}
	if in.Provider == store.PCustom {
		if err := validateCustomExtra(in.Extra); err != "" {
			writeErr(w, 400, err)
			return
		}
		if strings.TrimSpace(in.AccessToken) == "" {
			writeErr(w, 400, "外部 API 需要填写 API Key")
			return
		}
	} else if strings.TrimSpace(in.AccessToken) == "" && strings.TrimSpace(in.RefreshToken) == "" {
		writeErr(w, 400, "accessToken / refreshToken 至少填一个")
		return
	}
	acct := &store.Account{
		ID:           store.NewID(),
		Provider:     in.Provider,
		Realm:        in.Realm,
		UID:          in.UID,
		Nickname:     in.Nickname,
		AccessToken:  strings.TrimSpace(in.AccessToken),
		RefreshToken: strings.TrimSpace(in.RefreshToken),
		ExpiresAt:    in.ExpiresAt,
		Enabled:      true,
		CreatedAt:    time.Now().Unix(),
		Extra:        in.Extra,
	}
	// 千问网页版令牌无独立刷新凭据：RT 缺省时用 AT 顶上，
	// 让「刷新token」按钮走 Refresh()（令牌有效性校验）而非报"需要重新登录"。
	if in.Provider == store.PQwen && acct.RefreshToken == "" {
		acct.RefreshToken = acct.AccessToken
	}
	if err := p.store.Upsert(acct); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	logx.Infof("panel", "手动导入 %s 账号 %s", in.Provider, acct.DisplayedName())
	writeJSON(w, map[string]any{"ok": true, "id": acct.ID})
}

// validateCustomExtra 校验外部 API 账号字段；通过返回空串，否则返回错误消息。
func validateCustomExtra(extra map[string]string) string {
	if extra == nil || strings.TrimSpace(extra["customBaseURL"]) == "" {
		return "外部 API 需要填写接口地址（Base URL）"
	}
	slug := strings.ToLower(strings.TrimSpace(extra["customSlug"]))
	if slug != "" {
		for _, c := range slug {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return "模型前缀只能用小写字母 / 数字 / 中划线"
			}
		}
		if slug == store.PCustom || slug == "ext" {
			return "该模型前缀是保留名，换一个"
		}
	}
	return ""
}

// handleCustomTest 外部 API 连通性测试：返回上游模型列表（面板「测试连接」按钮用）。
func (p *Panel) handleCustomTest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		BaseURL string `json:"baseURL"`
		APIKey  string `json:"apiKey"`
		Style   string `json:"style"`
	}
	if err := readBody(r, &in); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if strings.TrimSpace(in.BaseURL) == "" {
		writeErr(w, 400, "接口地址不能为空")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	style := strings.TrimSpace(in.Style)
	if style != "anthropic" {
		style = "openai"
	}
	acct := &store.Account{AccessToken: strings.TrimSpace(in.APIKey)}
	acct.ExtraSet(store.ExtraCustomBaseURL, in.BaseURL)
	acct.ExtraSet(store.ExtraCustomStyle, style)
	prov := custom.New(p.cfg)
	list, err := prov.Models(ctx, acct)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	ids := make([]string, 0, len(list))
	for _, m := range list {
		ids = append(ids, m.ID)
	}
	writeJSON(w, map[string]any{"ok": true, "models": ids})
}

func (p *Panel) handleAccountPatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in struct {
		Enabled  *bool             `json:"enabled"`
		Nickname *string           `json:"nickname"`
		Extra    map[string]string `json:"extra"`
	}
	if err := readBody(r, &in); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	err := p.store.Mutate(id, func(a *store.Account) {
		if in.Enabled != nil {
			a.Enabled = *in.Enabled
			if a.Enabled {
				a.Dead = false
				a.DeadReason = ""
				a.CooldownUntil = 0
			}
		}
		if in.Nickname != nil {
			a.Nickname = strings.TrimSpace(*in.Nickname)
		}
		// 外部 API 账号允许编辑配置（地址 / Key / 类型 / 模型 / 前缀）
		if a.Provider == store.PCustom && len(in.Extra) > 0 {
			for _, k := range []string{store.ExtraCustomBaseURL, store.ExtraCustomStyle, store.ExtraCustomModels, store.ExtraCustomSlug} {
				if v, ok := in.Extra[k]; ok {
					a.ExtraSet(k, strings.TrimSpace(v))
				}
			}
			if in.Extra["apiKey"] != "" {
				a.AccessToken = strings.TrimSpace(in.Extra["apiKey"])
			}
			// 配置变了，之前的失效/冷却状态作废
			a.Dead = false
			a.DeadReason = ""
			a.CooldownUntil = 0
			a.CooldownReason = ""
		}
	})
	if err != nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (p *Panel) handleAccountDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := p.store.Delete(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (p *Panel) handleAccountQuota(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	acct := p.store.Get(id)
	if acct == nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	prov := p.providerFor(acct.Provider)
	if prov == nil {
		writeErr(w, 400, "提供商不可用")
		return
	}
	snap, err := prov.Quota(r.Context(), acct)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	_ = p.store.Mutate(id, func(a *store.Account) { a.LastQuota = snap })
	writeJSON(w, snap)
}

// handleAccountQuotaRaw 返回 ZCode 账号额度相关上游接口的原始响应（诊断用）。
func (p *Panel) handleAccountQuotaRaw(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	acct := p.store.Get(id)
	if acct == nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	prov, ok := p.providerFor(store.PZCode).(*zcode.Provider)
	if !ok || acct.Provider != store.PZCode {
		writeErr(w, 400, "仅支持 ZCode 账号")
		return
	}
	writeJSON(w, prov.RawQuotaSources(r.Context(), acct))
}

func (p *Panel) handleAccountCheckin(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	acct := p.store.Get(id)
	if acct == nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	prov := p.providerFor(acct.Provider)
	if prov == nil {
		writeErr(w, 400, "提供商不可用")
		return
	}
	already, msg, err := prov.Checkin(r.Context(), acct)
	// Checkin 内部可能补了 deviceId（9004 根因），无论成败都落库
	if did := acct.ExtraGet(store.ExtraTraeDeviceID); did != "" {
		_ = p.store.Mutate(id, func(a *store.Account) { a.ExtraSet(store.ExtraTraeDeviceID, did) })
	}
	result := map[string]any{"already": already, "msg": msg}
	if err != nil {
		result["error"] = err.Error()
	} else {
		today := time.Now().Format("2006-01-02")
		_ = p.store.Mutate(id, func(a *store.Account) {
			a.LastCheckinAt = time.Now().Unix()
			a.LastCheckinMsg = msg
			if acct.Provider != store.PZCode {
				a.LastCheckinDay = today
			}
		})
		if snap, qerr := prov.Quota(r.Context(), acct); qerr == nil {
			_ = p.store.Mutate(id, func(a *store.Account) { a.LastQuota = snap })
		}
	}
	writeJSON(w, result)
}

// handleGetRefreshToken 返回账号的 refreshToken（供用户复制导出）。
// 面板仅监听本机/局域网，凭据不暴露公网（安全红线）。
func (p *Panel) handleGetRefreshToken(w http.ResponseWriter, r *http.Request) {
	acct := p.store.Get(r.PathValue("id"))
	if acct == nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	writeJSON(w, map[string]any{"refreshToken": acct.RefreshToken})
}

// saveTraeSnapshot 把本机 Trae 当前登录信封存进账号（会话入库，切换来回不丢）。
// UID 双方都有且不一致时报错；账号无 UID 时直接存（信封为准）。
func (p *Panel) saveTraeSnapshot(target *store.Account, snap *traeswitch.Snapshot) error {
	if snap == nil || snap.Auth == "" {
		return fmt.Errorf("本机 Trae 未登录（storage.json 无登录信封）")
	}
	if target.UID != "" && snap.UID != "" && snap.UID != target.UID {
		return fmt.Errorf("本机 Trae 当前登录的不是该账号（uid %s），请先用「抓会话」或重新导入", snap.UID)
	}
	_ = p.store.Mutate(target.ID, func(a *store.Account) {
		a.ExtraSet(store.ExtraTraeAuthEnvelope, snap.Auth)
		if snap.Ent != "" {
			a.ExtraSet(store.ExtraTraeEntEnvelope, snap.Ent)
		}
		if snap.Server != "" {
			a.ExtraSet(store.ExtraTraeServerEnvelope, snap.Server)
		}
		if snap.Token != "" {
			a.AccessToken = snap.Token
			if a.UID == "" {
				a.UID = snap.UID
			}
			a.Dead = false
			a.DeadReason = ""
		}
	})
	return nil
}

// handleAccountCaptureTrae 把本机 Trae 当前登录会话抓取进指定账号（信封 + 最新 token）。
func (p *Panel) handleAccountCaptureTrae(w http.ResponseWriter, r *http.Request) {
	acct := p.store.Get(r.PathValue("id"))
	if acct == nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	if acct.Provider != store.PTrae {
		writeErr(w, 400, "仅支持 Trae 账号")
		return
	}
	snap, err := traeswitch.SnapshotIDE()
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	if err := p.saveTraeSnapshot(acct, snap); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	logx.Infof(store.PTrae, "账号 %s 已抓取本机 Trae 登录会话", acct.DisplayedName())
	writeJSON(w, map[string]any{"ok": true})
}

// handleAccountSwitchTrae 一键把本机 Trae 客户端切换为指定账号登录。
// 流程：先快照当前 IDE 登录（会话入库；池里没有就自动补一条），再写目标账号信封并重启 IDE。
func (p *Panel) handleAccountSwitchTrae(w http.ResponseWriter, r *http.Request) {
	acct := p.store.Get(r.PathValue("id"))
	if acct == nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	if acct.Provider != store.PTrae {
		writeErr(w, 400, "仅支持 Trae 账号")
		return
	}
	snap, err := traeswitch.SnapshotIDE()
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	// 切换前保存当前登录会话（会话不丢的关键一步）
	if snap.Auth != "" && snap.UID != "" && snap.UID != acct.UID {
		matched := false
		for _, a := range p.store.ByProvider(store.PTrae) {
			if a.UID == snap.UID {
				if err := p.saveTraeSnapshot(a, snap); err == nil {
					matched = true
				}
				break
			}
		}
		if !matched {
			// 池里没有当前 IDE 登录的账号 → 自动补一条（与「从本机导入」同语义，不碰 refreshToken）
			na := &store.Account{
				ID: store.NewID(), Provider: store.PTrae, Realm: "cn",
				UID: snap.UID, AccessToken: snap.Token, Enabled: true,
				CreatedAt: time.Now().Unix(),
			}
			na.ExtraSet(store.ExtraTraeAuthEnvelope, snap.Auth)
			if snap.Ent != "" {
				na.ExtraSet(store.ExtraTraeEntEnvelope, snap.Ent)
			}
			if snap.Server != "" {
				na.ExtraSet(store.ExtraTraeServerEnvelope, snap.Server)
			}
			if snap.Host != "" {
				na.ExtraSet(store.ExtraTraeAPIHost, snap.Host)
			}
			_ = p.store.Upsert(na)
			logx.Infof(store.PTrae, "切换前自动入库当前 Trae 登录: uid %s", snap.UID)
		}
	}
	if snap.UID != "" && snap.UID == acct.UID {
		// 目标账号就是当前登录：仅刷新其信封快照，不重启
		if err := p.saveTraeSnapshot(acct, snap); err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "already": true})
		return
	}
	machineID, err := traeswitch.Apply(acct)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	_ = p.store.Upsert(acct) // machineId 已回写
	pre := machineID
	if len(pre) > 8 {
		pre = pre[:8]
	}
	logx.Infof(store.PTrae, "本机 Trae 已切换为账号 %s（machineId %s…）", acct.DisplayedName(), pre)
	writeJSON(w, map[string]any{"ok": true, "machineId": machineID})
}

// handleMigrateSessions 启动 Trae AI 会话迁移（异步，进度走 migrate-status 轮询）。
// 把本机 Trae 当前登录账号的全部 AI 会话迁给指定账号（需 SQLCipher 密钥，见面板设置）。
func (p *Panel) handleMigrateSessions(w http.ResponseWriter, r *http.Request) {
	acct := p.store.Get(r.PathValue("id"))
	if acct == nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	if acct.Provider != store.PTrae {
		writeErr(w, 400, "仅支持 Trae 账号")
		return
	}
	if acct.UID == "" {
		writeErr(w, 400, "该账号缺少 uid，无法作为迁移目标")
		return
	}
	var in struct {
		Key string `json:"key"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&in)
	if err := traemigrate.StartMigrate(acct, p.cfg.DataDir, in.Key); err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "started": true})
}

// handleMigrateStatus 迁移任务进度（前端 1s 轮询渲染日志）。
func (p *Panel) handleMigrateStatus(w http.ResponseWriter, r *http.Request) {
	running, logs, result := traemigrate.JobStatus()
	writeJSON(w, map[string]any{"running": running, "logs": logs, "result": result})
}

// handleGetDBKey 返回数据库密钥配置状态（只回尾4位，不回全量）。
func (p *Panel) handleGetDBKey(w http.ResponseWriter, r *http.Request) {
	k := traemigrate.LoadDBKey(p.cfg.DataDir)
	hint := ""
	if k != "" {
		hint = "…" + k[len(k)-4:]
	}
	writeJSON(w, map[string]any{"set": k != "", "hint": hint})
}

// handleSetDBKey 保存 Trae AI 库 SQLCipher 密钥（64 位 hex）。
func (p *Panel) handleSetDBKey(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&in); err != nil {
		writeErr(w, 400, "参数错误")
		return
	}
	if err := traemigrate.SaveDBKey(p.cfg.DataDir, in.Key); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

// UsageAccount 用量页单账号额度行。
type UsageAccount struct {
	ID        string               `json:"id"`
	Provider  string               `json:"provider"`
	Nickname  string               `json:"nickname"`
	Plan      string               `json:"plan,omitempty"`
	Total     float64              `json:"total"`
	Used      float64              `json:"used"`
	Remain    float64              `json:"remain"`
	Unit      string               `json:"unit,omitempty"`
	UpdatedAt int64                `json:"updatedAt,omitempty"`
	Parts     []store.QuotaPart    `json:"parts,omitempty"`
	Quota     *store.QuotaSnapshot `json:"-"`
}

// handleUsageSummary 用量页数据：各账号额度 + 最近调用按调用方/提供商/模型聚合。
func (p *Panel) handleUsageSummary(w http.ResponseWriter, r *http.Request) {
	// 账号额度（取最近快照）
	var accounts []UsageAccount
	for _, st := range p.pl.Status() {
		if st.Quota == nil {
			continue
		}
		q := st.Quota
		accounts = append(accounts, UsageAccount{
			ID: st.ID, Provider: st.Provider, Nickname: st.Nickname,
			Plan: q.Plan, Total: q.Total, Used: q.Used, Remain: q.Remain,
			Unit: q.Unit, UpdatedAt: q.UpdatedAt, Parts: q.Parts,
		})
	}
	if accounts == nil {
		accounts = []UsageAccount{}
	}
	// 最近调用量（usagelog 环形缓冲，最多 500 条）
	entries := p.ulog.List(0)
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	weekStart := now.Unix() - 7*86400
	// 今日卡片用持久化台账（不受环形缓冲 500 条裁剪影响，跨重启保留）；
	// 近 7 天仍按缓冲内条目聚合（只作趋势参考）。
	var todayTokens, todayReqs int64
	var cacheRead, cacheWrite, cacheIn float64
	if td := p.ulog.Today(); td.Day == now.Format("2006-01-02") {
		todayTokens, todayReqs = td.Tokens, td.Reqs
		cacheRead, cacheWrite = float64(td.CacheRead), float64(td.CacheWrite)
		cacheIn = float64(td.InTokens + td.CacheRead + td.CacheWrite)
	}
	cacheHit := 0.0
	if cacheIn > 0 {
		cacheHit = cacheRead / cacheIn
	}
	type agg struct {
		Tokens   int64 `json:"tokens"`
		Requests int64 `json:"requests"`
		Ok       int64 `json:"ok"`
	}
	var week agg
	byCaller := map[string]*agg{}
	byProvider := map[string]*agg{}
	byModel := map[string]*agg{}
	get := func(m map[string]*agg, k string) *agg {
		if m[k] == nil {
			m[k] = &agg{}
		}
		return m[k]
	}
	for _, e := range entries {
		if !e.Ok {
			continue
		}
		a := agg{Tokens: e.TotalTokens, Requests: 1, Ok: 1}
		if e.Time >= todayStart {
			week.Tokens += a.Tokens
			week.Requests++
		}
		if e.Time >= weekStart {
			week.Tokens += a.Tokens
			week.Requests++
		}
		caller := e.Caller
		if caller == "" {
			caller = "owner"
		}
		*get(byCaller, caller) = agg{get(byCaller, caller).Tokens + a.Tokens, get(byCaller, caller).Requests + 1, 0}
		*get(byProvider, e.Provider) = agg{get(byProvider, e.Provider).Tokens + a.Tokens, get(byProvider, e.Provider).Requests + 1, 0}
		*get(byModel, e.Model) = agg{get(byModel, e.Model).Tokens + a.Tokens, get(byModel, e.Model).Requests + 1, 0}
	}
	var totalReqs, totalOk int64
	for _, e := range entries {
		totalReqs++
		if e.Ok {
			totalOk++
		}
	}
	// map → 有序切片（按 tokens 降序）
	type row struct {
		Key      string `json:"key"`
		Tokens   int64  `json:"tokens"`
		Requests int64  `json:"requests"`
	}
	toRows := func(m map[string]*agg) []row {
		out := []row{}
		for k, v := range m {
			out = append(out, row{k, v.Tokens, v.Requests})
		}
		for i := 0; i < len(out); i++ {
			for j := i + 1; j < len(out); j++ {
				if out[j].Tokens > out[i].Tokens {
					out[i], out[j] = out[j], out[i]
				}
			}
		}
		return out
	}
	// 总请求数来自持久台账（按天×模型累计，跨重启保留、无 500 条上限）；
	// 环形缓冲里的 totalReqs/tracked 仅作最近明细参考。
	allTokens, allReqs, allCost := p.ulog.AllTime()
	writeJSON(w, map[string]any{
		"accounts": accounts,
		"tokens": map[string]any{
			"today": todayTokens, "todayReqs": todayReqs, "week": week.Tokens,
			"cacheHit": cacheHit, "cacheRead": int64(cacheRead), "cacheWrite": int64(cacheWrite),
			"requests": totalReqs, "ok": totalOk, "tracked": len(entries),
			"allTokens": allTokens, "allReqs": allReqs, "costAll": allCost,
		},
		"byCaller":   toRows(byCaller),
		"byProvider": toRows(byProvider),
		"byModel":    toRows(byModel),
	})
}

func (p *Panel) handleAccountRefresh(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	acct := p.store.Get(id)
	if acct == nil {
		writeErr(w, 404, "账号不存在")
		return
	}
	if p.providerFor(acct.Provider) == nil {
		writeErr(w, 400, "提供商不可用")
		return
	}
	// 统一刷新策略：refreshToken 优先，缺失/失效时回退本机客户端同步
	if err := p.pl.RefreshAccount(r.Context(), acct); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	_ = p.store.Upsert(acct)
	writeJSON(w, map[string]any{"ok": true, "expiresAt": acct.ExpiresAt})
}

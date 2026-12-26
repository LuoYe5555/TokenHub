// TokenHub — 把 Trae / WorkBuddy(CodeBuddy) / ZCode 的额度转换为本地 OpenAI / Anthropic 兼容 API。
// 仅限个人自用：请在自己的账号内使用，勿用于商业用途。
package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"tokenhub/internal/accel"
	"tokenhub/internal/config"
	"tokenhub/internal/gateway"
	"tokenhub/internal/localimport"
	"tokenhub/internal/logx"
	"tokenhub/internal/pool"
	"tokenhub/internal/pricing"
	"tokenhub/internal/provider/custom"
	"tokenhub/internal/provider/deepseek"
	"tokenhub/internal/provider/free"
	"tokenhub/internal/provider/ollama"
	"tokenhub/internal/provider/opencode"
	"tokenhub/internal/provider/qwen"
	"tokenhub/internal/provider/trae"
	"tokenhub/internal/provider/workbuddy"
	"tokenhub/internal/provider/zcode"
	"tokenhub/internal/scheduler"
	"tokenhub/internal/shares"
	"tokenhub/internal/store"
	"tokenhub/internal/tunnel"
	"tokenhub/internal/updater"
	"tokenhub/internal/usagelog"
	"tokenhub/internal/web"
)

func main() {
	exePath, _ := os.Executable()
	defaultData := filepath.Join(filepath.Dir(exePath), "data")
	dataDir := flag.String("data", defaultData, "数据目录（config / accounts / logs）")
	host := flag.String("host", "", "监听地址（覆盖配置）")
	port := flag.Int("port", 0, "监听端口（覆盖配置）")
	noWindow := flag.Bool("no-window", false, "不打开窗口（纯后台服务）")
	noBrowser := flag.Bool("no-browser", false, "同 -no-window（兼容旧参数）")
	forceBrowser := flag.Bool("browser", false, "强制在系统浏览器打开面板")
	showVersion := flag.Bool("version", false, "显示版本")
	flag.Parse()

	if *showVersion {
		fmt.Println(config.AppName, config.AppVersion, config.GitCommit)
		return
	}

	cfg, err := config.Load(*dataDir)
	if err != nil {
		winFatal("TokenHub 启动失败", "配置加载失败: "+err.Error())
		return
	}
	if *host != "" {
		cfg.Host = *host
	}
	if *port > 0 {
		cfg.Port = *port
	}
	logx.InitFile(filepath.Join(*dataDir, "logs"))

	st, err := store.Load(*dataDir)
	if err != nil {
		winFatal("TokenHub 启动失败", "账号存储加载失败: "+err.Error())
		return
	}

	// 提供商与账号池
	pl := pool.New(cfg, st)
	pl.Register(workbuddy.New(cfg))
	pl.Register(trae.New(cfg))
	pl.Register(zcode.New(cfg))
	pl.Register(qwen.New(cfg))
	pl.Register(ollama.New(cfg))
	pl.Register(custom.New(cfg))
	pl.Register(free.New(cfg))
	pl.Register(opencode.New(cfg))
	pl.Register(deepseek.New(cfg))
	// 免凭据 provider 的伪账号同步创建（不能放 goroutine：启动头几秒
	// AllModels 若查不到账号会用 SeedModels 兜底并被 60s 缓存钉住）
	if len(st.ByProvider(store.POllama)) == 0 {
		_ = st.Upsert(&store.Account{
			ID: store.NewID(), Provider: store.POllama, Nickname: "本机 Ollama",
			Enabled: true, CreatedAt: time.Now().Unix(),
		})
	}
	if len(st.ByProvider(store.PFree)) == 0 {
		_ = st.Upsert(&store.Account{
			ID: store.NewID(), Provider: store.PFree, Nickname: "Kilo 免费池",
			Enabled: true, CreatedAt: time.Now().Unix(),
		})
	}
	if len(st.ByProvider(store.POpencode)) == 0 {
		_ = st.Upsert(&store.Account{
			ID: store.NewID(), Provider: store.POpencode, Nickname: "OpenCode 免费档",
			Enabled: true, CreatedAt: time.Now().Unix(),
		})
	}
	zcode.WarmAppVersion()

	// 启动即扫描本机已登录的客户端账号（静默导入，按 uid 去重）
	go func() {
		added := map[string]int{}
		added[store.PWorkBuddy] = localimport.AddAllUnique(st, store.PWorkBuddy, localimport.WorkBuddyLocal())
		added[store.PTrae] = localimport.AddAllUnique(st, store.PTrae, localimport.TraeLocal())
		if accts := zcodeReadLocalAccounts(); len(accts) > 0 {
			added[store.PZCode] = localimport.AddAllUnique(st, store.PZCode, accts)
		}
		if n := added[store.PWorkBuddy] + added[store.PTrae] + added[store.PZCode]; n > 0 {
			logx.Infof("import", "本机自动导入完成: workbuddy +%d, trae +%d, zcode +%d",
				added[store.PWorkBuddy], added[store.PTrae], added[store.PZCode])
		}
	}()

	// 调度器（签到 / 领取 / 刷新）
	sched := scheduler.New(cfg, st, pl)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sched.Start(ctx)

	// 网关 + 分享钥匙 + 用量日志
	sh, err := shares.Load(*dataDir)
	if err != nil {
		winFatal("TokenHub 启动失败", "分享钥匙加载失败: "+err.Error())
		return
	}
	ulog := usagelog.Load(*dataDir)
	// 价格表：OpenRouter + LLMabacus 每日刷新，离线用内置国产价兜底；
	// 用量日志落账时按当时价格快照花费（历史记录不受调价影响）
	prices := pricing.Load(*dataDir)
	prices.Start(ctx)
	ulog.SetPricer(prices)
	ulog.Backfill() // 给历史用量补计花费（幂等：只填没有价格快照的记录）
	// 调用后自动同步额度：每次 API 调用完成后异步刷新一次全量快照（scheduler 内部去抖），
	// 保证用量页「今日 tokens」与各账号「已用」实时一致。
	gw := gateway.New(cfg, pl, sh, ulog)
	gw.AfterCall = func(provName string, ok bool) { sched.KickQuotaRefresh() }

	// 公网分享专用「仅 API 监听」：只挂网关路由，绑定 127.0.0.1，
	// 隧道只转发到这个端口 —— 面板 / 账号数据永远不会暴露到公网。
	tunnelMgr := tunnel.New(0)
	apiOnlyBound := false
	for try := cfg.Port + 1; try <= cfg.Port+50; try++ {
		muxAPI := http.NewServeMux()
		gw.Register(muxAPI)
		lnAPI, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", fmt.Sprint(try)))
		if err != nil {
			continue
		}
		apiOnlyBound = true
		srvAPI := &http.Server{Handler: muxAPI, ReadHeaderTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second}
		go func() {
			if err := srvAPI.Serve(lnAPI); err != nil && err != http.ErrServerClosed {
				logx.Errorf("main", "仅 API 监听异常退出: %v", err)
			}
		}()
		tunnelMgr = tunnel.New(try)
		logx.Infof("main", "公网分享专用监听: 127.0.0.1:%d（仅 API，需密钥）", try)
		break
	}
	if !apiOnlyBound {
		logx.Warnf("main", "未找到可用的仅 API 监听端口，公网分享不可用")
	}

	// 网络加速：按持久化开关自启（本地代理 + 系统代理接管）
	acc := accel.New(cfg)
	accel.SetDefault(acc) // ECH 出站通道（官方 api.openai.com 直连）与加速开关无关，始终可用
	if cfg.Accel {
		if err := acc.Start(); err != nil {
			logx.Warnf("main", "网络加速自启失败: %v", err)
		} else if err := acc.EnableSystemProxy(true); err != nil {
			logx.Warnf("main", "系统代理接管失败: %v", err)
		}
	}

	panel := web.NewPanel(cfg, st, pl, sched, sh, tunnelMgr, acc, ulog, prices)
	upd := updater.New(cfg)
	panel.SetUpdater(upd)
	// 破甲状态源：设置页的「当前状态」与 auto 记忆的重置都走网关这一份
	panel.SetPJ(gw, gw)
	mux := http.NewServeMux()
	gw.Register(mux)
	panel.Register(mux)
	upd.Start() // 自动更新：启动 90s 后首查，之后每 6h（cfg.AutoUpdate 关闭时空转）

	// 先绑定端口再开窗口，避免窗口先加载打空
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		winFatal("TokenHub 启动失败", "端口 "+fmt.Sprint(cfg.Port)+" 被占用（可能已有一个 TokenHub 在运行）。\n\n可换端口启动: TokenHub.exe -port 8688")
		return
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			logx.Errorf("main", "HTTP 服务异常退出: %v", err)
		}
	}()

	baseURL := fmt.Sprintf("http://127.0.0.1:%d", ln.Addr().(*net.TCPAddr).Port)
	logx.Infof("main", "面板 %s | API %s/v1 | 数据目录 %s", baseURL, baseURL, *dataDir)

	// DeepSeek 令牌保活：隐藏浏览器常驻同步网页端令牌轮换（设置页可关）。
	// 注意放在端口绑定成功之后——绑定失败的实例直接退出，不该再拉保活浏览器
	web.StartDSKeepAlive(cfg, st)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	windowMode := !*noWindow && !*noBrowser && !*forceBrowser
	if runWindowMode(panel, baseURL, *dataDir, quit, ctx, srv, windowMode) {
		logx.Infof("main", "窗口已关闭，正在退出…")
		shutdown(srv)
		return
	} else if *forceBrowser {
		openBrowser(baseURL)
	}
	<-quit
	logx.Infof("main", "正在退出…")
	shutdown(srv)
}

func shutdown(srv *http.Server) {
	sdCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(sdCtx)
}

// winFatal GUI 模式下的错误提示（无控制台也能看到）。
func winFatal(title, msg string) {
	logx.Errorf("main", "%s: %s", title, msg)
	messageBox(title, msg)
	fmt.Fprintln(os.Stderr, title+":", msg)
}

// zcodeReadLocalAccounts 本机 ZCode 当前登录 → 账号（启动自动扫描用）。
func zcodeReadLocalAccounts() []*store.Account {
	creds, ok, err := zcode.ReadLocal()
	if err != nil || !ok {
		return nil
	}
	acct := creds.ToAccount()
	if acct == nil {
		return nil
	}
	return []*store.Account{acct}
}

func openBrowser(url string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		_ = exec.Command("open", url).Start()
	default:
		_ = exec.Command("xdg-open", url).Start()
	}
}

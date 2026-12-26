// probe-trae 诊断 trae U002 access_rejected：绕过网关（无破甲、无 token 优化、
// 无账号池冷却），用存储凭据直发最小对话请求，区分「内容触发」vs「账号/环境风控」。
// 用法: go run ./scripts/probe-trae [模型ID]
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"tokenhub/internal/config"
	"tokenhub/internal/provider"
	"tokenhub/internal/provider/trae"
	"tokenhub/internal/store"
)

type psink struct{ chars int }

func (s *psink) Delta(d provider.Delta) { s.chars += len(d.Content) }
func (s *psink) Finish(f provider.Finish) {
	fmt.Printf("[sink] finish reason=%q chars=%d\n", f.Reason, s.chars)
}
func (s *psink) StreamError(code int64, msg string) {
	fmt.Printf("[sink] stream_error code=%d msg=%s\n", code, msg)
}
func (s *psink) Close() {}

func main() {
	model := "glm-5.3-flash"
	if len(os.Args) > 1 {
		model = os.Args[1]
	}
	dataDir := `C:\Users\30955\Desktop\TokensAPI\data`
	b, err := os.ReadFile(filepath.Join(dataDir, "accounts.json"))
	if err != nil {
		fmt.Println("read accounts:", err)
		os.Exit(1)
	}
	var accts []store.Account
	if err := json.Unmarshal(b, &accts); err != nil {
		fmt.Println("parse accounts:", err)
		os.Exit(1)
	}
	var acct *store.Account
	for i := range accts {
		if accts[i].Provider == store.PTrae {
			acct = &accts[i]
			break
		}
	}
	if acct == nil {
		fmt.Println("no trae account")
		os.Exit(1)
	}
	fmt.Printf("account: %s (%s) token_len=%d refresh=%v\n",
		acct.ID, acct.DisplayedName(), len(acct.AccessToken), acct.RefreshToken != "")

	cfg, err := config.Load(dataDir)
	if err != nil {
		fmt.Println("load config:", err)
		os.Exit(1)
	}
	// 版本覆盖实验参数
	appVer, ideVer, ideCode := "", "", ""
	args := os.Args[1:]
	for i := 0; i+1 < len(args); i++ {
		switch args[i] {
		case "-appver":
			appVer = args[i+1]
		case "-idever":
			ideVer = args[i+1]
		case "-idecode":
			ideCode = args[i+1]
		}
	}
	if pc := cfg.PC(store.PTrae); pc != nil {
		pc.TraeAppVersion, pc.TraeIdeVersion, pc.TraeIdeVersionCode = appVer, ideVer, ideCode
	}
	p := trae.New(cfg)

	payload, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "user", "content": "回复一个字：好"},
		},
		"stream": true,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if len(os.Args) > 1 && os.Args[1] == "-quota" {
		snap, err := p.Quota(ctx, acct)
		if err != nil {
			fmt.Printf("[quota] FAIL: %v\n", err)
		} else {
			bs, _ := json.Marshal(snap)
			fmt.Printf("[quota] OK: %s\n", bs)
		}
		return
	}

	if containsArg(os.Args, "-refresh") {
		if err := p.Refresh(ctx, acct); err != nil {
			fmt.Printf("[refresh] FAIL: %v\n", err)
		} else {
			fmt.Printf("[refresh] OK, token尾: %s\n", acct.AccessToken[-min(20, len(acct.AccessToken)):])
		}
	}

	if containsArg(os.Args, "-sync") {
		if err := p.SyncFromLocal(acct); err != nil {
			fmt.Printf("[sync] FAIL: %v\n", err)
		} else {
			fmt.Printf("[sync] OK, 本机 token_len=%d uid=%s\n", len(acct.AccessToken), acct.UID)
			fmt.Printf("[sync] clientDevice=%s clientMachine=%s\n",
				acct.ExtraGet(store.ExtraTraeClientDeviceID), acct.ExtraGet(store.ExtraTraeClientMachineID))
		}
	}

	first := ""
	if len(os.Args) > 1 {
		first = os.Args[1]
	}
	for _, a := range os.Args[1:] {
		if a == "-models" {
			first = "-models"
		}
	}
	if first == "-models" {
		ms, err := p.Models(ctx, acct)
		if err != nil {
			fmt.Printf("[models] FAIL: %v\n", err)
		} else {
			fmt.Printf("[models] OK %d 个:\n", len(ms))
			for _, m := range ms {
				fmt.Printf("  %s\n", m.ID)
			}
		}
		return
	}

	start := time.Now()
	err = p.Chat(ctx, acct, payload, &psink{})
	el := time.Since(start)
	if err != nil {
		fmt.Printf("[result] FAIL after %s: %v\n", el, err)
	} else {
		fmt.Printf("[result] OK in %s\n", el)
	}
}

func containsArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

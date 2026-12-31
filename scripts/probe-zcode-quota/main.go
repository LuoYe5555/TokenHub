// probe-zcode-quota 直接跑 ReadLocal + Quota，看额度查询真实报错。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tokenhub/internal/config"
	"tokenhub/internal/provider/zcode"
	"tokenhub/internal/store"
)

func main() {
	fix := flag.Bool("fix", false, "修复被密文污染的 zcode 账号（从本机客户端重新同步）")
	flag.Parse()

	if *fix {
		repair()
		return
	}

	// 1) 本机凭据现状
	lc, ok, err := zcode.ReadLocal()
	if err != nil || !ok {
		fmt.Println("ReadLocal 失败:", err, "ok=", ok)
		os.Exit(1)
	}
	fmt.Printf("本机凭据: UID=%s user=%s jwtLen=%d bigmodelAT=%d zaiAT=%d\n",
		lc.UID, lc.Username, len(lc.JWT), len(lc.BigmodelAT), len(lc.ZaiAT))
	if lc.JWT != "" {
		if m := zcode.DecodeJWT(lc.JWT); m != nil {
			fmt.Printf("JWT exp=%v iat=%v\n", m["exp"], m["iat"])
		}
	}

	// 2) 用本机凭据构造账号，跑一次 Quota
	cfg := &config.Config{}
	p := zcode.New(cfg)
	acct := lc.ToAccount()
	acct.ID = "probe"
	acct.Provider = store.PZCode
	acct.Nickname = "probe"
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	snap, qerr := p.Quota(ctx, acct)
	if qerr != nil {
		fmt.Println("Quota 失败:", qerr)
		os.Exit(1)
	}
	fmt.Printf("Quota OK: source=%s note=%s parts=%d updated=%v\n",
		snap.Source, snap.Note, len(snap.Parts), time.Unix(snap.UpdatedAt, 0).Format("15:04:05"))
	for _, part := range snap.Parts {
		fmt.Printf("  - %s: %.1f/%.1f 剩 %.1f %s\n", part.Name, part.Used, part.Total, part.Remain, part.Unit)
	}
}

// repair 加载真实 store，把所有 zcode 账号从本机客户端重新同步一遍凭据，
// 专治 2027-01-01 enc:v2 升级时被密文污染的 AccessToken。
func repair() {
	dataDir := filepath.Join("data")
	if v := os.Getenv("TOKENHUB_DATA"); v != "" {
		dataDir = v
	}
	st, err := store.Load(dataDir)
	if err != nil {
		fmt.Println("store 加载失败:", err)
		os.Exit(1)
	}
	p := zcode.New(&config.Config{})
	n := 0
	for _, acct := range st.All() {
		if acct.Provider != store.PZCode {
			continue
		}
		polluted := strings.HasPrefix(strings.TrimSpace(acct.AccessToken), "enc:")
		if !polluted {
			fmt.Printf("账号 %s: token 正常，跳过\n", acct.DisplayedName())
			continue
		}
		if err := p.SyncFromLocal(acct); err != nil {
			fmt.Printf("账号 %s: 同步失败: %v\n", acct.DisplayedName(), err)
			continue
		}
		if err := st.Mutate(acct.ID, func(x *store.Account) {
			x.AccessToken = acct.AccessToken
			for k, v := range acct.Extra {
				x.ExtraSet(k, v)
			}
			x.Dead = false
			x.DeadReason = ""
		}); err != nil {
			fmt.Printf("账号 %s: 落盘失败: %v\n", acct.DisplayedName(), err)
			continue
		}
		fmt.Printf("账号 %s: 已修复（AccessToken len=%d）\n", acct.DisplayedName(), len(acct.AccessToken))
		n++
	}
	fmt.Printf("修复完成，共 %d 个账号\n", n)
}

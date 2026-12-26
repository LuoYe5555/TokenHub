// probe-openai：ECH 直连 api.openai.com 连通性探测（最终走的是
// custom 渠道同款传输层）。判活标准与 codex-mixin 一致：
//
//	GET /v1/models → 401 = 通道可达（key 无效但网络通，官方服务有响应）
//	                  200 = 通道可达且 key 有效
//	403 / 421 / 429 = 官方拒了这条网络路径，不可用
//	连接错误 / 超时  = ECH 通道未打通
//
// 用法：go run ./scripts/probe-openai [sk-真实key]
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"tokenhub/internal/accel"
	"tokenhub/internal/config"
	"tokenhub/internal/httpx"
)

func main() {
	m := accel.New(&config.Config{DataDir: filepath.Join(os.TempDir(), "tokenhub-ech-probe")})
	accel.SetDefault(m)

	key := "sk-probe-invalid-key"
	if len(os.Args) > 1 {
		key = os.Args[1]
	}

	t := accel.ECHTransport("api.openai.com")
	if t == nil {
		fmt.Println("[probe] ECH 传输不可用（默认 Manager 未注册）")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	r, err := httpx.DoWith(t, ctx, "GET", "https://api.openai.com/v1/models",
		map[string]string{
			"authorization": "Bearer " + key,
			"user-agent":    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
			"accept":        "application/json",
		}, nil, 25*time.Second)
	cost := time.Since(start).Round(100 * time.Millisecond)

	if err != nil {
		fmt.Printf("[probe] 连接失败（%s）: %v\n", cost, err)
		os.Exit(2)
	}
	body := string(r.Body)
	if len(body) > 400 {
		body = body[:400]
	}
	fmt.Printf("[probe] HTTP %d（%s）body: %s\n", r.Status, cost, body)
	switch r.Status {
	case 401:
		fmt.Println("[probe] ✅ ECH 通道打通：官方返回 401 = 网络可达，key 无效")
		fmt.Println("[probe] 换上真实 API key 即可出话；面板添加 custom 账号：接口地址 https://api.openai.com，Key sk-...")
	case 200:
		var out struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		_ = json.Unmarshal(r.Body, &out)
		fmt.Printf("[probe] ✅ 通道通且 key 有效，%d 个模型，前几个：\n", len(out.Data))
		for i, m := range out.Data {
			if i >= 8 {
				break
			}
			fmt.Println("[probe]   " + m.ID)
		}
	case 403, 421, 429:
		fmt.Println("[probe] ❌ 官方拒绝该网络路径（401 才是可达判据）")
	default:
	}
}

# TokenHub

把 Trae、WorkBuddy / CodeBuddy、ZCode（智谱 GLM）、千问网页版、DeepSeek 网页版、Ollama 本地模型和几个免费渠道（Kilo、OpenCode）的额度，转成本地 OpenAI / Anthropic 兼容接口，Cherry Studio、Claude Code、Cline 这些客户端直接填地址就能用。

单文件 TokenHub.exe，Go 写的，没有外部依赖，双击就能跑。

仅限个人自用，别拿去卖。凭据只存本机。

## 怎么用

1. 双击 TokenHub.exe，首次运行会生成 data 目录、随机一个 API Key，并自动打开面板
2. 面板 → 账号 → 添加账号：
   - WorkBuddy / CodeBuddy：选国内或国际版，授权页登录后自动回填
   - Trae：授权页扫码登录；回调页打不开就把地址栏链接粘进面板
   - ZCode：选 BigModel 或 Z.ai 渠道授权登录，也可以直接从本机 ZCode 客户端一键导入
   - 千问：点「一键浏览器导入」，弹出窗口里登录 chat.qwen.ai 即可，令牌过期会自动续
   - DeepSeek 网页版：同样一键导入。默认开着令牌保活，后台隐藏浏览器跟着网页端刷新凭据，一般不用重新导入；注意别的地方重新登录 DeepSeek 会让旧会话作废，重新导一次就行
   - Kilo / OpenCode：免注册，加了就能用
3. 面板 → API 接口，把 Base URL 和 Key 填进你的客户端：

```
Base URL : http://127.0.0.1:8687/v1        （Anthropic 客户端填 http://127.0.0.1:8687）
API Key  : sk-th-xxxxxxxxxxxxxxxx           （面板可重新生成）
```

## 模型和路由

- /v1/models 聚合所有提供商的模型，带倍率、上下文、能力标注
- 模型名加前缀可以指定提供商，比如 trae:glm-5.2、zcode:glm-5.3、qwen:qwen3.8-max、ds:deepseek-chat、kilo:kimi-k3、ollama:qwen3:32b
- 不带前缀走面板设置里的 defaultProvider 和 modelRoutes
- 千问 / DeepSeek 模型名加 -thinking / -no-thinking 可以控制思考开关
- 不支持工具的模型会自动套一层伪工具协议，客户端无感，编码助手照样能用

## 免费渠道

| 渠道 | 说明 | 限制 |
|---|---|---|
| DeepSeek 网页版 | 反代 chat.deepseek.com，模型同 API | 免费；高峰期「服务器繁忙」会自动换号重试 |
| Kilo | 公共免费网关，不用注册 | 全网共享 1000 次/天（UTC 零点重置） |
| OpenCode | 免费档模型，不用注册 | 会话级配额，配额满自动换身份重试 |

几个说明：

- DeepSeek 的 PoW 工作量证明自动算，多核并行，客户端无感
- 千问 / DeepSeek 默认开无痕模式，对话完自动删上游会话，网页历史不会被刷屏；想留记录在设置里关
- OpenCode 支持多出口代理轮换，config.json 的 ocProxies 填代理列表，被限自动切
- 免费模型时好时坏是正常的，账号池会自动冷却切换
- 网页反代属于灰色地带，有风控风险，别拿主力号重负载挂

## 外部 API

内置渠道之外，任意第三方 API 也能接进来（面板 → 账号 → 外部 API）：

- OpenAI 兼容的都行：DeepSeek、月之暗面、硅基流动、OpenRouter、各种中转站
- Anthropic 兼容的也行：Claude 官方 API、Anthropic 格式中转站，自动做双向转换，tools、图片、思考链都支持
- 一个账号填一个端点（地址 + Key + 接口类型），可以挂多个，可选模型前缀做区分
- 接进来之后走统一网关，多账号轮换、失效冷却、用量统计、分享钥匙都能用

## 自动领取

| 提供商 | 方式 | 默认 |
|---|---|---|
| WorkBuddy 国内 | 每日签到 | 开 |
| WorkBuddy 国际 | 无签到接口，可选小对话保活 | 关 |
| Trae | 每日签到（每号每天 +50 积分） | 开 |
| ZCode | 活动套餐轮询领取，每 30 分钟 | 开 |

ZCode 需要验证码的活动会弹窗处理，也可以手动领。

## 安全和分享

- 公网分享只暴露 /v1 接口，面板和凭据不出公网，隧道只做出站连接
- 公网调用必须带 Key：自己用主 Key，别人用分享钥匙，可以随时停用、设用量上限和模型白名单
- 插件跑在 goja 沙箱里，没有文件系统访问，网络按白名单放行

## 配置和数据

都在 data 目录下：config.json（端口、默认提供商、签到开关、代理池等，有注释）、accounts.json（凭据）、logs、plugins。删掉 data 目录就是卸载。

端口冲突改 config.json 的 port，或启动参数 -port 8688。

插件格式和最小示例见 docs/plugin-format.md。

## 构建

```
scripts\build.cmd        （Windows，需要 Go 1.22+）
scripts\build-linux.cmd  （Linux 交叉编译）
```

推到 GitHub 后 CI 会自动构建并传到 Release。

## 许可证

[MIT](LICENSE)。仅供个人学习自用，账号风险自负。data 目录已被 .gitignore 排除，凭据不会提交。

bore 协议参考 [ekzhang/bore](https://github.com/ekzhang/bore) v0.5.0，Go 原生实现。

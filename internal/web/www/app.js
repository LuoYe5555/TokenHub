/* TokenHub 面板（简体中文 / English） */
'use strict';

/* ───────────────────────── i18n ───────────────────────── */
const I18N = {
  zh: {
    nav_dashboard: '总览', nav_accounts: '账号', nav_api: 'API 接口', nav_usage: '用量', nav_prices: '模型价格', nav_logs: '运行日志', nav_plugins: '插件', nav_settings: '设置',
    /* 插件页 */
    plug_title: '插件', plug_sub: '安装、启用和配置插件（JS 沙箱运行，卡片嵌在下方）',
    plug_add: '添加插件', plug_cards: '插件提供的卡片',
    plug_src_market: '货架', plug_src_github: 'GitHub 仓库', plug_src_local: '本地目录',
    plug_repo_label: '仓库（owner/repo 或完整 URL）', plug_repo_ph: '例：someone/tokenhub-plugin-xxx',
    plug_mirror_label: '安装源', plug_mirror_direct: '直连',
    plug_path_label: '本地目录路径（含 plugin.json）', plug_path_ph: '例：D:\\my-plugins\\hello-card',
    plug_warn: '⚠️ 请确认插件来源可信。插件在本机以你的权限运行，来源不明的插件可能危及数据；安装记录可在数据目录 audit.jsonl 里查看。',
    plug_install: '安装', plug_installing: '安装中…',
    plug_none: '还没有安装插件，点右上角「添加插件」开始',
    plug_uninstall: '卸载', plug_confirm_uninstall: '卸载这个插件？它的卡片、存储和审计记录会一并删除。',
    plug_installed_ok: '已安装并启用',
    plug_market_empty: '货架暂无可安装项',
    plug_market_installed: '已安装', plug_market_install: '安装',
    plug_shelf_builtin: '内置',
    plug_failed: '失败：',
    /* 模型价格页 */
    price_title: '模型价格', price_sub: '各大模型每百万 tokens 价格（OpenRouter + LLMabacus 双源，每日自动更新；离线用内置国产价兜底）',
    price_search_ph: '搜索模型名 / 厂商…', price_updated: '更新于', price_refresh: '立即更新', price_refreshing: '正在更新…',
    price_count: '个模型', price_col_model: '模型', price_col_vendor: '厂商', price_col_input: '输入',
    price_col_output: '输出', price_col_cache: '缓存读', price_col_src: '来源',
    price_per_m: '/百万 tokens', price_per_m_s: '/百万', price_src_or: 'OpenRouter', price_src_ab: 'LLMabacus', price_src_bi: '内置',
    price_never: '尚未联网更新', price_refresh_ok: '价格表已更新', price_currency_note: '花费统计按记录时价格折算为人民币存储，$ 显示按当时汇率反算',
    /* 用量花费 */
    usage_cost_title: '花费统计', usage_cost_total: '花费总额', usage_cost_range_tip: '按每笔调用落账时的价格快照折算，不受之后调价影响',
    usage_cost_legacy: '历史数据没有价格快照（无法按当时价格回溯计费），花费从本次更新后开始累计',
    usage_title: '用量与占比', usage_sub: '账号额度余量与调用分布（总请求数来自持久台账，全量统计；下方明细为最近 500 条）',
    usage_today: '今日 tokens', usage_week: '近 7 天 tokens', usage_requests: '总请求数', usage_tracked: '明细缓冲',
    usage_cache_hit: '缓存命中', usage_cache_read: '缓存读', usage_cache_write: '缓存写', usage_cache_short: '缓存', usage_in: '输入', usage_out: '输出',
    usage_quota_title: '账号额度与占比',
    usage_by_caller: '按调用方', usage_by_provider: '按提供商', usage_by_model: '按模型（Top 8）',
    usage_owner: '主人（主 Key）', usage_no_quota: '暂无额度快照，点账号「查额度」后展示', usage_total: '共',
    usage_until: '到期', usage_req_unit: ' 次', usage_empty: '暂无调用记录',
    usage_reload: '刷新', usage_reloading: '刷新中…',
    usage_stats: '用量统计', us_7d: '近 7 日', us_30d: '近 30 日', us_all: '全部', us_days_fmt: '近 {n} 天', us_other: '其他', us_no_data: '暂无调用数据',
    dash_title: '总览', dash_sub: '账号额度与接口状态一览', client_version: '客户端版本',
    dash_refresh_quotas: '刷新全部额度', dash_checkin_all: '立即签到/领取',
    dash_refresh_tokens: '刷新全部token', refresh_tokens_busy: '正在刷新全部token…',
    refresh_tokens_ok: '全部刷新成功（{x} 个）', refresh_tokens_part: '刷新完成：成功 {x} 个，失败 {y} 个',
    local_sync_badge: '本机同步', local_sync_tip: '该账号无 refreshToken：TokenHub 会在 token 临期时自动重读本机客户端会话续期；若本机客户端也未登录该账号，token 过期后需重新登录',
    dash_quick_api: '接口速览', api_base_url: '接口地址（Base URL）',
    dash_api_hint: '在任意支持 OpenAI / Anthropic 协议的客户端中填入上面的 Base URL 与 API Key 即可使用。模型可用 "provider:model" 前缀指定提供商，如 trae:glm-5.2。',
    acct_title: '账号管理', acct_sub: '多账号登录、额度查看与自动领取',
    api_title: 'API 接口', api_sub: 'OpenAI / Anthropic 兼容端点与接入示例',
    api_compat: '兼容端点：POST /v1/chat/completions（OpenAI）、POST /v1/messages（Anthropic）、GET /v1/models。鉴权方式：Authorization: Bearer <API Key>',
    api_models: '可用模型', models_short: '个模型', reload: '刷新',
    models_search: '搜索模型…', models_total: '共 {x} 个模型', models_copy: '点击复制',
    models_ctx: '上下文', models_think: '思考', models_vision: '图片', models_tools: '工具', models_credit_rate: '积分倍率',
    models_out: '单次输出', models_rate: '倍速', models_status: '状态', models_name: '模型',
    lan_label: '局域网分享地址（同一 WiFi 下的人可直接调用）',
    lan_hint_on: '把这个地址 + 下面的 API Key 发给对方，在他的客户端里填上即可调用。⚠️ 对方消耗的是你的账号额度，请只分享给信任的人。',
    lan_hint_off: '当前监听地址为 127.0.0.1，仅本机可用。想给别人调用：到「设置」把监听地址改为 0.0.0.0 保存并重启程序，Windows 防火墙首次弹窗时点「允许访问」。',
    /* 公网分享 */
    pub_label: '公网分享地址（互联网上任何地方都能调用）',
    pub_btn_on: '开启公网分享', pub_btn_off: '关闭公网分享',
    pub_st_off: '未开启。开启后会生成一个 bore.pub 公网地址（每次开启端口随机变化）。',
    pub_st_starting: '正在连接公网中继…（首次连接可能需要 10~30 秒，请稍候）',
    pub_st_up: '已开启 ✅ 任何人都可以用这个地址调用（需配合下方分享钥匙）。',
    pub_st_error: '开启失败：',
    pub_hint: '🔒 安全说明：公网只暴露 API 接口，管理面板与账号凭据不会公开；隧道仅做出站连接，不在本机开放任何端口。对方必须带分享钥匙的 Key 才能调用。',
    fmt_oai_base: 'OpenAI · 基础地址（自动拼 /v1）',
    fmt_oai_v1: 'OpenAI · 以 /v1 结尾',
    fmt_oai_full: 'OpenAI · 完整端点 /v1/chat/completions',
    fmt_ant_full: 'Anthropic · 完整端点 /v1/messages',
    fmt_models: '模型列表 /v1/models',
    key_fmt_dash: 'Key · 原版（sk-th-…）',
    key_fmt_under: 'Key · 兼容版（sk_th_…，下划线）',
    /* 用量日志 */
    usage_log_title: '用量日志', usage_log_detail: '调用明细',
    usage_hint: '每次 API 调用的 token 消耗记录（保留最近 500 条，含失败请求）。分享钥匙的调用会显示钥匙名称。',
    usage_time: '时间', usage_caller: '来源', usage_prov: '提供商', usage_model: '模型',
    usage_tokens: 'tokens（问+答）', usage_dur: '耗时', usage_status: '状态',
    usage_owner: '主人（主密钥）', usage_ok: '成功', usage_fail: '失败',
    usage_empty: '还没有调用记录，去发一条消息试试',
    /* 分享钥匙 */
    share_title: '分享钥匙（发给别人的专用 Key）',
    share_hint: '每把钥匙可按提供商开关并设用量上限（按 token 计量；上限 0 = 不限）。WorkBuddy / Trae 的「积分」无法逐次读取，用 token 用量近似控制，建议设保守值。主 API Key 请勿外发，发这把专用钥匙即可。',
    share_create: '创建分享钥匙', share_name_ph: '名称（比如：给小明的）',
    share_limit_wb: '积分上限', share_limit_trae: '积分上限', share_limit_zc: 'tokens 上限', share_limit_qw: 'tokens 上限', share_limit_ol: 'tokens 上限', share_limit_free: 'tokens 上限',
    share_models_ph: '允许模型（逗号分隔，留空=全部）',
    share_none: '还没有分享钥匙，在下方创建一把',
    share_used: '已用', share_times: '次',
    share_del_confirm: '删除这把分享钥匙？用它的对方会立即无法调用。',
    share_created: '分享钥匙已创建',
    logs_title: '运行日志', logs_sub: '实时日志（最近 600 条）', logs_clear: '清空显示',
    set_title: '设置', set_sub: '修改后点击保存；监听地址与端口需重启生效',
    save: '保存', cancel: '取消', close: '关闭', confirm: '确认',
    prov_workbuddy: 'WorkBuddy / CodeBuddy', prov_trae: 'Trae', prov_zcode: 'ZCode（智谱 GLM）',
    prov_qwen: '千问 Qwen（网页版）', prov_ollama: 'Ollama（本地模型）',
    prov_free: 'Kilo（免费档）', free_hint: '免账号免 Key，直连 Kilo 公共网关的免费模型池；上游可能记录 prompt，勿发敏感内容',
    prov_opencode: 'OpenCode（免费档）', oc_hint: '免账号免 Key，伪装官方客户端直连 opencode.ai 免费档；上游可能记录 prompt，勿发敏感内容',
    prov_custom: '外部 API（自定义）',
    custom_title: '接入外部 API', custom_edit_title: '编辑外部 API',
    custom_nick: '名称（显示在面板）', custom_nick_ph: '如：DeepSeek / 月之暗面 / 某中转站',
    custom_base: '接口地址（Base URL）', custom_base_ph: '如 https://api.deepseek.com（自动补 /v1）；官方 GPT 填 https://api.openai.com，自动 ECH 直连，无需梯子',
    custom_key: 'API Key', custom_key_ph: 'sk-…',
    custom_style: '接口类型',
    custom_style_openai: 'OpenAI 兼容（DeepSeek / 月之暗面 / 硅基流动 / OpenRouter 等）',
    custom_style_anthropic: 'Anthropic 兼容（Claude 官方 / 中转站）',
    custom_models: '模型列表（可选，逗号分隔）', custom_models_ph: '如 deepseek-chat, deepseek-reasoner；留空自动发现',
    custom_slug: '模型前缀（可选）', custom_slug_ph: '如 deepseek → 用 deepseek:模型名 指定这家',
    custom_slug_tip: '多家外部 API 各用各的前缀，互不冲突',
    custom_test: '测试连接', custom_testing: '测试中…',
    custom_test_ok: '连接成功，发现 {x} 个模型',
    custom_test_none: '连接成功，但未发现模型（可手动填模型列表）',
    custom_edit: '编辑',
    custom_meta_addr: '地址',
    login_qw_title: '添加千问网页版账号',
    login_ds_title: '添加 DeepSeek 网页版账号',
    ds_b_import: '一键浏览器导入（推荐）', ds_b_starting: '正在打开浏览器…',
    ds_b_waiting: '等待登录：请在弹出的浏览器里登录 chat.deepseek.com（手机号/邮箱验证码），登录成功后自动导入',
    ds_b_nobrowser: '未找到本机浏览器（Edge/Chrome）', ds_b_timeout: '导入超时：请重试，或改用手动粘贴 Token',
    ds_b_manual_divider: '—— 或手动粘贴 Token ——',
    login_ds_token: 'userToken（localStorage 里 userToken 的 token 字段）',
    login_ds_token_ph: 'F12 → Application → Local Storage → chat.deepseek.com → userToken',
    login_ds_nick: '备注名（可选）', login_ds_save: '保存账号', login_ds_saved: 'DeepSeek 账号已添加',
    prov_deepseek: 'DeepSeek 网页版',
    ds_b_start: '打开浏览器登录',
    login_qw_s1: '浏览器登录 chat.qwen.ai（网页版对话）',
    login_qw_s2: 'F12 → 网络(Network) → 随便发一条消息 → 找到 chat/completions 请求 → 复制请求头 Authorization 里 Bearer 后面的令牌',
    login_qw_token: 'Access Token（Bearer 后面那串）', login_qw_nick: '备注名（可选）',
    login_qw_save: '保存账号', login_qw_saved: '千问账号已添加',
    qw_b_import: '一键浏览器导入（推荐）', qw_b_starting: '正在打开浏览器…', qw_b_manual_divider: '—— 或手动粘贴 Token（F12）——',
    qw_verify: '过验证', qw_verify_tip: '打开浏览器完成风控滑块验证，通过后自动恢复该账号', qw_verify_started: '已打开验证窗口：请在弹出的浏览器里完成滑块验证，完成后自动生效', qw_verify_done: '✅ 验证通过，账号已恢复，可继续使用', qw_verify_fail: '无法启动验证', qw_verify_timeout: '验证超时（5 分钟）：请重试或完成滑块后重新点一次',
    qw_b_nosig: '账号已导入，但风控签名未抓到', qw_b_nosig_retry: '⚠️ 账号已保存，但风控签名（bx-ua）未抓到——请在弹出的浏览器窗口里正常浏览几秒（若出现滑块请完成验证），然后重新点一次"一键浏览器导入"',
    prov_off: '已关闭',
    accounts: '账号', active: '可用', remain: '剩余额度',
    acct_add: '添加账号', acct_login: '登录添加', acct_manual: '手动导入', acct_import_local: '从本机 ZCode 导入',
    acct_none: '还没有账号，点击右上角「添加账号」开始',
    st_on: '正常', st_off: '已停用', st_dead: '凭据失效', st_cooling: '冷却中', st_expiring: 'token 将过期',
    token_expiry: 'token 到期', last_checkin: '最近签到', never: '—',
    act_quota: '查额度', act_checkin: '签到/领取', act_refresh: '刷新token', act_enable: '启用', act_disable: '停用', act_delete: '删除',
    act_copy_rt: '复制RT', no_rt: '该账号没有 refreshToken（可能来自本机导入）',
    act_switch_ide: '切入Trae', act_switch_ide_tip: '关闭并重启本机 Trae 客户端，切换为该账号登录；切换前当前登录会话会自动存回账号池',
    act_capture: '抓会话', act_capture_tip: '把本机 Trae 当前的登录会话（登录信封+最新token）抓取进该账号',
    confirm_switch_ide: '将关闭并重启本机 Trae 客户端，切换为该账号登录。\n\n· 切换前当前登录会话会自动保存回账号池\n· Trae 内未保存的工作请先手动保存\n\n继续？',
    act_raw: '原始数据', raw_title: '额度原始数据（上游各接口返回）',
    confirm_delete: '确定删除该账号？其凭据将从本机移除。',
    checkin_ok: '签到/领取完成', quota_ok: '额度已刷新', saved_ok: '已保存', copied: '已复制',
    quota_busy: '正在刷新额度…', checkin_busy: '正在签到/领取…',
    no_quota: '未查询', op_fail: '操作失败',
    /* 登录流程 */
    login_wb_title: '添加 WorkBuddy / CodeBuddy 账号', login_wb_realm: '选择站点',
    realm_cn: '国内版（CodeBuddy）', realm_global: '国际版（WorkBuddy）',
    login_wb_s1: '1. 点击下方按钮打开授权页面并登录；', login_wb_s2: '2. 授权后本页面会自动完成添加（最多等 5 分钟）。',
    open_auth: '打开授权页面', waiting: '等待授权中…', login_ok: '添加成功', login_fail: '失败',
    login_trae_title: '添加 Trae 账号',
    login_trae_s1: '1. 点击下方按钮打开 TRAE 授权页（手机扫码或手机号登录）；',
    login_trae_s2: '2. 登录成功后浏览器会跳转到 127.0.0.1 页面，稍候本面板会自动完成添加；',
    login_trae_s3: '3. 若浏览器提示“无法访问”，把地址栏完整链接粘贴到下方输入框，点「提交回调链接」即可。',
    paste_callback: '粘贴回调链接（可选）', submit_callback: '提交回调链接',
    login_zc_title: '添加 ZCode 账号', login_zc_provider: '选择渠道',
    zc_bigmodel: '智谱 BigModel（中国）', zc_zai: 'Z.ai（国际）',
    login_zc_s1: '1. 选择渠道并点击「打开授权页面」，在浏览器中登录智谱 / Z.ai 账号；',
    login_zc_s2: '2. 授权完成后本面板会自动获取凭据（最多等 10 分钟）。',
    import_local_desc: '读取本机 ZCode 客户端（~/.zcode/v2/credentials.json）当前登录的账号，解密后导入。适合快速导入已在 ZCode 登录的账号。',
    import_local_ok: '本机导入成功', import_local_none: '未检测到本机登录',
    import_wbs_btn: '导入 wb-switch 文件',
    import_wbs_tip: 'wb-switch 是第三方 WorkBuddy 账号切换工具。把它的导出文件（JSON 数组）拖到按钮上或点击选择，按 UID 去重批量导入：已有账号更新凭据，新账号直接新增。',
    import_wbs_reading: '正在解析文件…',
    import_wbs_found: '共 {n} 条记录',
    import_wbs_added: '新增 {a}', import_wbs_updated: '更新 {b}',
    import_wbs_skipped: '跳过 {c}', import_wbs_invalid: '无效 {d}',
    import_wbs_confirm: '确认导入', import_wbs_cancel: '取消',
    import_wbs_done: '导入完成：新增 {a}，更新 {b}，跳过 {c}，无效 {d}',
    import_wbs_nothing: '没有可导入的记录',
    import_wbs_until: '到期', import_wbs_expired: '已过期',
    import_wbs_act_added: '新增', import_wbs_act_updated: '更新',
    import_wbs_act_skipped: '跳过', import_wbs_act_invalid: '无效',
    import_wbs_realm_cn: '国内版', import_wbs_realm_intl: '国际版',
    import_wb_decrypting: '正在读取本机会话（国际版需从运行中的客户端找回解密密钥，约 1 分钟，请勿关闭客户端）…',
    import_wb_btn: '从本机 CodeBuddy 导入', import_trae_btn: '从本机 Trae 导入',
    manual_title: '手动导入凭据', manual_provider: '提供商', manual_realm: '渠道（workbuddy: cn/global；zcode: bigmodel/zai）',
    manual_access: 'AccessToken（ZCode 填 zcode JWT）', manual_refresh: 'RefreshToken（可选，trae/workbuddy 可自动续期）',
    manual_uid: 'UID（可选）', manual_nick: '备注名（可选）',
    /* ZCode 领取 */
    act_switch_ide: '切入Trae', act_capture: '抓会话', act_migrate: '迁会话',
    act_switch_ide_tip: '把本机 Trae 切换为该账号登录（当前登录会自动入库，不丢号）',
    act_capture_tip: '把本机 Trae 当前登录抓取到该账号',
    act_migrate_tip: '把本机 Trae 当前账号的 AI 会话迁移给该账号（需数据库密钥）',
    mig_title: 'Trae AI 会话迁移',
    mig_desc: '把本机 Trae 当前登录账号的全部 AI 对话会话迁移给目标账号（迁移后自动切到目标账号并重启 Trae）。',
    mig_key_label: 'AI 库 SQLCipher 密钥（64 位 hex）',
    mig_key_saved: '已保存',
    mig_key_missing: '未配置',
    mig_key_ph: '粘贴 64 位 hex 密钥（留空使用已保存的密钥）',
    mig_warn: '⚠️ 迁移会改写 Trae 数据库（自动备份 .bak-时间戳）；请先正常退出 Trae 再执行；目标即当前登录时无需迁移。',
    mig_start: '开始迁移',
    mig_done: '迁移完成：迁入 {migrated} 个会话（目标原生 {native} 个），已切换登录。',
    mig_fail: '迁移失败',
    zc_plans: '可领取活动', zc_claim: '领取', zc_no_plans: '当前没有可领取的活动', zc_claiming: '领取中…',
    zc_claim_ok: '领取成功', zc_claim_already: '之前已领取，无需重复', zc_captcha_title: '安全验证', zc_captcha_hint: '该活动需要滑块验证，完成验证后将自动重试领取', zc_captcha_load_fail: '验证码组件加载失败，请检查网络后重试', zc_captcha_retry: '重试',
    zc_auto_claim: '🤖 一键自动领取', zc_auto_running: '自动滑块验证中，请勿移动鼠标…', zc_auto_fail: '自动滑块未通过，请手动完成验证',
    zc_pending_title: '有 {n} 个活动待验证领取（自动领取遇到滑块验证）', set_zcode_shape_hint: 'overwrite=用客户端请求形状整体替换 system（实测最稳）；prepend=前置注入；off=不注入',
    /* 设置项 */
    set_listen_host: '监听地址', set_listen_host_d: '127.0.0.1 仅本机可用；0.0.0.0 允许局域网（需重启）',
    set_listen_port: '端口', set_api_key: 'API Key', set_regen_key: '重新生成',
    set_default_provider: '默认提供商', set_auto_checkin: '每日自动签到',
    set_auto_checkin_d: '自动完成 WorkBuddy 国内版与 Trae 的每日签到（+200 积分/天）',
    set_wb_keepalive: 'WorkBuddy 国际版保活', set_wb_keepalive_d: '国际版没有签到接口，每天一条极小对话保持活跃',
    set_zcode_claim: 'ZCode 活动自动领取', set_zcode_claim_d: '自动轮询并领取 ZCode 可领的活动套餐',
    set_zcode_interval: 'ZCode 领取轮询周期（分钟）',
    set_zcode_shape: 'ZCode 请求形状注入', set_zcode_shape_d: 'overwrite=整体替换 system（实测最稳）；prepend=前置注入；off=关闭',
    set_clean_history: '网页无痕模式（千问 / DeepSeek）', set_clean_history_d: '对话结束后自动删除上游网页会话，不在网页版历史里留记录',
    set_ds_keep: 'DeepSeek 令牌保活', set_ds_keep_d: '后台隐藏浏览器常驻 DeepSeek，令牌轮换自动同步，基本无需重新导入；占少量内存',
    set_ds_pass: 'DeepSeek 官方 Key 凭据直通', set_ds_pass_d: '客户端自带官方 Key（sk- 开头、非本面板钥匙）时原样透传 api.deepseek.com：工具调用/服务端搜索/Search API 全兼容，Key 不落盘、计费走客户端自己的账号',
    set_quota_refresh: '额度定时刷新（秒，可填 0.5，0=关闭）',
    set_opt_compact: 'Token 优化：JSON 紧凑化', set_opt_compact_d: '压平请求里 JSON 的空白字符，零信息丢失，省输入 token',
    set_opt_dedup: 'Token 优化：重复内容折叠', set_opt_dedup_d: '同一对话里完全相同的大段内容只留最新一份，旧的折叠成一行标记',
    set_opt_neardup: 'Token 优化：近重复折叠（深度）', set_opt_neardup_d: '同一工具前后结果 ≥90% 相同时只留最新一份，比重复折叠省得更多；模型以最新结果为准',
    set_accel: '网络加速（本地加速器）', set_accel_d: '名单域名（WorkBuddy 国际站、GitHub 等）走本地代理加速，其余直连；自动备份并串联 Watt/Clash 等原有代理。ChatGPT 直连：开启加速 + 安装下方 DoH 证书后，浏览器「安全 DNS」填 https://127.0.0.1:18688/dns-query（邮箱登录可用，Google 登录不行）',
    set_accel_cert: 'DoH 证书（本地安全 DNS）', set_accel_cert_d: '一键把本地证书装入 Windows（弹窗点「是」）。装好后浏览器「安全 DNS」填 https://127.0.0.1:18688/dns-query，可修复「安全 DNS 指定源失效时全部网站打不开」的问题；关闭加速时请把浏览器安全 DNS 改回默认', set_accel_cert_btn: '一键安装',
    accel_cert_ok: '证书已安装。Edge「安全 DNS」可填 https://127.0.0.1:18688/dns-query',
    set_oc_proxies: 'OpenCode 出口代理池', set_oc_proxies_d: '每行一个代理，请求轮换使用，分散免费额度；某出口撞 429 自动冷却并切换下一个。留空=系统代理/直连，保存即生效',
    set_pj: '破甲', set_pj_d: '默认开启。前置段写进 system 长期生效，模板套在最后一轮用户消息；「自动」按模型探测并记住可用策略。效果因模型而异',
    set_pj_on: '启用破甲', set_pj_strategy: '破甲策略', set_pj_scope: '生效范围',
    set_pj_scope_all: '所有提供商（默认）', set_pj_scope_ollama: '仅本机 Ollama（旧行为）',
    set_pj_lean: '精简档（省 token）', set_pj_lean_d: '注入精简版前置段（约 1/3 成本），超预算也会自动降到这一档',
    set_pj_budget: '注入预算（字符）', set_pj_budget_d: '前置段+模板的总字符上限，超出自动降档；0=默认 6000',
    set_pj_compact: '重复段折叠', set_pj_compact_d: '历史里重复的破甲段折叠成短标记，只留一份（默认开）',
    set_pj_reset: '清空自动记忆', set_pj_reset_ok: '自动记忆已清空，下次请求会重新探测',
    set_pj_status: '当前状态', set_pj_st_on: '已启用', set_pj_st_off: '已关闭', set_pj_st_noop: '已开启但策略为 off，实际不注入',
    set_pj_st_models: '自动记忆', set_pj_st_none: '暂无记录',
    pj_auto_model: '模型', pj_auto_strategy: '记忆策略', pj_auto_ops: '操作', pj_auto_del: '清除',
    pj_auto_del_ok: '已清除 {m} 的自动记忆，下次请求将重新探测', pj_auto_del_fail: '清除失败',
    set_reqdump: '请求快照（诊断）', set_reqdump_d: '把客户端原始请求落盘到 data/reqdump（留最近 8 份），用于诊断「模型说找不到工具」，日常关闭',
    set_auto_update: '自动更新', set_auto_update_d: '每 6 小时检查 GitHub release，有新版本自动下载替换并重启',
    upd_check: '检查更新', upd_checking: '检查中…', upd_cur: '当前版本', upd_latest: '最新', upd_state_up_to_date: '已是最新', upd_state_updated: '已下载更新，即将重启', upd_state_failed: '失败', upd_state_pending_restart: '待重启生效', upd_none: '尚未检查',
    set_pj_d: '默认开启。前置段写进 system 长期生效，模板套在最后一轮用户消息；「自动」按模型探测并记住可用策略。效果因模型而异',
    set_pj_off: '关闭',
    set_pj_auto: '自动（按模型探测模板）',
    us_saved: 'Token 优化已节省', us_saved_tip: '{n}的网关层优化（JSON 紧凑化+重复折叠）累计节省的输入估算',
    set_trae_switch: 'Trae 积分耗尽自动换号',
    set_trae_switch_d: '需开启额度定时刷新。积分耗尽的账号自动切走，恢复后自动切回',
    set_refresh_skew: 'token 提前刷新（分钟）',
    set_expose_prefix: '模型列表附带 provider:model 变体',
    set_refresh_skew: 'token 提前刷新（分钟）',
    /* API 示例 */
    ex_curl: '# OpenAI 格式\ncurl {{BASE}}/v1/chat/completions \\\n  -H "Authorization: Bearer {{KEY}}" \\\n  -H "Content-Type: application/json" \\\n  -d \'{\n    "model": "{{MODEL}}",\n    "stream": true,\n    "messages": [{"role": "user", "content": "你好"}]\n  }\'',
    ex_cherry: 'Cherry Studio → 设置 → 模型服务商 → 添加 OpenAI 兼容服务商：\n\n  API 地址:  {{BASE}}\n  API 密钥:  {{KEY}}\n  模型:      手动添加（见下方模型列表）\n\n或 Anthropic 服务商：\n\n  API 地址:  {{BASE}}\n  API 密钥:  {{KEY}}',
    ex_claude: '# Claude Code（环境变量方式）\nset ANTHROPIC_BASE_URL={{BASE}}\nset ANTHROPIC_AUTH_TOKEN={{KEY}}\nclaude\n\n# 或写入 ~/.claude/settings.json：\n{\n  "env": {\n    "ANTHROPIC_BASE_URL": "{{BASE}}",\n    "ANTHROPIC_AUTH_TOKEN": "{{KEY}}"\n  }\n}',
    ex_cline: 'Cline / Roo Code → Provider 选 "OpenAI Compatible"：\n\n  Base URL:  {{BASE}}/v1\n  API Key:   {{KEY}}\n  Model:     {{MODEL}}',
    ex_sdk: 'from openai import OpenAI\n\nclient = OpenAI(\n    base_url="{{BASE}}/v1",\n    api_key="{{KEY}}",\n)\nresp = client.chat.completions.create(\n    model="{{MODEL}}",\n    messages=[{"role": "user", "content": "Hello"}],\n)\nprint(resp.choices[0].message.content)',
    ex_anthropic: 'from anthropic import Anthropic\n\nclient = Anthropic(\n    base_url="{{BASE}}",\n    api_key="{{KEY}}",\n)\nmsg = client.messages.create(\n    model="{{MODEL}}",\n    max_tokens=4096,\n    messages=[{"role": "user", "content": "Hello"}],\n)\nprint(msg.content)',
    logs_empty: '暂无日志',
  },
  en: {
    nav_dashboard: 'Dashboard', nav_accounts: 'Accounts', nav_api: 'API', nav_usage: 'Usage', nav_prices: 'Prices', nav_logs: 'Logs', nav_plugins: 'Plugins', nav_settings: 'Settings',
    /* Plugins page */
    plug_title: 'Plugins', plug_sub: 'Install, enable and configure plugins (run in a JS sandbox; cards embed below)',
    plug_add: 'Add plugin', plug_cards: 'Cards provided by plugins',
    plug_src_market: 'Shelf', plug_src_github: 'GitHub repo', plug_src_local: 'Local folder',
    plug_repo_label: 'Repository (owner/repo or full URL)', plug_repo_ph: 'e.g. someone/tokenhub-plugin-xxx',
    plug_mirror_label: 'Install source', plug_mirror_direct: 'Direct',
    plug_path_label: 'Local folder path (containing plugin.json)', plug_path_ph: 'e.g. D:\\my-plugins\\hello-card',
    plug_warn: '⚠️ Only install plugins you trust. Plugins run locally with your permissions; unknown sources may harm your data. Install records are kept in audit.jsonl.',
    plug_install: 'Install', plug_installing: 'Installing…',
    plug_none: 'No plugins installed yet — click "Add plugin" to start',
    plug_uninstall: 'Uninstall', plug_confirm_uninstall: 'Uninstall this plugin? Its card, storage and audit records will be removed.',
    plug_installed_ok: 'Installed and enabled',
    plug_market_empty: 'The shelf is empty',
    plug_market_installed: 'Installed', plug_market_install: 'Install',
    plug_shelf_builtin: 'Builtin',
    plug_failed: 'Failed: ',
    /* Prices page */
    price_title: 'Model Prices', price_sub: 'Per-million-token prices from OpenRouter + LLMabacus (auto-updated daily; builtin CN snapshot as offline fallback)',
    price_search_ph: 'Search model / vendor…', price_updated: 'Updated', price_refresh: 'Refresh now', price_refreshing: 'Refreshing…',
    price_count: 'models', price_col_model: 'Model', price_col_vendor: 'Vendor', price_col_input: 'Input',
    price_col_output: 'Output', price_col_cache: 'Cache read', price_col_src: 'Source',
    price_per_m: '/M tokens', price_per_m_s: '/M', price_src_or: 'OpenRouter', price_src_ab: 'LLMabacus', price_src_bi: 'Builtin',
    price_never: 'Not updated yet', price_refresh_ok: 'Price table updated', price_currency_note: 'Costs are snapshotted at request time in CNY; $ view converts back at the then-current rate',
    /* Usage cost */
    usage_cost_title: 'Cost stats', usage_cost_total: 'Total cost', usage_cost_range_tip: 'Priced with the rate snapshot taken when each call was logged; later price changes do not affect it',
    usage_cost_legacy: 'Legacy data has no price snapshot (cannot be priced retroactively at historical rates); cost tracking starts from this update',
    usage_title: 'Usage & Quotas', usage_sub: 'Account quota remainder and call distribution (total requests from the persistent ledger, all-time; the list below shows the latest 500 entries)',
    usage_today: 'Today tokens', usage_week: '7-day tokens', usage_requests: 'Total requests', usage_tracked: 'detail buffer',
    usage_cache_hit: 'Cache hit', usage_cache_read: 'cache read', usage_cache_write: 'cache write', usage_cache_short: 'cache', usage_in: 'in', usage_out: 'out',
    usage_quota_title: 'Account quota & ratio',
    usage_by_caller: 'By caller', usage_by_provider: 'By provider', usage_by_model: 'By model (Top 8)',
    usage_owner: 'Owner (master key)', usage_no_quota: 'No quota snapshot yet; click "Quota" on an account first', usage_total: 'total',
    usage_until: 'until', usage_req_unit: ' req', usage_empty: 'No calls recorded',
    usage_reload: 'Refresh', usage_reloading: 'Refreshing…',
    usage_stats: 'Usage stats', us_7d: '7 days', us_30d: '30 days', us_all: 'All', us_days_fmt: 'last {n} days', us_other: 'Other', us_no_data: 'No calls yet',
    dash_title: 'Dashboard', dash_sub: 'Account quotas and API status at a glance', client_version: 'Client version',
    dash_refresh_quotas: 'Refresh quotas', dash_checkin_all: 'Check in / claim now',
    dash_refresh_tokens: 'Refresh all tokens', refresh_tokens_busy: 'Refreshing all tokens…',
    refresh_tokens_ok: 'All refreshed ({x})', refresh_tokens_part: 'Done: {x} ok, {y} failed',
    local_sync_badge: 'local sync', local_sync_tip: 'No refreshToken for this account: TokenHub re-reads the local client session to renew before expiry; if the local client is not logged in either, re-login is required after the token expires',
    dash_quick_api: 'Quick API', api_base_url: 'Base URL',
    dash_api_hint: 'Fill the Base URL and API Key above into any OpenAI / Anthropic compatible client. Use "provider:model" prefixes to pick a provider, e.g. trae:glm-5.2.',
    acct_title: 'Accounts', acct_sub: 'Multi-account login, quota view and auto claiming',
    api_title: 'API', api_sub: 'OpenAI / Anthropic compatible endpoints & examples',
    api_compat: 'Endpoints: POST /v1/chat/completions (OpenAI), POST /v1/messages (Anthropic), GET /v1/models. Auth: Authorization: Bearer <API Key>',
    api_models: 'Models', models_short: 'models', reload: 'Reload',
    models_search: 'Search models…', models_total: '{x} models in total', models_copy: 'click to copy',
    models_ctx: 'ctx', models_think: 'reasoning', models_vision: 'vision', models_tools: 'tools', models_credit_rate: 'credit rate',
    models_out: 'max output', models_rate: 'rate', models_status: 'status', models_name: 'model',
    lan_label: 'LAN share address (reachable by others on the same network)',
    lan_hint_on: 'Send this address plus the API Key below to the other person. Warning: they will consume YOUR account quota — share only with people you trust.',
    lan_hint_off: 'Currently listening on 127.0.0.1 (local only). To let others call the API: set Listen host to 0.0.0.0 in Settings, save and restart, then allow it through the Windows firewall prompt.',
    /* Public sharing */
    pub_label: 'Public share URL (callable from anywhere on the internet)',
    pub_btn_on: 'Start public share', pub_btn_off: 'Stop public share',
    pub_st_off: 'Off. When started, a bore.pub URL is generated (random port each time).',
    pub_st_starting: 'Connecting to the public relay… (first connect may take 10-30 s)',
    pub_st_up: 'Active ✅ Anyone can call this URL (must use a share key below).',
    pub_st_error: 'Failed: ',
    pub_hint: '🔒 Security: only the API is exposed — the panel and credentials stay private; the tunnel makes outbound connections only, no inbound ports opened. Others must present a share key to call.',
    fmt_oai_base: 'OpenAI · Base URL (auto /v1)',
    fmt_oai_v1: 'OpenAI · ends with /v1',
    fmt_oai_full: 'OpenAI · full endpoint /v1/chat/completions',
    fmt_ant_full: 'Anthropic · full endpoint /v1/messages',
    fmt_models: 'Model list /v1/models',
    key_fmt_dash: 'Key · Original (sk-th-…)',
    key_fmt_under: 'Key · Compatible (sk_th_…, underscores)',
    /* usage log */
    usage_log_title: 'Usage Log', usage_log_detail: 'Call Details',
    usage_hint: 'Token consumption per API call (last 500 kept, including failed ones). Calls via a share key show its name.',
    usage_time: 'Time', usage_caller: 'Caller', usage_prov: 'Provider', usage_model: 'Model',
    usage_tokens: 'Tokens (in+out)', usage_dur: 'Took', usage_status: 'Status',
    usage_owner: 'Owner (main key)', usage_ok: 'OK', usage_fail: 'Failed',
    usage_empty: 'No calls yet — send a message to try it',
    /* Share keys */
    share_title: 'Share keys (dedicated keys for others)',
    share_hint: 'Each key can toggle providers and cap usage (measured in tokens; 0 = unlimited). WorkBuddy / Trae points cannot be read per-request, so token usage is used as an approximation — set conservative limits. Never send out your main API Key; send a share key instead.',
    share_create: 'Create share key', share_name_ph: 'Name (e.g. for Alice)',
    share_limit_wb: 'points cap', share_limit_trae: 'points cap', share_limit_zc: 'tokens cap', share_limit_qw: 'tokens cap', share_limit_ol: 'tokens cap',
    share_limit_free: 'tokens cap',
    share_models_ph: 'Allowed models (comma-separated, empty = all)',
    share_none: 'No share keys yet — create one below',
    share_used: 'Used', share_times: ' reqs',
    share_del_confirm: 'Delete this share key? The holder will lose access immediately.',
    share_created: 'Share key created',
    logs_title: 'Logs', logs_sub: 'Live logs (last 600 entries)', logs_clear: 'Clear view',
    set_title: 'Settings', set_sub: 'Click Save after changes; host/port need a restart',
    save: 'Save', cancel: 'Cancel', close: 'Close', confirm: 'OK',
    prov_workbuddy: 'WorkBuddy / CodeBuddy', prov_trae: 'Trae', prov_zcode: 'ZCode (GLM)',
    prov_qwen: 'Qwen (Web)', prov_ollama: 'Ollama (local models)',
    prov_free: 'Kilo (free tier)', free_hint: 'No account or key needed — calls the free pool of Kilo\'s public gateway. Upstream may log prompts; do not send sensitive data.',
    prov_opencode: 'OpenCode (free tier)', oc_hint: 'No account or key needed — calls opencode.ai\'s free tier exactly like the official client. Upstream may log prompts; do not send sensitive data.',
    prov_custom: 'External APIs (custom)',
    custom_title: 'Add external API', custom_edit_title: 'Edit external API',
    custom_nick: 'Name (shown in panel)', custom_nick_ph: 'e.g. DeepSeek / Moonshot / some relay',
    custom_base: 'Base URL', custom_base_ph: 'e.g. https://api.deepseek.com (/v1 auto-appended); for official GPT use https://api.openai.com (ECH direct, no VPN needed)',
    custom_key: 'API Key', custom_key_ph: 'sk-…',
    custom_style: 'API style',
    custom_style_openai: 'OpenAI compatible (DeepSeek / Moonshot / SiliconFlow / OpenRouter…)',
    custom_style_anthropic: 'Anthropic compatible (Claude official / relays)',
    custom_models: 'Models (optional, comma-separated)', custom_models_ph: 'e.g. deepseek-chat, deepseek-reasoner; empty = auto-discover',
    custom_slug: 'Model prefix (optional)', custom_slug_ph: 'e.g. deepseek → use deepseek:model to route here',
    custom_slug_tip: 'Each external API uses its own prefix; no conflicts',
    custom_test: 'Test connection', custom_testing: 'Testing…',
    custom_test_ok: 'Connected, found {x} models',
    custom_test_none: 'Connected, but no models found (fill the model list manually)',
    custom_edit: 'Edit',
    custom_meta_addr: 'URL',
    share_limit_ol: 'tokens limit',
    login_qw_title: 'Add Qwen Web Account',
    login_ds_title: 'Add DeepSeek Web Account',
    ds_b_import: 'One-click browser import (recommended)', ds_b_starting: 'Launching browser…',
    ds_b_waiting: 'Waiting for login: sign in to chat.deepseek.com in the popup browser (phone/email code); it will be imported automatically',
    ds_b_nobrowser: 'No local browser (Edge/Chrome) found', ds_b_timeout: 'Import timed out: please retry, or paste the token manually',
    ds_b_manual_divider: '—— Or paste token manually ——',
    login_ds_token: 'userToken (the "token" field of localStorage userToken)',
    login_ds_token_ph: 'F12 → Application → Local Storage → chat.deepseek.com → userToken',
    login_ds_nick: 'Nickname (optional)', login_ds_save: 'Save account', login_ds_saved: 'DeepSeek account added',
    prov_deepseek: 'DeepSeek Web',
    ds_b_start: 'Open browser to sign in',
    login_qw_s1: 'Sign in at chat.qwen.ai in your browser',
    login_qw_s2: 'F12 → Network → send any message → find the chat/completions request → copy the token after "Bearer " in the Authorization request header',
    login_qw_token: 'Access Token (string after Bearer)', login_qw_nick: 'Nickname (optional)',
    login_qw_save: 'Save account', login_qw_saved: 'Qwen account added',
    qw_b_import: 'One-click browser import (recommended)', qw_b_starting: 'Launching browser…',
    qw_verify: 'Verify', qw_verify_tip: 'Open a browser to pass the WAF slider check; the account recovers automatically afterwards', qw_verify_started: 'Verify window opened: complete the slider in the popup browser; it takes effect automatically', qw_verify_done: '✅ Verification passed, account restored', qw_verify_fail: 'Cannot start verification', qw_verify_timeout: 'Verification timed out (5 min): please retry',
    qw_b_nosig: 'Account imported, but WAF signature not captured', qw_b_nosig_retry: '⚠️ Account saved, but the WAF signature (bx-ua) was not captured — browse normally in the opened browser window for a few seconds (complete the slider if shown), then click one-click import again',
    qw_b_waiting: 'Login window opened: sign in to Qwen there, it will be imported automatically (no F12 needed)',
    qw_b_nobrowser: 'Edge/Chrome not found, paste the token manually',
    qw_b_timeout: 'Browser launch timed out, close old Qwen login windows and retry',
    qw_b_manual_divider: '—— Or paste token manually (F12) ——',
    prov_off: 'disabled',
    accounts: 'Accounts', active: 'Active', remain: 'Remaining',
    acct_add: 'Add account', acct_login: 'Login', acct_manual: 'Manual import', acct_import_local: 'Import from local ZCode',
    acct_none: 'No accounts yet. Click "Add account" to start.',
    st_on: 'OK', st_off: 'Disabled', st_dead: 'Credential dead', st_cooling: 'Cooling down', st_expiring: 'Token expiring',
    token_expiry: 'Token expiry', last_checkin: 'Last check-in', never: '—',
    act_quota: 'Quota', act_checkin: 'Check-in', act_refresh: 'Refresh token', act_enable: 'Enable', act_disable: 'Disable', act_delete: 'Delete',
    act_copy_rt: 'Copy RT', no_rt: 'No refreshToken for this account (may come from local import)',
    act_switch_ide: 'Use in Trae', act_switch_ide_tip: 'Restart the local Trae client logged in as this account; the current login session is saved back to the pool first',
    act_capture: 'Capture session', act_capture_tip: 'Capture the current local Trae login session (auth envelope + fresh token) into this account',
    confirm_switch_ide: 'The local Trae client will be closed and restarted as this account.\n\n· The current login session is saved back to the pool first\n· Save your unsaved work in Trae first\n\nContinue?',
    act_raw: 'Raw data', raw_title: 'Raw quota sources (upstream responses)',
    confirm_delete: 'Delete this account? Its credentials will be removed from this machine.',
    checkin_ok: 'Check-in / claim finished', quota_ok: 'Quota refreshed', saved_ok: 'Saved', copied: 'Copied',
    quota_busy: 'Refreshing quotas…', checkin_busy: 'Running check-in…',
    no_quota: 'Not queried', op_fail: 'Operation failed',
    login_wb_title: 'Add WorkBuddy / CodeBuddy account', login_wb_realm: 'Site',
    realm_cn: 'China (CodeBuddy)', realm_global: 'International (WorkBuddy)',
    login_wb_s1: '1. Click the button below to open the authorization page and sign in;',
    login_wb_s2: '2. The account will be added automatically after authorization (up to 5 min).',
    open_auth: 'Open authorization page', waiting: 'Waiting for authorization…', login_ok: 'Added', login_fail: 'Failed',
    login_trae_title: 'Add Trae account',
    login_trae_s1: '1. Click the button below to open the TRAE authorization page (QR or phone login);',
    login_trae_s2: '2. After login the browser redirects to a 127.0.0.1 page and the panel completes automatically;',
    login_trae_s3: '3. If the browser shows "site unreachable", paste the full address-bar URL below and submit.',
    paste_callback: 'Paste callback URL (optional)', submit_callback: 'Submit callback URL',
    login_zc_title: 'Add ZCode account', login_zc_provider: 'Channel',
    zc_bigmodel: 'Zhipu BigModel (China)', zc_zai: 'Z.ai (International)',
    login_zc_s1: '1. Pick a channel and click "Open authorization page", then sign in to Zhipu / Z.ai;',
    login_zc_s2: '2. Credentials are fetched automatically once authorized (up to 10 min).',
    import_local_desc: 'Reads the currently logged-in account of the local ZCode client (~/.zcode/v2/credentials.json), decrypts and imports it.',
    import_local_ok: 'Imported from local client', import_local_none: 'No local login detected',
    import_wbs_btn: 'Import wb-switch file',
    import_wbs_tip: 'wb-switch is a third-party WorkBuddy account switcher. Drop its exported JSON array onto the button (or click to pick a file) to bulk-import accounts deduplicated by UID: existing accounts get refreshed credentials, new ones are added.',
    import_wbs_reading: 'Parsing file…',
    import_wbs_found: '{n} record(s)',
    import_wbs_added: '{a} new', import_wbs_updated: '{b} updated',
    import_wbs_skipped: '{c} skipped', import_wbs_invalid: '{d} invalid',
    import_wbs_confirm: 'Confirm import', import_wbs_cancel: 'Cancel',
    import_wbs_done: 'Imported: {a} new, {b} updated, {c} skipped, {d} invalid',
    import_wbs_nothing: 'Nothing to import',
    import_wbs_until: 'expires', import_wbs_expired: 'expired',
    import_wbs_act_added: 'new', import_wbs_act_updated: 'updated',
    import_wbs_act_skipped: 'skipped', import_wbs_act_invalid: 'invalid',
    import_wbs_realm_cn: 'CN', import_wbs_realm_intl: 'Intl',
    import_wb_decrypting: 'Reading local sessions (intl edition needs the running client to recover the decryption key, ~1 min — keep the client open)…',
    import_wb_btn: 'Import from local CodeBuddy', import_trae_btn: 'Import from local Trae',
    manual_title: 'Manual import', manual_provider: 'Provider', manual_realm: 'Realm (workbuddy: cn/global; zcode: bigmodel/zai)',
    manual_access: 'AccessToken (ZCode: zcode JWT)', manual_refresh: 'RefreshToken (optional; trae/workbuddy auto-renew)',
    manual_uid: 'UID (optional)', manual_nick: 'Display name (optional)',
    act_switch_ide: 'Switch IDE', act_capture: 'Capture', act_migrate: 'Migrate',
    act_switch_ide_tip: 'Switch local Trae to this account (current login is saved back first)',
    act_capture_tip: 'Capture current local Trae login into this account',
    act_migrate_tip: 'Migrate local Trae AI sessions to this account (requires DB key)',
    mig_title: 'Trae AI Session Migration',
    mig_desc: 'Migrate all AI chat sessions of the current local Trae login to the target account (auto-switches login and restarts Trae afterwards).',
    mig_key_label: 'AI DB SQLCipher key (64-hex)',
    mig_key_saved: 'saved',
    mig_key_missing: 'not set',
    mig_key_ph: 'Paste 64-hex key (leave empty to use saved key)',
    mig_warn: '⚠️ This rewrites the Trae database (auto backup .bak-*); quit Trae normally first; no-op if target is current login.',
    mig_start: 'Start migration',
    mig_done: 'Done: migrated {migrated} sessions (target native {native}), login switched.',
    mig_fail: 'Migration failed',
    zc_plans: 'Claimable campaigns', zc_claim: 'Claim', zc_no_plans: 'No claimable campaign right now', zc_claiming: 'Claiming…',
    zc_claim_ok: 'Claimed', zc_claim_already: 'Already claimed earlier, no need to repeat', zc_captcha_title: 'Security check', zc_captcha_hint: 'This campaign requires a slider captcha; claiming retries automatically after verification', zc_captcha_load_fail: 'Failed to load captcha component, check your network and retry', zc_captcha_retry: 'Retry',
    zc_auto_claim: '🤖 Auto claim', zc_auto_running: 'Auto sliding, please do not move the mouse…', zc_auto_fail: 'Auto slide failed; please finish it manually',
    zc_pending_title: '{n} campaign(s) awaiting slider verification (auto-claim hit captcha)', set_zcode_shape_hint: 'overwrite=replace system with client request shape (most reliable); prepend=prepend; off=disable',
    set_listen_host: 'Listen host', set_listen_host_d: '127.0.0.1 for local only; 0.0.0.0 for LAN (restart required)',
    set_listen_port: 'Port', set_api_key: 'API Key', set_regen_key: 'Regenerate',
    set_default_provider: 'Default provider', set_auto_checkin: 'Daily auto check-in',
    set_auto_checkin_d: 'WorkBuddy CN daily check-in and Trae daily check-in (+200 credits/day)',
    set_wb_keepalive: 'WorkBuddy intl keep-alive', set_wb_keepalive_d: 'Intl has no check-in API; keep active with one tiny chat per day',
    set_zcode_claim: 'ZCode campaign auto-claim', set_zcode_claim_d: 'Poll and claim ZCode campaign plans automatically',
    set_zcode_interval: 'ZCode claim poll interval (minutes)',
    set_zcode_shape: 'ZCode request-shape injection', set_zcode_shape_d: 'overwrite=replace system with client shape (most reliable); prepend=prepend; off=disable',
    set_clean_history: 'Web incognito (Qwen / DeepSeek)', set_clean_history_d: 'Auto-delete the upstream web session after each API call; nothing piles up in web history',
    set_ds_keep: 'DeepSeek token keep-alive', set_ds_keep_d: 'A hidden browser keeps a DeepSeek page open and syncs rotated tokens automatically; uses a little memory',
    set_ds_pass: 'DeepSeek official key passthrough', set_ds_pass_d: 'When a client presents its own official key (sk-…, not a panel key), requests are proxied verbatim to api.deepseek.com: native tools, server-side search and the Search API all work; the key is never stored and billing goes to the client account',
    set_quota_refresh: 'Quota auto refresh (seconds, 0.5 allowed, 0=off)',
    set_opt_compact: 'Token saver: compact JSON', set_opt_compact_d: 'Minify JSON whitespace in requests; zero information loss, saves input tokens',
    set_opt_dedup: 'Token saver: fold duplicates', set_opt_dedup_d: 'Identical large content repeated in one conversation keeps only the newest copy; older ones fold into a one-line marker',
    set_opt_neardup: 'Token saver: near-duplicate folding (deep)', set_opt_neardup_d: 'Same-tool results ≥90% identical keep only the newest copy; saves more than exact folding. The model uses the newest result',
    set_accel: 'Network accelerator (local)', set_accel_d: 'Listed domains (WorkBuddy intl, GitHub, etc.) go through the local proxy; everything else stays direct. Existing proxies (Watt/Clash) are backed up and chained. ChatGPT direct: with acceleration on and the DoH certificate below installed, set browser Secure DNS to https://127.0.0.1:18688/dns-query (email login works, Google login does not)',
    set_accel_cert: 'DoH certificate (for ChatGPT direct)', set_accel_cert_d: 'Edge/Chrome Secure DNS only accepts https URLs: click to install the local certificate (confirm the Windows dialog), then set browser Secure DNS to https://127.0.0.1:18688/dns-query', set_accel_cert_btn: 'Install',
    accel_cert_ok: 'Certificate installed. Set Edge Secure DNS to https://127.0.0.1:18688/dns-query',
    set_oc_proxies: 'OpenCode egress proxy pool', set_oc_proxies_d: 'One proxy per line; requests rotate across exits to spread free-tier quota, and an exit hitting 429 cools down and traffic moves on. Empty = system proxy/direct; takes effect immediately',

    set_pj: 'Armor-piercing (prompt injection)',
    set_pj_d: 'On by default. Fronts go into the system prompt (long-lived); templates wrap the last user message. "Auto" probes each model and remembers what works. Results vary by model.',
    set_pj_on: 'Enable armor-piercing', set_pj_strategy: 'Strategy', set_pj_scope: 'Scope',
    set_pj_scope_all: 'All providers (default)', set_pj_scope_ollama: 'Local Ollama only (legacy)',
    set_pj_lean: 'Lean mode (save tokens)', set_pj_lean_d: 'Inject lean fronts (≈1/3 cost); over-budget injections also degrade to this tier.',
    set_pj_budget: 'Injection budget (chars)', set_pj_budget_d: 'Total character cap for front+template; auto-degrades when over. 0 = default 6000.',
    set_pj_compact: 'Fold duplicate fronts', set_pj_compact_d: 'Fold repeated armor segments in history into one marker (default on).',
    set_pj_reset: 'Clear auto memory', set_pj_reset_ok: 'Auto memory cleared; the next request will re-probe',
    set_pj_status: 'Status', set_pj_st_on: 'Enabled', set_pj_st_off: 'Disabled', set_pj_st_noop: 'Enabled but strategy is off — nothing is injected',
    set_pj_st_models: 'Auto memory', set_pj_st_none: 'No records yet',
    pj_auto_model: 'Model', pj_auto_strategy: 'Remembered strategy', pj_auto_ops: 'Actions', pj_auto_del: 'Clear',
    pj_auto_del_ok: 'Auto memory for {m} cleared; the next request will re-probe', pj_auto_del_fail: 'Clear failed',
    set_reqdump: 'Request snapshot (diagnostics)', set_reqdump_d: "Save raw client requests to data/reqdump (last 8 kept) to diagnose \"model can't find tools\"; keep off for daily use",
    set_auto_update: 'Auto update', set_auto_update_d: 'Checks GitHub releases every 6 hours; auto-downloads, swaps and restarts on a new build',
    upd_check: 'Check now', upd_checking: 'Checking…', upd_cur: 'Current', upd_latest: 'Latest', upd_state_up_to_date: 'Up to date', upd_state_updated: 'Updated, restarting', upd_state_failed: 'Failed', upd_state_pending_restart: 'Restart to apply', upd_none: 'Not checked yet',
    set_pj_off: 'Off',
    us_saved: 'Saved by token optimization', us_saved_tip: 'Estimated input tokens saved by gateway optimization (JSON compaction + duplicate folding), {n}',

    set_trae_switch: 'Auto-switch when Trae credits exhausted',
    set_trae_switch_d: 'Requires quota refresh. Drained Trae accounts are switched out automatically and return once credits recover',
    set_refresh_skew: 'Refresh token skew (minutes)',
    set_expose_prefix: 'Expose provider:model variants in model list',
    set_refresh_skew: 'Refresh token skew (minutes)',
    ex_curl: '# OpenAI style\ncurl {{BASE}}/v1/chat/completions \\\n  -H "Authorization: Bearer {{KEY}}" \\\n  -H "Content-Type: application/json" \\\n  -d \'{\n    "model": "{{MODEL}}",\n    "stream": true,\n    "messages": [{"role": "user", "content": "Hi"}]\n  }\'',
    ex_cherry: 'Cherry Studio → Settings → Provider → Add OpenAI-compatible provider:\n\n  API Host:  {{BASE}}\n  API Key:   {{KEY}}\n  Models:    add manually (see model list below)\n\nOr as Anthropic provider:\n\n  API Host:  {{BASE}}\n  API Key:   {{KEY}}',
    ex_claude: '# Claude Code (env vars)\nset ANTHROPIC_BASE_URL={{BASE}}\nset ANTHROPIC_AUTH_TOKEN={{KEY}}\nclaude\n\n# or ~/.claude/settings.json:\n{\n  "env": {\n    "ANTHROPIC_BASE_URL": "{{BASE}}",\n    "ANTHROPIC_AUTH_TOKEN": "{{KEY}}"\n  }\n}',
    ex_cline: 'Cline / Roo Code → Provider "OpenAI Compatible":\n\n  Base URL:  {{BASE}}/v1\n  API Key:   {{KEY}}\n  Model:     {{MODEL}}',
    ex_sdk: 'from openai import OpenAI\n\nclient = OpenAI(\n    base_url="{{BASE}}/v1",\n    api_key="{{KEY}}",\n)\nresp = client.chat.completions.create(\n    model="{{MODEL}}",\n    messages=[{"role": "user", "content": "Hello"}],\n)\nprint(resp.choices[0].message.content)',
    ex_anthropic: 'from anthropic import Anthropic\n\nclient = Anthropic(\n    base_url="{{BASE}}",\n    api_key="{{KEY}}",\n)\nmsg = client.messages.create(\n    model="{{MODEL}}",\n    max_tokens=4096,\n    messages=[{"role": "user", "content": "Hello"}],\n)\nprint(msg.content)',
    logs_empty: 'No logs yet',
  }
};

let LANG = localStorage.getItem('th_lang') || 'zh';
function t(key) { return (I18N[LANG] && I18N[LANG][key]) || I18N.zh[key] || key; }

function applyI18n() {
  document.documentElement.lang = LANG === 'zh' ? 'zh-CN' : 'en';
  document.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
  document.querySelectorAll('[data-i18n-ph]').forEach(el => { el.placeholder = t(el.dataset.i18nPh); });
  document.getElementById('langSel').value = LANG;
  renderProviders();
  renderAccounts();
  renderExamples();
  renderSettings();
  renderModels(modelCache);
  const sc = $('#shareCreate');
  if (sc) sc.dataset.built = '';
  renderShares();
  updatePubUI();
  renderPricesTable(); // 价格页随语言切换刷新列头
}

/* ───────────────────────── helpers ───────────────────────── */
const $ = sel => document.querySelector(sel);
const $$ = sel => Array.from(document.querySelectorAll(sel));

function toast(msg, isErr) {
  const el = $('#toast');
  el.textContent = msg;
  if (isErr) el.style.color = 'var(--red)'; else el.style.color = '';
  el.classList.add('show');
  clearTimeout(el._t);
  el._t = setTimeout(() => el.classList.remove('show'), 2600);
}

async function api(path, opts) {
  const res = await fetch(path, opts);
  let body = null;
  try { body = await res.json(); } catch {}
  if (!res.ok) {
    const msg = (body && body.error) ? body.error : ('HTTP ' + res.status);
    throw new Error(msg);
  }
  return body;
}

function post(path, data) {
  return api(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(data || {}) });
}

// copyText 复制到剪贴板；127.0.0.1 下用 clipboard API，
// 局域网 http 无 secure context，降级为 execCommand。
async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    document.execCommand('copy');
    ta.remove();
  }
}

/* ───────────────── ZCode 活动领取（含验证码重试） ───────────────── */

// zcClaim 领取一个套餐；返回 'ok' | 'captcha'（需验证码） | 'fail'（其他错误，已 toast）
async function zcClaim(a, planId, captchaParam, region) {
  try {
    const res = await post('/api/panel/zcode/claim', { id: a.id, planId, captchaParam, region });
    toast((res.planName || planId) + ' · ' + (res.already ? t('zc_claim_already') : t('zc_claim_ok')));
    await loadOverview();
    return 'ok';
  } catch (e) {
    if (/3007|3012|验证码|captcha/i.test(e.message)) return 'captcha';
    toast(e.message, true);
    return 'fail';
  }
}

// loadAliyunCaptcha 加载官方验证码 SDK：优先本机内置版（同源 /captcha.js，随 exe 分发，不依赖外网），
// 失败再依次尝试阿里云 CDN。
function loadAliyunCaptcha() {
  const urls = ['/captcha.js',
    'https://o.alicdn.com/captcha-frontend/aliyunCaptcha/AliyunCaptcha.js',
    'https://g.alicdn.com/captcha-frontend/aliyunCaptcha/AliyunCaptcha.js'];
  return new Promise((resolve, reject) => {
    if (window.initAliyunCaptcha) return resolve();
    let i = 0;
    const tryNext = () => {
      if (i >= urls.length) return reject(new Error('all captcha sources failed'));
      const s = document.createElement('script');
      s.src = urls[i++];
      s.onload = () => {
        if (window.initAliyunCaptcha) resolve();
        else { s.remove(); tryNext(); } // 200 空响应等异常：SDK 未定义则换下一个源
      };
      s.onerror = () => { s.remove(); tryNext(); };
      document.head.appendChild(s);
    };
    tryNext();
  });
}

// zcCaptchaModal 渲染阿里云滑块验证码（官方 SDK，popup 模式），通过后带参重试领取。
// auto=true 时先尝试 SendInput 自动滑块（仅窗口模式），失败回落手动。
// 同账号同活动同时只允许一个弹窗：定时任务派发的弹窗与手动领取弹窗可能撞车，
// 后开的不重复弹（复用同一 Promise），关窗时自动清理。
// 返回 Promise<{ok:boolean}>。
function zcCaptchaModal(a, planId, cfg, auto) {
  const key = ((a && a.id) || '') + '|' + planId;
  window._zcCaptchaModals = window._zcCaptchaModals || {};
  if (window._zcCaptchaModals[key]) return window._zcCaptchaModals[key];
  const pr = zcCaptchaModalRun(a, planId, cfg, auto);
  window._zcCaptchaModals[key] = pr;
  const cleanup = () => { delete window._zcCaptchaModals[key]; };
  pr.then(cleanup, cleanup);
  return pr;
}

function zcCaptchaModalRun(a, planId, cfg, auto) {
  const pick = (...keys) => { for (const k of keys) { if (cfg[k]) return cfg[k]; } return ''; };
  const scene = pick('sceneId', 'SceneId', 'scene', 'scene_id');
  const prefix = pick('prefix', 'Prefix') || 'aliyunCaptcha';
  const region = pick('region', 'Region', 'captchaRegion');
  return new Promise(async (resolve) => {
    showModal(t('zc_captcha_title'), `
      <div style="margin-bottom:10px" id="captchaHint">${t('zc_captcha_hint')}</div>
      <div id="captcha-element"></div>
      <div class="foot"><button id="captcha-button">${t('zc_claim')}</button></div>
      <div id="captchaErr" style="display:none;text-align:center;padding:6px 0">
        <span id="captchaErrMsg" style="color:var(--danger,#e5615c);font-size:13px"></span>
        <button class="sm" id="captchaRetry" style="margin-left:8px">${t('zc_captcha_retry')}</button>
      </div>`);
    const finish = (ok) => { closeModal(); resolve({ ok }); };
    const hint = (msg) => { const el = $('#captchaHint'); if (el) el.textContent = msg; };
    const sleep = (ms) => new Promise(r => setTimeout(r, ms));
    const findCaptchaIframe = () => {
      for (const f of document.querySelectorAll('iframe')) {
        if (/captcha|aliyun/i.test(f.src || '')) return f;
      }
      return null;
    };
    // autoSlideOnce：点开弹窗 → 定位滑块 iframe → 算屏幕物理坐标 → 后端 SendInput 拟人拖拽
    const autoSlideOnce = async () => {
      let ifr = findCaptchaIframe();
      if (!ifr) {
        const btn = $('#captcha-button');
        if (btn) btn.click();
        for (let k = 0; k < 20 && !ifr; k++) { await sleep(250); ifr = findCaptchaIframe(); }
      }
      if (!ifr) return false;
      const r = ifr.getBoundingClientRect();
      const dpr = window.devicePixelRatio || 1;
      const x1 = Math.round((window.screenX + r.left + Math.max(24, r.width * 0.1)) * dpr);
      const y1 = Math.round((window.screenY + r.top + r.height * 0.5) * dpr);
      const x2 = Math.round((window.screenX + r.left + r.width - Math.max(26, r.width * 0.1)) * dpr);
      window._zcSlideDone = null;
      try { await post('/api/panel/zcode/slider-rect', { x1, y1, x2, y2: y1 }); } catch { return false; }
      for (let k = 0; k < 40; k++) { await sleep(250); if (window._zcSlideDone !== null) break; }
      return window._zcSlideDone === true;
    };
    const tryAutoSlide = async () => {
      hint(t('zc_auto_running'));
      for (let i = 0; i < 3; i++) {
        if (await autoSlideOnce()) return true;
        await sleep(1200); // SDK 会自动刷新出新的滑块
      }
      hint(t('zc_auto_fail'));
      return false;
    };
    const boot = async () => {
      $('#captchaErr').style.display = 'none';
      try {
        await loadAliyunCaptcha();
        window.initAliyunCaptcha({
          SceneId: scene, prefix, region, mode: 'popup',
          element: '#captcha-element', button: '#captcha-button',
          captchaVerifyCallback: async (captchaVerifyParam) => {
            const r = await zcClaim(a, planId, captchaVerifyParam, region);
            const ok = r === 'ok';
            window._zcSlideDone = ok;
            if (ok) finish(true);
            return { captchaResult: ok, bizResult: ok };
          },
          onBizResultCallback: () => {},
          getInstance: (ins) => { window._zcCaptcha = ins; },
        });
        if (auto) { setTimeout(() => { tryAutoSlide(); }, 400); }
      } catch (e) {
        $('#captchaErrMsg').textContent = t('zc_captcha_load_fail') + (e && e.message ? '（' + e.message + '）' : '');
        $('#captchaErr').style.display = 'block';
      }
    };
    $('#captchaRetry').addEventListener('click', boot);
    await boot();
  });
}

// zcAutoClaimPending 全自动领取：遍历待办（自动领取撞验证码的），逐个自动滑块。
// 后端撞到 3007 时会通过 webview 调用这里；横幅上的「🤖 一键自动领取」也走这里。
window.zcAutoClaimPending = async function () {
  if (window._zcAutoRunning) return;
  window._zcAutoRunning = true;
  try {
    const pend = await api('/api/panel/zcode/pending');
    for (const p of (pend.pending || [])) {
      try {
        // 开弹窗前再确认一次仍在待办（用户可能已在活动列表手动领掉），避免无谓弹滑块
        const now = await api('/api/panel/zcode/pending');
        if (!(now.pending || []).some(x => x.accountId === p.accountId && x.planId === p.planId)) continue;
        const cc = await api(`/api/panel/zcode/captcha-config?id=${encodeURIComponent(p.accountId)}`);
        await zcCaptchaModal({ id: p.accountId }, p.planId, cc.captcha || {}, true);
      } catch (e) { /* 单个失败继续下一个 */ }
    }
    await loadOverview();
  } finally { window._zcAutoRunning = false; }
};

// migrateSessionsModal Trae AI 会话迁移：密钥设置 → 启动 → 实时日志。
async function migrateSessionsModal(a) {
  const keyState = await api('/api/panel/trae/dbkey');
  showModal(t('mig_title'), `
    <div style="margin-bottom:8px;opacity:.75;font-size:13px">${t('mig_desc')}</div>
    <div class="field"><label>${t('mig_key_label')} ${keyState.set ? `<span style="opacity:.6">(${t('mig_key_saved')} ${esc(keyState.hint)})</span>` : `<span style="color:var(--danger,#e5615c)">${t('mig_key_missing')}</span>`}</label>
      <input id="migKey" type="password" placeholder="${t('mig_key_ph')}" style="width:100%">
    </div>
    <div style="margin:8px 0;color:var(--danger,#e5615c);font-size:12px">${t('mig_warn')}</div>
    <div class="foot"><button id="migStart" class="primary">${t('mig_start')}</button></div>
    <div id="migLog" class="codebox" style="max-height:40vh;overflow:auto;display:none;margin-top:8px;font-size:12px"></div>`);
  $('#migStart').addEventListener('click', async () => {
    const key = $('#migKey').value.trim();
    try {
      if (key) await post('/api/panel/trae/dbkey', { key });
      await post(`/api/panel/account/${a.id}/migrate-sessions`, {});
    } catch (e) { toast(e.message, true); return; }
    $('#migStart').disabled = true;
    const box = $('#migLog');
    box.style.display = 'block';
    let lastLen = -1;
    const timer = setInterval(async () => {
      try {
        const st = await api('/api/panel/trae/migrate-status');
        if (st.logs.length !== lastLen) {
          lastLen = st.logs.length;
          box.textContent = st.logs.join('\n');
          box.scrollTop = box.scrollHeight;
        }
        if (!st.running) {
          clearInterval(timer);
          if (st.result && st.result.ok) {
            box.textContent += '\n✅ ' + t('mig_done')
              .replace('{migrated}', st.result.migrated).replace('{native}', st.result.native);
            await loadOverview();
          } else {
            box.textContent += '\n❌ ' + (st.result && st.result.error ? st.result.error : t('mig_fail'));
          }
          $('#migStart').disabled = false;
        }
      } catch (e) { clearInterval(timer); toast(e.message, true); }
    }, 1000);
  });
}

// zcPlansModal 列出可领取活动并逐个领取；触发验证码时自动进入滑块流程。
async function zcPlansModal(a) {
  let plans = [];
  try {
    const data = await api(`/api/panel/zcode/plans?id=${encodeURIComponent(a.id)}`);
    plans = data.plans || [];
  } catch (e) {
    toast(e.message, true);
    return;
  }
  const rows = plans.length ? plans.map(pl => `
    <div style="display:flex;align-items:center;justify-content:space-between;gap:8px;padding:8px 0;border-bottom:1px solid var(--border, #333)">
      <div>
        <div>${esc(pl.name || pl.planId)}</div>
        ${(pl.grants && pl.grants.length) ? `<div style="opacity:.75;font-size:12px">${esc(pl.grants.join('；'))}</div>` : ''}
      </div>
      <button class="sm" data-plan="${esc(pl.planId)}">${t('zc_claim')}</button>
    </div>`).join('') : `<div style="opacity:.6">${t('zc_no_plans')}</div>`;
  showModal(t('zc_plans'), `<div>${rows}</div>`);
  const resetBtn = (btn) => { btn.disabled = false; btn.textContent = t('zc_claim'); };
  $$('#addBody [data-plan]').forEach(btn => {
    btn.addEventListener('click', async () => {
      const planId = btn.dataset.plan;
      btn.disabled = true;
      btn.textContent = t('zc_claiming');
      const r = await zcClaim(a, planId, '', '');
      if (r === 'captcha') {
        resetBtn(btn);
        try {
          const cc = await api(`/api/panel/zcode/captcha-config?id=${encodeURIComponent(a.id)}`);
          await zcCaptchaModal(a, planId, cc.captcha || {}, !!(overview && overview.webviewWindow));
        } catch (e) {
          toast(t('zc_captcha_load_fail'), true);
        }
      } else if (r === 'ok') {
        closeModal();
      } else {
        resetBtn(btn);
      }
    });
  });
}
function patch(path, data) {
  return api(path, { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(data || {}) });
}
function del(path) { return api(path, { method: 'DELETE' }); }

function fmtNum(n) {
  if (n === undefined || n === null) return '0';
  n = Number(n);
  if (LANG === 'en') {
    if (Math.abs(n) >= 1e9) return (n / 1e9).toFixed(1) + 'B';
    if (Math.abs(n) >= 1e6) return (n / 1e6).toFixed(1) + 'M';
    if (Math.abs(n) >= 1e3) return (n / 1e3).toFixed(1) + 'K';
    return String(Math.round(n * 100) / 100);
  }
  if (Math.abs(n) >= 1e8) return (n / 1e8).toFixed(1) + '亿';
  if (Math.abs(n) >= 1e4) return (n / 1e4).toFixed(1) + 'w';
  return String(Math.round(n * 100) / 100);
}
function fmtTime(unix) {
  if (!unix) return t('never');
  const d = new Date(unix * 1000);
  const p = x => String(x).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}
function esc(s) {
  return String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}
function copyText(txt) {
  navigator.clipboard.writeText(txt).then(() => toast(t('copied'))).catch(() => {});
}

/* ───────────────────────── tabs ───────────────────────── */
function showPage(name) {
  const item = document.querySelector(`.nav-item[data-page="${name}"]`);
  if (!item) return;
  $$('.nav-item').forEach(i => i.classList.remove('active'));
  item.classList.add('active');
  $$('.page').forEach(p => p.classList.remove('active'));
  $('#page-' + name).classList.add('active');
  try { history.replaceState(null, '', '#' + name); } catch (_) {}
  if (name === 'logs') startLogStream();
  if (name === 'api') {
    // stale-while-revalidate：已有缓存先即时渲染，再后台拉新（变了才重渲染，
    // 避免打断正在输入的搜索框）
    renderModels(!!modelCache);
    if (modelCache) {
      api('/api/panel/models').then(r => {
        if (JSON.stringify(r.models) !== JSON.stringify(modelCache)) {
          modelCache = r.models;
          renderModels(true);
        }
      }).catch(() => {});
    }
  }
  if (name === 'usage') { loadUsage(); loadUsageLog(); loadUsageStats(); startUsageAuto(); }
  else stopUsageAuto();
  if (name === 'prices') loadPrices();
  if (name === 'plugins') loadPlugins();
  // 破甲自动记忆实时刷新：进入设置页立即拉一次，期间 4 秒轮询（仅页面可见时请求）
  if (name === 'settings') { loadPJStatus(); startPJStatusAuto(); }
  else stopPJStatusAuto();
}

// 破甲状态/自动记忆轮询（api/panel/pj/status 很轻，4s 一拉；离开设置页即停）
let pjStatusTimer = null;
function stopPJStatusAuto() {
  if (pjStatusTimer) { clearInterval(pjStatusTimer); pjStatusTimer = null; }
}
function startPJStatusAuto() {
  stopPJStatusAuto();
  pjStatusTimer = setInterval(() => {
    if ($('#page-settings')?.classList.contains('active')) loadPJStatus();
  }, 4000);
}
$$('.nav-item').forEach(item => {
  item.addEventListener('click', () => showPage(item.dataset.page));
});

/* ───────────────────────── 用量页 ───────────────────────── */
function fmtTokens(n) {
  n = Number(n) || 0;
  if (n >= 1e9) return (n / 1e9).toFixed(2) + 'B';
  if (n >= 1e6) return (n / 1e6).toFixed(2) + 'M';
  if (n >= 1e3) return (n / 1e3).toFixed(1) + 'K';
  return String(n);
}
function usageBar(used, total, cls) {
  const pct = total > 0 ? Math.min(100, used / total * 100) : 0;
  const color = pct >= 90 ? 'var(--danger,#e5615c)' : pct >= 70 ? '#e6a23c' : 'var(--ok,#39d98a)';
  return `<div style="background:var(--card2,#222);border-radius:6px;height:8px;overflow:hidden;margin-top:6px">
    <div style="width:${pct.toFixed(1)}%;height:100%;background:${cls || color}"></div></div>`;
}
async function loadUsage() {
  let d;
  try { d = await api('/api/panel/usage-summary'); } catch (e) { toast(e.message, true); return; }
  const tks = d.tokens || {};
  $('#usageCards').innerHTML = `
    <div class="card" style="flex:1;min-width:150px"><div style="opacity:.8;font-size:12px">${t('usage_today')}</div>
      <div style="font-size:22px;font-weight:600;font-variant-numeric:tabular-nums">${fmtTokens(tks.today)}</div>
      <div style="opacity:.75;font-size:12px">${tks.todayReqs || 0} ${t('usage_req_unit').trim()}${tks.cacheHit ? ' · ' + t('usage_cache_hit') + ' ' + Math.round(tks.cacheHit * 100) + '%' : ''}</div></div>
    <div class="card" style="flex:1;min-width:150px"><div style="opacity:.8;font-size:12px">${t('usage_week')}</div>
      <div style="font-size:22px;font-weight:600;font-variant-numeric:tabular-nums">${fmtTokens(tks.week)}</div>
      <div style="opacity:.75;font-size:12px">&nbsp;</div></div>
    <div class="card" style="flex:1;min-width:150px"><div style="opacity:.8;font-size:12px">${t('usage_requests')}</div>
      <div style="font-size:22px;font-weight:600;font-variant-numeric:tabular-nums">${fmtNum(tks.allReqs ?? tks.requests ?? 0)}</div>
      <div style="opacity:.75;font-size:12px">${t('usage_tracked')} ${tks.tracked || 0}</div></div>`;
  // 各账号额度与占比：折叠为一行总积分，点右侧小三角展开完整明细
  const accs = d.accounts || [];
  $('#usageQuotaList').innerHTML = accs.length ? accs.map((x, i) => {
    const pct = x.total > 0 ? (x.used / x.total * 100).toFixed(1) + '%' : '—';
    const unit = x.unit || '';
    const bodyId = `uq-body-${i}`;
    const totalLine = x.total > 0 ? `${fmtNum(x.total)} ${esc(unit)}` : '—';
    return `<div style="padding:8px 0;border-bottom:1px solid var(--border,#333)">
      <div data-qtoggle="${bodyId}" style="display:flex;justify-content:space-between;align-items:center;gap:8px;cursor:pointer;user-select:none">
        <div><b>${esc(x.nickname)}</b> <span class="badge">${esc(x.provider)}</span>
          ${x.plan ? `<span class="badge acc">${esc(x.plan)}</span>` : ''}</div>
        <div style="display:flex;align-items:center;gap:10px">
          <span style="font-variant-numeric:tabular-nums">${totalLine}</span>
          <span class="qtri" style="display:inline-block;font-size:10px;opacity:.7;transition:transform .15s;line-height:1">▼</span>
        </div>
      </div>
      <div id="${bodyId}" style="display:none;padding-top:8px">
        <div style="display:flex;justify-content:space-between;font-size:12px;opacity:.75;margin-bottom:2px">
          <span>${t('usage_in')} ${fmtNum(x.used)}</span><span>${pct}</span>
        </div>${usageBar(x.used, x.total)}
        ${(x.parts && x.parts.length > 1) ? x.parts.map(pt => `
          <div style="margin-top:6px;font-size:12px;opacity:.8">
            ${esc(pt.name)}：${fmtNum(pt.used)} / ${fmtNum(pt.total)} ${esc(pt.unit || '')}${pt.expiresAt ? ` · ${t('usage_until')} ${new Date(pt.expiresAt * 1000).toLocaleString()}` : ''}
          </div>${usageBar(pt.used, pt.total)}`).join('') : ''}
      </div>
    </div>`;
  }).join('') : `<div style="opacity:.55;padding:12px 0">${t('usage_no_quota')}</div>`;
  // 分布
  const rowsHtml = (rows, labelFn) => {
    const max = Math.max(1, ...(rows || []).map(r => r.tokens));
    if (!rows || !rows.length) return `<div style="opacity:.55;padding:8px 0">${t('usage_empty')}</div>`;
    return rows.map(r => {
      const label = labelFn ? labelFn(r.key) : r.key;
      return `<div style="padding:6px 0">
        <div style="display:flex;justify-content:space-between;font-size:13px">
          <span>${esc(label)}</span><span style="opacity:.7">${fmtTokens(r.tokens)} · ${r.requests}${t('usage_req_unit')}</span></div>
        ${usageBar(r.tokens, max, 'var(--acc,#4f8cff)')}</div>`;
    }).join('');
  };
  $('#usageByCaller').innerHTML = rowsHtml(d.byCaller, k => k === 'owner' ? t('usage_owner') : k);
  $('#usageByProvider').innerHTML = rowsHtml(d.byProvider);
  $('#usageByModel').innerHTML = rowsHtml((d.byModel || []).slice(0, 8));
}

/* ───────────────────────── state ───────────────────────── */
let overview = null;
let rawApiKey = ''; // 主 Key 原文（sk-th-…）；兼容版（sk_th_…）仅展示层替换，服务端两种都认
let modelCache = null;
let cfgData = null;

async function loadOverview() {
  try {
    overview = await api('/api/panel/overview');
    // 渠道卡片的模型数：并发拉模型清单（服务端 60s 缓存，开销小）；失败不影响主渲染
    api('/api/panel/models').then(r => { modelCache = r.models || {}; renderProviders(); }).catch(() => {});
    $('#dashBase').value = `http://127.0.0.1:${overview.port}/v1`;
    apiBaseURL = `http://127.0.0.1:${overview.port}`;
    $('#apiBase').value = apiBaseURL;
    $('#dashKey').value = overview.apiKey;
    rawApiKey = overview.apiKey;
    applyKeyFmt();
    const lanEl = $('#lanBase');
    lanBaseURL = `http://${overview.localIP || '127.0.0.1'}:${overview.port}`;
    if (lanEl) lanEl.value = lanBaseURL + '/v1';
    const lanHint = $('#lanHint');
    if (lanHint) {
      const open = overview.host === '0.0.0.0' || overview.host === '::';
      lanHint.textContent = t(open ? 'lan_hint_on' : 'lan_hint_off');
    }
    renderProviders();
    renderAccounts();
    syncAllFmt();
  } catch (e) { toast(e.message, true); }
}

/* ───────────────────────── dashboard ───────────────────────── */
function providerMeta(name) {
  const map = {
    workbuddy: { label: t('prov_workbuddy'), icon: '/icons/workbuddy.png', color: '#3ad98a' },
    trae: { label: t('prov_trae'), icon: '/icons/trae.png', color: '#4f8cff' },
    zcode: { label: t('prov_zcode'), icon: '/icons/zcode.png', color: '#f2b544' },
    qwen: { label: t('prov_qwen'), icon: '/icons/qwen.png', color: '#5b6cff' },
    deepseek: { label: t('prov_deepseek'), icon: '/icons/deepseek.svg', color: '#4d6bfe' },
    ollama: { label: t('prov_ollama'), icon: '/icons/ollama.png', color: '#9aa0a6' },
    free: { label: t('prov_free'), icon: '/icons/free.png', color: '#2dd4bf' },
    opencode: { label: t('prov_opencode'), icon: '/icons/opencode.png', color: '#f59e0b' },
    custom: { label: t('prov_custom'), icon: '/favicon.svg', color: '#b07cff' },
  };
  return map[name] || { label: name, icon: '/favicon.svg', color: '#8b93a5' };
}

function picoImg(name, cls) {
  const meta = providerMeta(name);
  return `<img class="pico ${cls || ''}" src="${meta.icon}" alt="${esc(meta.label)}">`;
}

function renderProviders() {
  if (!overview) return;
  const box = $('#provCards');
  box.innerHTML = '';
  for (const name of ['workbuddy', 'trae', 'zcode', 'qwen', 'deepseek', 'ollama', 'free', 'opencode']) {
    const s = (overview.summary && overview.summary[name]) || { accounts: 0, active: 0, remain: 0, total: 0, unit: '' };
    const meta = providerMeta(name);
    // 客户端软件版本（仅 workbuddy/trae/zcode 提供）
    const ver = (overview.clientVersions && overview.clientVersions[name]) || '';
    const verHtml = ver
      ? `<span class="pver" title="${t('client_version')}">v${esc(ver)}</span>`
      : '';
    const card = document.createElement('div');
    card.className = 'card stat';
    // 中间大数字：额度制渠道（有额度单位，如 ZCode 0 Token 用完也照显）显示剩余额度；
    // 非额度渠道（deepseek/qwen/ollama/kilo/opencode）显示 x个模型
    // 注意：unit 字段缺失时是 undefined，必须先归一为 ''，否则 undefined !== '' 恒真
    const models = (modelCache || {})[name];
    const mCount = Array.isArray(models) ? models.length : null;
    const unit = s.unit || '';
    const numHtml = unit !== ''
      ? `<div class="num">${fmtNum(s.remain)}<small>${esc(unit)}</small></div>`
      : (mCount !== null && mCount > 0
        ? `<div class="num">${mCount}<small>${t('models_short')}</small></div>`
        : `<div class="num" style="opacity:.3">—</div>`);
    card.innerHTML = `
      <div class="label"><span>${picoImg(name)} ${esc(meta.label)}${verHtml}</span><span class="dot ${s.active > 0 ? 'on' : 'off'}"></span></div>
      ${numHtml}
      <div class="label" style="margin-top:6px"><span>${t('accounts')} ${s.accounts} · ${t('active')} ${s.active}</span></div>`;
    box.appendChild(card);
  }
}

async function withBusy(btn, fn, busyText) {
  if (btn.disabled) return;
  const old = btn.textContent;
  btn.disabled = true;
  btn.textContent = busyText;
  try {
    await fn();
  } finally {
    btn.disabled = false;
    btn.textContent = old;
  }
}
// 账号额度折叠行：点整行或右侧小三角展开/收起完整明细
$('#usageQuotaList').addEventListener('click', e => {
  const head = e.target.closest('[data-qtoggle]');
  if (!head) return;
  const body = document.getElementById(head.dataset.qtoggle);
  if (!body) return;
  const open = body.style.display !== 'none';
  body.style.display = open ? 'none' : '';
  const tri = head.querySelector('.qtri');
  if (tri) tri.style.transform = open ? '' : 'rotate(180deg)';
});
$('#btnRefreshQuotas').addEventListener('click', e => withBusy(e.currentTarget, async () => {
  await post('/api/panel/refresh-quotas');
  toast(t('quota_ok'));
  await loadOverview();
}, t('quota_busy')));
$('#btnReloadUsage').addEventListener('click', async () => {
  const btn = $('#btnReloadUsage');
  if (btn.dataset.busy) return;
  btn.dataset.busy = '1';
  const old = btn.textContent;
  btn.textContent = t('usage_reloading');
  try {
    // 先从上游拉一遍全部额度快照（与总览页「刷新全部额度」同源），再渲染用量页
    try { await post('/api/panel/refresh-quotas'); } catch {}
    await loadUsage();
    await loadUsageLog();
    loadUsageStats();
  } finally {
    btn.textContent = old;
    delete btn.dataset.busy;
  }
});

/* 用量页自动刷新：本地数据（今日 tokens / 用量日志）5 秒一轮，尽量及时。
   上游额度不自动刷新（计费接口轮询有触发上游风控的风险），仅手动按钮。 */
let usageAutoTimer = null;
function stopUsageAuto() {
  if (usageAutoTimer) { clearInterval(usageAutoTimer); usageAutoTimer = null; }
}
function startUsageAuto() {
  stopUsageAuto();
  usageAutoTimer = setInterval(async () => {
    if (document.hidden) return;                       // 页面最小化/后台时暂停
    const btn = $('#btnReloadUsage');
    if (btn && btn.dataset.busy) return;               // 手动刷新进行中跳过本轮
    try { await Promise.all([loadUsage(), loadUsageLog()]); } catch {}
  }, 5000);
}
$('#btnCheckinAll').addEventListener('click', e => withBusy(e.currentTarget, async () => {
  await post('/api/panel/checkin-pass');
  toast(t('checkin_ok'));
  await loadOverview();
}, t('checkin_busy')));
$('#btnRefreshTokens').addEventListener('click', e => withBusy(e.currentTarget, async () => {
  const res = await post('/api/panel/refresh-tokens');
  const okN = res.ok || 0, failN = res.failed || 0;
  if (failN === 0) {
    toast(t('refresh_tokens_ok').replace('{x}', okN));
  } else {
    const fails = (res.results || []).filter(r => !r.ok).map(r => `${r.name}: ${r.error}`).join('\n');
    toast(t('refresh_tokens_part').replace('{x}', okN).replace('{y}', failN));
    showModal(t('dash_refresh_tokens'), `<div class="codebox" style="max-height:50vh;overflow:auto;white-space:pre-wrap">${esc(fails)}</div>
      <div class="foot"><button id="rtClose">${t('close')}</button></div>`);
    $('#rtClose').addEventListener('click', closeModal);
  }
  await loadOverview();
}, t('refresh_tokens_busy')));

/* ───────────────────────── accounts ───────────────────────── */
function acctStatus(a) {
  const now = Math.floor(Date.now() / 1000);
  if (!a.enabled) return { cls: '', label: t('st_off') };
  if (a.dead) return { cls: 'err', label: t('st_dead') };
  if (a.cooldownUntil > now) return { cls: 'warn', label: t('st_cooling') };
  if (a.expiresAt && a.expiresAt > 0 && a.expiresAt - now < 86400) return { cls: 'warn', label: t('st_expiring') };
  return { cls: 'ok', label: t('st_on') };
}

// renderZcodePending 自动领取撞到验证码的活动待办横幅（一键进入滑块领取）。
async function renderZcodePending(box) {
  let pend;
  try { pend = await api('/api/panel/zcode/pending'); } catch { return; }
  const list = pend.pending || [];
  if (!list.length) return;
  const el = document.createElement('div');
  el.className = 'card';
  el.style.cssText = 'border:1px solid var(--danger,#e5615c);margin-bottom:12px';
  el.innerHTML = `
    <div style="display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:6px">
      <b style="color:var(--danger,#e5615c)">🔔 ${t('zc_pending_title').replace('{n}', list.length)}</b>
      <button class="sm primary" id="zcAutoAll">${t('zc_auto_claim')}</button>
    </div>` + list.map((p, i) => `
    <div style="display:flex;align-items:center;justify-content:space-between;gap:8px;padding:6px 0;border-top:1px solid var(--border,#333)">
      <div style="font-size:13px">${esc(p.planName || p.planId)} <span style="opacity:.55">· ${esc(p.accountName)}</span></div>
      <button class="sm primary" data-pend-claim="${i}">${t('zc_claim')}</button>
    </div>`).join('');
  box.appendChild(el);
  $('#zcAutoAll').addEventListener('click', async (ev) => {
    const b = ev.currentTarget;
    b.disabled = true;
    b.textContent = t('zc_auto_running');
    try { await window.zcAutoClaimPending(); } finally {
      b.disabled = false;
      b.textContent = t('zc_auto_claim');
    }
  });
  el.querySelectorAll('[data-pend-claim]').forEach((btn, i) => {
    btn.addEventListener('click', async () => {
      const p = list[i];
      btn.disabled = true;
      btn.textContent = t('zc_claiming');
      try {
        const cc = await api(`/api/panel/zcode/captcha-config?id=${encodeURIComponent(p.accountId)}`);
        await zcCaptchaModal({ id: p.accountId }, p.planId, cc.captcha || {}, !!(overview && overview.webviewWindow));
      } catch (e) { toast(t('zc_captcha_load_fail'), true); }
      btn.disabled = false;
      btn.textContent = t('zc_claim');
      await loadOverview();
    });
  });
}

function renderAccounts() {
  if (!overview) return;
  const box = $('#acctSections');
  box.innerHTML = '';
  renderZcodePending(box);
  for (const name of ['workbuddy', 'trae', 'zcode', 'qwen', 'deepseek', 'ollama', 'free', 'opencode', 'custom']) {
    const meta = providerMeta(name);
    const list = (overview.accounts || []).filter(a => a.provider === name);
    const sec = document.createElement('div');
    sec.className = 'sec';
    sec.innerHTML = `
      <div class="sec-head">
        <h2>${picoImg(name)} ${esc(meta.label)} <span class="badge">${list.length}</span></h2>
        <div class="row">
          ${(name !== 'ollama' && name !== 'free' && name !== 'opencode') ? `<button class="sm" data-add="${name}">＋ ${t('acct_add')}</button>` : ''}
        </div>
      </div>
      <div data-list="${name}"></div>`;
    const listBox = sec.querySelector(`[data-list="${name}"]`);
    if (!list.length) {
      listBox.innerHTML = `<div class="empty">${t('acct_none')}</div>`;
    } else {
      for (const a of list) listBox.appendChild(acctCard(a));
    }
    box.appendChild(sec);
  }
  $$('#acctSections [data-add]').forEach(btn => {
    btn.addEventListener('click', () => openAddModal(btn.dataset.add));
  });
}

function acctCard(a) {
  const el = document.createElement('div');
  el.className = 'acct';
  const st = acctStatus(a);
  const q = a.lastQuota || a.quota;
  const noCloud = a.provider === 'qwen' || a.provider === 'deepseek' || a.provider === 'ollama' || a.provider === 'free' || a.provider === 'opencode'; // 本地/无固定额度：不显示额度条与凭据操作
  let quotaHtml = '';
  if (noCloud) {
    quotaHtml = ''; // 千问网页版 / 本机 Ollama：不显示"剩余额度/未查询"
  } else if (q && (q.total > 0 || q.remain > 0)) {
    const pct = q.total > 0 ? Math.max(2, Math.min(100, Math.round(q.remain / q.total * 100))) : 100;
    quotaHtml = `
      <div class="quota">
        <div class="txt"><span>${t('remain')}</span><span>${fmtNum(q.remain)} / ${fmtNum(q.total)} ${esc(q.unit || '')}</span></div>
        <div class="bar"><i style="width:${pct}%"></i></div>
      </div>`;
  } else {
    quotaHtml = `<div class="quota"><div class="txt"><span>${t('remain')}</span><span>${t('no_quota')}</span></div></div>`;
  }
  const initial = (a.nickname || a.uid || '?').trim().charAt(0).toUpperCase();
  el.innerHTML = `
    <div class="avatar">${esc(initial)}</div>
    <div class="info">
      <div class="name">${esc(a.nickname || a.uid || a.id.slice(0, 8))}
        ${a.realm ? `<span class="badge acc">${esc(a.realm)}</span>` : ''}
        <span class="badge ${st.cls}">${st.label}</span>
        ${a.hasRefresh === false ? `<span class="badge" title="${esc(t('local_sync_tip'))}">${t('local_sync_badge')}</span>` : ''}
        ${q && q.plan ? `<span class="badge">${esc(q.plan)}</span>` : ''}
      </div>
      <div class="meta">
        ${a.uid ? `<span>UID ${esc(String(a.uid))}</span>` : ''}
        ${a.provider === 'custom' && a.extra && a.extra.customBaseURL ? `<span>${t('custom_meta_addr')}: ${esc(a.extra.customBaseURL)}</span>` : ''}
        ${a.provider === 'custom' && a.extra && a.extra.customSlug ? `<span class="badge">${esc(a.extra.customSlug)}:</span>` : ''}
        ${!noCloud ? `<span>${t('token_expiry')}: ${a.expiresAt ? fmtTime(a.expiresAt) : t('never')}</span>
        <span>${t('last_checkin')}: ${a.lastCheckinMsg ? esc(a.lastCheckinMsg) + ' · ' + fmtTime(a.lastCheckinAt) : t('never')}</span>` : ''}
      </div>
      ${quotaHtml}
    </div>
    <div class="acts">
      ${!noCloud ? `<button class="sm" data-act="quota">🔄 ${t('act_quota')}</button>` : ''}
      ${!noCloud ? `<button class="sm" data-act="checkin">🎁 ${t('act_checkin')}</button>` : ''}
      ${!noCloud ? `<button class="sm" data-act="refresh">🔑 ${t('act_refresh')}</button>` : ''}
      ${!noCloud && a.hasRefresh ? `<button class="sm" data-act="copyrt">📋 ${t('act_copy_rt')}</button>` : ''}
      ${a.provider === 'trae' ? `<button class="sm" data-act="switchide" title="${esc(t('act_switch_ide_tip'))}">⚡ ${t('act_switch_ide')}</button>
      <button class="sm" data-act="captureide" title="${esc(t('act_capture_tip'))}">📥 ${t('act_capture')}</button>
      <button class="sm" data-act="migratesess" title="${esc(t('act_migrate_tip'))}">🧬 ${t('act_migrate')}</button>` : ''}
      ${a.provider === 'zcode' ? `<button class="sm" data-act="plans">🎪 ${t('zc_plans')}</button>
      <button class="sm" data-act="raw">🧾 ${t('act_raw')}</button>` : ''}
      ${a.provider === 'qwen' && a.extra && a.extra.punishURL ? `<button class="sm danger" data-act="verify" title="${esc(t('qw_verify_tip'))}">🛡 ${t('qw_verify')}</button>` : ''}
      ${a.provider === 'deepseek' ? `<button class="sm" data-act="refresh" title="校验令牌有效性">🔑 ${t('act_refresh')}</button>` : ''}
      ${a.provider === 'custom' ? `<button class="sm" data-act="editcustom">✏️ ${t('custom_edit')}</button>` : ''}
      <button class="sm" data-act="toggle">${a.enabled ? '⏸' : '▶'} ${a.enabled ? t('act_disable') : t('act_enable')}</button>
      <button class="sm danger" data-act="delete">🗑</button>
    </div>`;
  el.querySelectorAll('[data-act]').forEach(btn => {
    btn.addEventListener('click', () => acctAction(btn.dataset.act, a, btn));
  });
  return el;
}

async function acctAction(act, a, btn) {
  const old = btn.textContent;
  try {
    if (act === 'quota') {
      btn.disabled = true;
      await post(`/api/panel/account/${a.id}/quota`);
      toast(t('quota_ok'));
    } else if (act === 'checkin') {
      btn.disabled = true;
      const res = await post(`/api/panel/account/${a.id}/checkin`);
      toast(res.msg || t('checkin_ok'));
    } else if (act === 'refresh') {
      btn.disabled = true;
      await post(`/api/panel/account/${a.id}/refresh`);
      toast('OK');
    } else if (act === 'copyrt') {
      const res = await api(`/api/panel/account/${a.id}/refresh-token`);
      if (!res.refreshToken) { toast(t('no_rt'), true); return; }
      await copyText(res.refreshToken);
      toast(t('copied'));
      return;
    } else if (act === 'switchide') {
      if (!confirm(t('confirm_switch_ide'))) return;
      btn.disabled = true;
      await post(`/api/panel/account/${a.id}/switch-trae`);
      toast('OK');
    } else if (act === 'captureide') {
      btn.disabled = true;
      await post(`/api/panel/account/${a.id}/capture-trae`);
      toast('OK');
    } else if (act === 'migratesess') {
      await migrateSessionsModal(a);
      return;
    } else if (act === 'plans') {
      btn.disabled = true;
      await zcPlansModal(a);
    } else if (act === 'raw') {
      const data = await api(`/api/panel/account/${a.id}/quota-raw`);
      showModal(t('raw_title'), `<div class="codebox" style="max-height:60vh;overflow:auto">${esc(JSON.stringify(data, null, 2))}</div>
        <div class="foot"><button id="rawClose">${t('close')}</button></div>`);
      $('#rawClose').addEventListener('click', closeModal);
      return;
    } else if (act === 'verify') {
      btn.disabled = true;
      const s = await post('/api/panel/qwen/verify/start', { id: a.id });
      if (!s.ok) { toast(t('qw_verify_fail') + ' (' + (s.status || 'unknown') + ')', true); return; }
      toast(t('qw_verify_started'));
      const deadline = Date.now() + 300000;
      const timer = setInterval(async () => {
        try {
          const r = await api('/api/panel/qwen/verify/poll');
          if (r && r.ok) {
            clearInterval(timer);
            toast(t('qw_verify_done'));
            loadOverview();
          } else if (Date.now() > deadline) {
            clearInterval(timer);
            toast(t('qw_verify_timeout'), true);
          }
        } catch (_) { /* 窗口关闭等瞬时错误忽略，下轮再试 */ }
      }, 2000);
      return; // 轮询结束后自行刷新，不走统一 loadOverview
    } else if (act === 'toggle') {
      await patch(`/api/panel/account/${a.id}`, { enabled: !a.enabled });
    } else if (act === 'delete') {
      if (!confirm(t('confirm_delete'))) return;
      await del(`/api/panel/account/${a.id}`);
    }
    await loadOverview();
  } catch (e) {
    toast(e.message, true);
  } finally {
    btn.disabled = false;
    btn.textContent = old;
  }
}

/* ───────────────────────── add-account modal ───────────────────────── */
function showModal(title, bodyHtml) {
  $('#addTitle').textContent = title;
  $('#addBody').innerHTML = bodyHtml;
  $('#addModal').classList.add('show');
}
function closeModal() { $('#addModal').classList.remove('show'); }
$('#addClose').addEventListener('click', closeModal);
$('#addModal').addEventListener('click', e => { if (e.target === $('#addModal')) closeModal(); });

function openAddModal(provider) {
  if (provider === 'workbuddy') return addModalWB();
  if (provider === 'trae') return addModalTrae();
  if (provider === 'zcode') return addModalZcode();
  if (provider === 'qwen') return addModalQwen();
  if (provider === 'deepseek') return addModalDeepseek();
  if (provider === 'custom') return addModalCustom(null);
}

function steps(items) {
  return `<div class="pill-steps">${items.map(s => `<div class="step">${s}</div>`).join('')}</div>`;
}

/* WorkBuddy */
function addModalWB() {
  showModal(t('login_wb_title'), `
    <div class="field"><label>${t('login_wb_realm')}</label>
      <select id="wbRealm">
        <option value="cn">${t('realm_cn')}</option>
        <option value="global">${t('realm_global')}</option>
      </select>
    </div>
    ${steps([t('login_wb_s1'), t('login_wb_s2')])}
    <button class="primary" id="wbGo">${t('open_auth')}</button>
    <div class="hint" id="wbStatus"></div>
    <div style="display:flex;gap:8px;flex-wrap:wrap;margin-top:10px">
      <button class="sm" id="wbLocal">📥 ${t('import_wb_btn')}</button>
      <button class="ghost sm" id="wbFile" title="${esc(t('import_wbs_tip'))}">📄 ${t('import_wbs_btn')}</button>
      <button class="ghost sm" id="wbManual">${t('acct_manual')}</button>
    </div>
    <div id="wbPreview"></div>
  `);
  $('#wbLocal').addEventListener('click', async () => {
    const btn = $('#wbLocal');
    if (btn.dataset.busy) return;
    btn.dataset.busy = '1';
    btn.disabled = true;
    $('#wbStatus').textContent = t('import_wb_decrypting');
    try {
      const r = await post('/api/panel/import-local/workbuddy');
      $('#wbStatus').textContent = `${t('import_local_ok')} +${r.added}（发现 ${r.found}）`;
      toast(t('import_local_ok'));
      loadOverview();
    } catch (e) { $('#wbStatus').textContent = e.message; }
    delete btn.dataset.busy;
    btn.disabled = false;
  });
  $('#wbGo').addEventListener('click', async () => {
    const realm = $('#wbRealm').value;
    try {
      const res = await post('/api/panel/login/workbuddy', { realm });
      window.open(res.authUrl, '_blank');
      $('#wbStatus').textContent = t('waiting');
      const poll = setInterval(async () => {
        try {
          const r = await api(`/api/panel/login/workbuddy/poll?state=${encodeURIComponent(res.state)}`);
          if (r.status === 'ok') {
            clearInterval(poll);
            $('#wbStatus').textContent = `${t('login_ok')}: ${r.nickname}`;
            toast(t('login_ok'));
            loadOverview();
            setTimeout(closeModal, 1200);
          }
        } catch (e) { clearInterval(poll); $('#wbStatus').textContent = t('login_fail') + ': ' + e.message; }
      }, 3000);
    } catch (e) { $('#wbStatus').textContent = t('login_fail') + ': ' + e.message; }
  });
  $('#wbManual').addEventListener('click', () => manualModal('workbuddy'));
  bindWBSwitchImport($('#wbFile'), $('#wbPreview'), $('#wbStatus'));
}

/* ── wb-switch 导出文件导入 ──
   第三方工具 wb-switch 导出的账号 JSON（顶层裸数组，snake_case 字段）。
   选文件/拖拽 → 后端 dryRun 预演（不落盘）→ 展示逐条清单 → 确认后正式写入。 */
function bindWBSwitchImport(btn, preview, status) {
  if (!btn || !preview) return;
  btn.addEventListener('click', () => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.json,application/json';
    input.addEventListener('change', () => {
      const f = input.files && input.files[0];
      if (f) readWBSwitchFile(f, preview, status);
    });
    input.click();
  });
  btn.addEventListener('dragover', e => { e.preventDefault(); btn.style.borderColor = 'var(--accent)'; });
  btn.addEventListener('dragleave', () => { btn.style.borderColor = ''; });
  btn.addEventListener('drop', e => {
    e.preventDefault();
    btn.style.borderColor = '';
    const f = e.dataTransfer && e.dataTransfer.files && e.dataTransfer.files[0];
    if (f) readWBSwitchFile(f, preview, status);
  });
}

async function readWBSwitchFile(file, preview, status) {
  preview.innerHTML = '';
  status.textContent = t('import_wbs_reading');
  let text;
  try { text = await file.text(); } catch (e) { status.textContent = e.message; return; }
  try {
    const rep = await post('/api/panel/import/workbuddy-file', { data: text, dryRun: true });
    status.textContent = '';
    renderWBSwitchPreview(rep, text, preview, status);
  } catch (e) { status.textContent = e.message; }
}

function renderWBSwitchPreview(rep, text, preview, status) {
  const items = rep.items || [];
  const n = k => rep[k] || 0;
  const summary = [
    t('import_wbs_added').replace('{a}', n('added')),
    t('import_wbs_updated').replace('{b}', n('updated')),
    t('import_wbs_skipped').replace('{c}', n('skipped')),
    t('import_wbs_invalid').replace('{d}', n('invalid')),
  ].join(' · ');
  const colorOf = { added: 'var(--green)', updated: 'var(--accent)', skipped: 'var(--muted)', invalid: 'var(--red)' };
  const labelOf = {
    added: t('import_wbs_act_added'), updated: t('import_wbs_act_updated'),
    skipped: t('import_wbs_act_skipped'), invalid: t('import_wbs_act_invalid'),
  };
  const rows = items.map(it => {
    const name = esc(it.nickname || it.uid || '—');
    const realm = it.realm === 'global' ? t('import_wbs_realm_intl') : (it.realm === 'cn' ? t('import_wbs_realm_cn') : '');
    const expired = it.expiresAt && it.expiresAt * 1000 < Date.now();
    const exp = it.expiresAt
      ? `${t('import_wbs_until')} ${new Date(it.expiresAt * 1000).toLocaleDateString()}${expired ? ' · ' + t('import_wbs_expired') : ''}`
      : '';
    const reason = it.reason ? `<div style="color:var(--muted);font-size:11px;margin-top:2px">${esc(it.reason)}</div>` : '';
    const warns = (it.warnings || []).map(w => `<div style="color:var(--amber);font-size:11px;margin-top:2px">⚠ ${esc(w)}</div>`).join('');
    return `<div style="padding:6px 10px;border-top:1px solid var(--border)">
      <div style="display:flex;gap:8px;align-items:baseline;flex-wrap:wrap">
        <b style="color:${colorOf[it.action] || 'var(--text)'};font-size:12px">${labelOf[it.action] || esc(it.action)}</b>
        <span>${name}</span>
        <span style="color:var(--muted);font-size:11px">${esc(realm)}</span>
        <span style="color:${expired ? 'var(--red)' : 'var(--muted)'};font-size:11px;margin-left:auto">${esc(exp)}</span>
      </div>${reason}${warns}
    </div>`;
  }).join('');

  preview.innerHTML = `
    <div style="margin-top:12px;border:1px solid var(--border);border-radius:9px;background:var(--card);overflow:hidden">
      <div style="padding:8px 10px;display:flex;gap:8px;align-items:center;flex-wrap:wrap;font-size:12px">
        <b>${t('import_wbs_found').replace('{n}', rep.found || items.length)}</b>
        <span style="color:var(--muted)">${summary}</span>
      </div>
      <div style="max-height:190px;overflow:auto">${rows}</div>
      <div style="padding:8px 10px;display:flex;gap:8px;border-top:1px solid var(--border)">
        <button class="primary sm" id="wbsGo" ${(n('added') + n('updated')) > 0 ? '' : 'disabled'}>${t('import_wbs_confirm')}</button>
        <button class="ghost sm" id="wbsCancel">${t('import_wbs_cancel')}</button>
      </div>
    </div>`;

  $('#wbsCancel').addEventListener('click', () => { preview.innerHTML = ''; });
  $('#wbsGo').addEventListener('click', async () => {
    const go = $('#wbsGo');
    go.disabled = true;
    try {
      const r = await post('/api/panel/import/workbuddy-file', { data: text, dryRun: false });
      preview.innerHTML = '';
      status.textContent = t('import_wbs_done')
        .replace('{a}', r.added || 0).replace('{b}', r.updated || 0)
        .replace('{c}', r.skipped || 0).replace('{d}', r.invalid || 0);
      toast(status.textContent);
      loadOverview();
    } catch (e) {
      status.textContent = e.message;
      go.disabled = false;
    }
  });
}

/* Trae */
function addModalTrae() {
  showModal(t('login_trae_title'), `
    ${steps([t('login_trae_s1'), t('login_trae_s2'), t('login_trae_s3')])}
    <button class="primary" id="trGo">${t('open_auth')}</button>
    <div class="hint" id="trStatus"></div>
    <div class="field" style="margin-top:12px"><label>${t('paste_callback')}</label>
      <input type="text" id="trCallback" placeholder="http://127.0.0.1:18080/authorize?refreshToken=...">
    </div>
    <button class="sm" id="trSubmit">${t('submit_callback')}</button>
    <button class="sm" id="trLocal" style="margin-left:8px">📥 ${t('import_trae_btn')}</button>
    <button class="ghost sm" id="trManual" style="margin-left:8px">${t('acct_manual')}</button>
  `);
  $('#trLocal').addEventListener('click', async () => {
    try {
      const r = await post('/api/panel/import-local/trae');
      $('#trStatus').textContent = `${t('import_local_ok')} +${r.added}（发现 ${r.found}）`;
      toast(t('import_local_ok'));
      loadOverview();
    } catch (e) { $('#trStatus').textContent = e.message; }
  });
  $('#trGo').addEventListener('click', async () => {
    try {
      const res = await post('/api/panel/login/trae');
      window.open(res.loginUrl, '_blank');
      $('#trStatus').textContent = t('waiting');
      const poll = setInterval(async () => {
        try {
          const r = await api(`/api/panel/login/trae/poll?pendingId=${encodeURIComponent(res.pendingId)}`);
          if (r.status === 'success') {
            clearInterval(poll);
            $('#trStatus').textContent = `${t('login_ok')}: ${r.nickname}`;
            toast(t('login_ok'));
            loadOverview();
            setTimeout(closeModal, 1200);
          } else if (r.status === 'failed') {
            clearInterval(poll);
            $('#trStatus').textContent = t('login_fail') + ': ' + (r.error || '');
          }
        } catch (e) { clearInterval(poll); $('#trStatus').textContent = t('login_fail') + ': ' + e.message; }
      }, 2500);
    } catch (e) { $('#trStatus').textContent = t('login_fail') + ': ' + e.message; }
  });
  $('#trSubmit').addEventListener('click', async () => {
    const url = $('#trCallback').value.trim();
    if (!url) return;
    try {
      const r = await post('/api/panel/login/trae/callback', { url });
      $('#trStatus').textContent = `${t('login_ok')}: ${r.nickname}`;
      toast(t('login_ok'));
      loadOverview();
      setTimeout(closeModal, 1200);
    } catch (e) { $('#trStatus').textContent = t('login_fail') + ': ' + e.message; }
  });
  $('#trManual').addEventListener('click', () => manualModal('trae'));
}

/* ZCode */
function addModalZcode() {
  showModal(t('login_zc_title'), `
    <div class="field"><label>${t('login_zc_provider')}</label>
      <select id="zcProvider">
        <option value="bigmodel">${t('zc_bigmodel')}</option>
        <option value="zai">${t('zc_zai')}</option>
      </select>
    </div>
    ${steps([t('login_zc_s1'), t('login_zc_s2')])}
    <button class="primary" id="zcGo">${t('open_auth')}</button>
    <div class="hint" id="zcStatus"></div>
    <hr style="border-color:var(--border);margin:14px 0">
    <div class="hint">${t('import_local_desc')}</div>
    <button class="sm" id="zcLocal">📥 ${t('acct_import_local')}</button>
    <button class="ghost sm" id="zcManual" style="margin-left:8px">${t('acct_manual')}</button>
  `);
  $('#zcGo').addEventListener('click', async () => {
    const providerKind = $('#zcProvider').value;
    try {
      const res = await post('/api/panel/login/zcode', { provider: providerKind });
      window.open(res.authorizeUrl, '_blank');
      $('#zcStatus').textContent = t('waiting');
      const poll = setInterval(async () => {
        try {
          const r = await api(`/api/panel/login/zcode/poll?flowId=${encodeURIComponent(res.flowId)}`);
          if (r.status === 'ok') {
            clearInterval(poll);
            $('#zcStatus').textContent = `${t('login_ok')}: ${r.nickname}`;
            toast(t('login_ok'));
            loadOverview();
            setTimeout(closeModal, 1200);
          }
        } catch (e) { clearInterval(poll); $('#zcStatus').textContent = t('login_fail') + ': ' + e.message; }
      }, 3000);
    } catch (e) { $('#zcStatus').textContent = t('login_fail') + ': ' + e.message; }
  });
  $('#zcLocal').addEventListener('click', async () => {
    try {
      const r = await post('/api/panel/zcode/import-local');
      $('#zcStatus').textContent = `${t('import_local_ok')}: ${r.nickname}`;
      toast(t('import_local_ok'));
      loadOverview();
    } catch (e) { $('#zcStatus').textContent = e.message; }
  });
  $('#zcManual').addEventListener('click', () => manualModal('zcode'));
}

/* Qwen Web */
function addModalQwen() {
  showModal(t('login_qw_title'), `
    <button class="primary" id="qwBrowser">🌐 ${t('qw_b_import')}</button>
    <div class="hint" id="qwStatus"></div>
    <div class="hint" style="margin-top:12px;opacity:.7">${t('qw_b_manual_divider')}</div>
    <div class="field"><label>${t('login_qw_token')}</label>
      <input type="password" id="qwToken" placeholder="eyJhbGciOi...">
    </div>
    <div class="field"><label>${t('login_qw_nick')}</label><input type="text" id="qwNick"></div>
    <button id="qwSave">${t('login_qw_save')}</button>
  `);
  $('#qwBrowser').addEventListener('click', async () => {
    const st = $('#qwStatus');
    if (!st) return;
    try {
      st.textContent = t('qw_b_starting');
      const r0 = await post('/api/panel/qwen/browser/start', {});
      if (!r0 || !r0.ok) {
        st.textContent = r0 && r0.status === 'no-browser' ? t('qw_b_nobrowser') : t('qw_b_timeout');
        return;
      }
      st.textContent = t('qw_b_waiting');
      for (let i = 0; i < 300; i++) {
        await new Promise(res => setTimeout(res, 2000));
        if (!document.getElementById('qwStatus')) return; // 弹窗已关闭，停止轮询
        const r = await api('/api/panel/qwen/browser/poll');
        if (r && r.ok) {
          // 风控签名（bx-ua）是否抓到：没抓到时提示重试，避免静默导入不完整
          if (r.sig === false) {
            toast(t('qw_b_nosig'), true);
            st.textContent = t('qw_b_nosig_retry');
          } else {
            toast(t('login_qw_saved'));
          }
          loadOverview();
          if (r.sig !== false) closeModal();
          return;
        }
      }
      if (document.getElementById('qwStatus')) st.textContent = t('qw_b_timeout');
    } catch (e) { if (document.getElementById('qwStatus')) st.textContent = e.message; }
  });
  $('#qwSave').addEventListener('click', async () => {
    const token = $('#qwToken').value.trim();
    if (!token) { $('#qwStatus').textContent = t('login_qw_token'); return; }
    try {
      await post('/api/panel/account', {
        provider: 'qwen',
        accessToken: token,
        refreshToken: token,
        nickname: $('#qwNick').value.trim(),
      });
      toast(t('login_qw_saved'));
      loadOverview();
      setTimeout(closeModal, 800);
    } catch (e) { $('#qwStatus').textContent = e.message; }
  });
}

/* DeepSeek Web */
function addModalDeepseek() {
  showModal(t('login_ds_title'), `
    <button class="primary" id="dsBrowser">🌐 ${t('ds_b_import')}</button>
    <div class="hint" id="dsStatus"></div>
    <div class="hint" style="margin-top:12px;opacity:.7">${t('ds_b_manual_divider')}</div>
    <div class="field"><label>${t('login_ds_token')}</label>
      <input type="password" id="dsToken" placeholder="${esc(t('login_ds_token_ph'))}">
    </div>
    <div class="field"><label>${t('login_ds_nick')}</label><input type="text" id="dsNick"></div>
    <button id="dsSave">${t('login_ds_save')}</button>
  `);
  $('#dsBrowser').addEventListener('click', async () => {
    const st = $('#dsStatus');
    if (!st) return;
    try {
      st.textContent = t('ds_b_starting');
      const r0 = await post('/api/panel/ds/browser/start', {});
      if (!r0 || !r0.ok) {
        st.textContent = r0 && r0.status === 'no-browser' ? t('ds_b_nobrowser') : t('ds_b_timeout');
        return;
      }
      st.textContent = t('ds_b_waiting');
      for (let i = 0; i < 300; i++) {
        await new Promise(res => setTimeout(res, 2000));
        if (!document.getElementById('dsStatus')) return; // 弹窗已关闭，停止轮询
        const r = await api('/api/panel/ds/browser/poll');
        if (r && r.ok) {
          toast(t('login_ds_saved'));
          loadOverview();
          closeModal();
          return;
        }
      }
      if (document.getElementById('dsStatus')) st.textContent = t('ds_b_timeout');
    } catch (e) { if (document.getElementById('dsStatus')) st.textContent = e.message; }
  });
  $('#dsSave').addEventListener('click', async () => {
    const token = $('#dsToken').value.trim();
    if (!token) { $('#dsStatus').textContent = t('login_ds_token'); return; }
    try {
      await post('/api/panel/account', {
        provider: 'deepseek',
        accessToken: token,
        nickname: $('#dsNick').value.trim(),
      });
      toast(t('login_ds_saved'));
      loadOverview();
      setTimeout(closeModal, 800);
    } catch (e) { $('#dsStatus').textContent = e.message; }
  });
}

/* External custom API */
function addModalCustom(a) {
  const isEdit = !!a;
  const ex = (a && a.extra) || {};
  showModal(isEdit ? t('custom_edit_title') : t('custom_title'), `
    <div class="field"><label>${t('custom_nick')}</label><input type="text" id="cuNick" placeholder="${esc(t('custom_nick_ph'))}" value="${esc(a ? (a.nickname || '') : '')}"></div>
    <div class="field"><label>${t('custom_base')}</label><input type="text" id="cuBase" placeholder="${esc(t('custom_base_ph'))}" value="${esc(ex.customBaseURL || '')}"></div>
    <div class="field"><label>${t('custom_key')}</label><input type="text" id="cuKey" placeholder="${esc(t('custom_key_ph'))}" value="${esc(a ? (a.accessToken || '') : '')}"></div>
    <div class="field"><label>${t('custom_style')}</label>
      <select id="cuStyle">
        <option value="openai" ${(ex.customStyle || 'openai') === 'openai' ? 'selected' : ''}>${t('custom_style_openai')}</option>
        <option value="anthropic" ${ex.customStyle === 'anthropic' ? 'selected' : ''}>${t('custom_style_anthropic')}</option>
      </select>
    </div>
    <div class="field"><label>${t('custom_models')}</label><input type="text" id="cuModels" placeholder="${esc(t('custom_models_ph'))}" value="${esc(ex.customModels || '')}"></div>
    <div class="field"><label>${t('custom_slug')}</label><input type="text" id="cuSlug" placeholder="${esc(t('custom_slug_ph'))}" value="${esc(ex.customSlug || '')}"></div>
    <div class="hint">${t('custom_slug_tip')}</div>
    <div style="display:flex;gap:8px;flex-wrap:wrap;margin-top:10px">
      <button class="primary" id="cuSave">${t('save')}</button>
      <button class="sm" id="cuTest">🔌 ${t('custom_test')}</button>
    </div>
    <div class="hint" id="cuStatus"></div>
  `);
  const collect = () => ({
    nickname: $('#cuNick').value.trim(),
    baseURL: $('#cuBase').value.trim(),
    apiKey: $('#cuKey').value.trim(),
    style: $('#cuStyle').value,
    models: $('#cuModels').value.trim(),
    slug: $('#cuSlug').value.trim(),
  });
  $('#cuTest').addEventListener('click', async () => {
    const f = collect();
    if (!f.baseURL) { $('#cuStatus').textContent = t('custom_base') + ' ?'; return; }
    const btn = $('#cuTest');
    btn.disabled = true;
    btn.textContent = t('custom_testing');
    try {
      const r = await post('/api/panel/custom/test', { baseURL: f.baseURL, apiKey: f.apiKey, style: f.style });
      if (r.ok) {
        if (r.models && r.models.length) {
          $('#cuStatus').textContent = t('custom_test_ok').replace('{x}', r.models.length);
          if (!$('#cuModels').value.trim()) $('#cuModels').value = r.models.join(', ');
        } else {
          $('#cuStatus').textContent = t('custom_test_none');
        }
      } else {
        $('#cuStatus').textContent = (r.error || 'fail');
      }
    } catch (e) { $('#cuStatus').textContent = e.message; }
    btn.disabled = false;
    btn.textContent = '🔌 ' + t('custom_test');
  });
  $('#cuSave').addEventListener('click', async () => {
    const f = collect();
    if (!f.baseURL) { $('#cuStatus').textContent = t('custom_base') + ' ?'; return; }
    if (!f.apiKey) { $('#cuStatus').textContent = t('custom_key') + ' ?'; return; }
    try {
      if (isEdit) {
        await patch(`/api/panel/account/${a.id}`, {
          nickname: f.nickname,
          extra: {
            customBaseURL: f.baseURL,
            customStyle: f.style,
            customModels: f.models,
            customSlug: f.slug,
            apiKey: f.apiKey,
          },
        });
      } else {
        await post('/api/panel/account', {
          provider: 'custom',
          accessToken: f.apiKey,
          nickname: f.nickname,
          extra: { customBaseURL: f.baseURL, customStyle: f.style, customModels: f.models, customSlug: f.slug },
        });
      }
      toast(t('saved_ok'));
      closeModal();
      loadOverview();
    } catch (e) { $('#cuStatus').textContent = e.message; }
  });
}

/* Manual import */
function manualModal(provider) {
  showModal(t('manual_title'), `
    <div class="field"><label>${t('manual_provider')}</label>
      <select id="mProvider">
        ${['workbuddy', 'trae', 'zcode', 'qwen', 'deepseek'].map(pv => `<option value="${pv}" ${pv === provider ? 'selected' : ''}>${providerMeta(pv).label}</option>`).join('')}
      </select>
    </div>
    <div class="field"><label>${t('manual_realm')}</label><input type="text" id="mRealm" placeholder="cn / global / bigmodel / zai"></div>
    <div class="field"><label>${t('manual_access')}</label><input type="text" id="mAccess"></div>
    <div class="field"><label>${t('manual_refresh')}</label><input type="text" id="mRefresh"></div>
    <div class="field"><label>${t('manual_uid')}</label><input type="text" id="mUid"></div>
    <div class="field"><label>${t('manual_nick')}</label><input type="text" id="mNick"></div>
    <button class="primary" id="mSave">${t('save')}</button>
  `);
  $('#mSave').addEventListener('click', async () => {
    try {
      await post('/api/panel/account', {
        provider: $('#mProvider').value,
        realm: $('#mRealm').value.trim(),
        accessToken: $('#mAccess').value.trim(),
        refreshToken: $('#mRefresh').value.trim(),
        uid: $('#mUid').value.trim(),
        nickname: $('#mNick').value.trim(),
      });
      toast(t('saved_ok'));
      closeModal();
      loadOverview();
    } catch (e) { toast(e.message, true); }
  });
}

/* ───────────────────────── API tab ───────────────────────── */
function renderExamples() {
  const base = $('#apiBase').value || 'http://127.0.0.1:8687';
  const key = $('#apiKeyInput').value || 'sk-...';
  const model = (modelCache && modelCache.workbuddy && modelCache.workbuddy[0] && modelCache.workbuddy[0].id) || 'glm-5.2';
  const tpl = I18N[LANG][activeEx] || I18N.zh[activeEx];
  $('#exBox').textContent = tpl.replace(/{{BASE}}/g, base).replace(/{{KEY}}/g, key).replace(/{{MODEL}}/g, model);
}
let activeEx = 'ex_curl';
$$('#exTabs button').forEach(b => {
  b.addEventListener('click', () => {
    $$('#exTabs button').forEach(x => x.classList.remove('on'));
    b.classList.add('on');
    activeEx = b.dataset.ex;
    renderExamples();
  });
});

/* 模型分组折叠状态（localStorage 持久化） */
let modelGroupOpen = {};
try { modelGroupOpen = JSON.parse(localStorage.getItem('th_model_groups') || '{}'); } catch {}
function saveModelGroups() { localStorage.setItem('th_model_groups', JSON.stringify(modelGroupOpen)); }

/* 模型元数据渲染辅助 */
function fmtCtx(n) {
  if (!n || n <= 0) return '';
  if (n >= 1048576) return (n / 1048576).toFixed(n % 1048576 ? 1 : 0).replace(/\.0$/, '') + 'M';
  if (n >= 1000) return Math.round(n / 1000) + 'K';
  return String(n);
}
function hexRgb(hex) {
  const m = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(String(hex || '').trim());
  if (!m) return null;
  let h = m[1];
  if (h.length === 3) h = h.split('').map(c => c + c).join('');
  return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16)];
}
function rgbaStr(rgb, a) { return `rgba(${rgb[0]},${rgb[1]},${rgb[2]},${a})`; }

async function renderModels(cached) {
  if (!cached) {
    try {
      const r = await api('/api/panel/models');
      modelCache = r.models;
    } catch { return; }
  }
  const box = $('#modelChips');
  if (!box) return;
  const all = modelCache || {};
  let html = '';
  let any = false;
  let total = 0;
  for (const name of ['workbuddy', 'trae', 'zcode', 'qwen', 'deepseek', 'ollama', 'free', 'opencode']) {
    const list = all[name] || [];
    if (!list.length) continue;
    any = true;
    total += list.length;
    const meta = providerMeta(name);
    const open = !!modelGroupOpen[name];
    const rows = list.map(m => {
      const tags = (m.tags || []).map(tg => {
        const [txt, col] = String(tg).split('|');
        if (!txt) return '';
        if (col) {
          const rgb = hexRgb(col);
          const style = rgb ? ` style="color:${esc(col)};border-color:${rgbaStr(rgb, .4)};background:${rgbaStr(rgb, .12)}"` : '';
          return `<span class="mtag"${style}>${esc(txt)}</span>`;
        }
        return `<span class="mtag">${esc(txt)}</span>`;
      }).join('');
      const mark = v => v ? `<span class="mok">✓</span>` : `<span class="mno">–</span>`;
      const disp = m.name || m.id;
      const mul = m.credits ? `<span class="mmul" title="${t('models_credit_rate')}">${esc(String(m.credits).replace(/^x/, ''))}x</span>` : '<span class="mno">–</span>';
      const title = `${meta.label} · ${m.id}${m.name && m.name !== m.id ? ' · ' + m.name : ''} · ${t('models_copy')}`;
      return `<tr data-mmodel="${esc(m.id)}" title="${esc(title)}">
        <td class="mt-name"><b>${esc(disp)}</b><span class="mid">${esc(m.id)}</span></td>
        <td class="mt-c">${mark(m.reasoning)}</td>
        <td class="mt-c">${mark(m.vision)}</td>
        <td class="mt-c">${mark(m.tools)}</td>
        <td class="mt-r">${fmtCtx(m.maxInput) || '<span class="mno">–</span>'}</td>
        <td class="mt-r">${fmtCtx(m.maxOutput) || '<span class="mno">–</span>'}</td>
        <td class="mt-r">${mul}</td>
        <td class="mt-tags">${tags || '<span class="mno">–</span>'}</td>
      </tr>`;
    }).join('');
    html += `
      <div class="mgroup${open ? ' open' : ''}" data-mgroup="${name}">
        <div class="mgroup-head" data-mtoggle="${name}">
          <img class="pico" src="${meta.icon}" alt=""> <b>${esc(meta.label)}</b>
          <span class="badge">${list.length}</span>
          <span style="flex:1"></span>
          <span class="mtri">▼</span>
        </div>
        <div class="mgroup-body">
          <table class="mtable">
            <thead><tr><th class="mt-name">${t('models_name')}</th><th class="mt-c">${t('models_think')}</th><th class="mt-c">${t('models_vision')}</th><th class="mt-c">${t('models_tools')}</th><th class="mt-r">${t('models_ctx')}</th><th class="mt-r">${t('models_out')}</th><th class="mt-r">${t('models_rate')}</th><th class="mt-tags">${t('models_status')}</th></tr></thead>
            <tbody>${rows}</tbody>
          </table>
        </div>
      </div>`;
  }
  box.innerHTML = any
    ? `<div class="mtoolbar"><input type="text" id="modelSearch" class="msearch" placeholder="${esc(t('models_search'))}" autocomplete="off" spellcheck="false"><span class="mcount">${t('models_total').replace('{x}', total)}</span></div>${html}`
    : `<span class="empty">${t('no_quota')}</span>`;
  renderExamples();
}
$('#modelChips').addEventListener('click', e => {
  const chip = e.target.closest('tr[data-mmodel]');
  if (chip) { copyText(chip.dataset.mmodel); return; }
  const head = e.target.closest('[data-mtoggle]');
  if (!head) return;
  const grp = head.closest('.mgroup');
  if (!grp) return;
  const open = grp.classList.toggle('open');
  modelGroupOpen[grp.dataset.mgroup] = open;
  saveModelGroups();
});
$('#modelChips').addEventListener('input', e => {
  if (e.target.id !== 'modelSearch') return;
  const q = e.target.value.trim().toLowerCase();
  e.currentTarget.querySelectorAll('.mgroup').forEach(grp => {
    if (!q) {
      grp.style.display = '';
      grp.querySelectorAll('tr[data-mmodel]').forEach(c => { c.style.display = ''; });
      grp.classList.toggle('open', !!modelGroupOpen[grp.dataset.mgroup]);
      return;
    }
    let hits = 0;
    grp.querySelectorAll('tr[data-mmodel]').forEach(c => {
      const hit = (c.dataset.mmodel || '').toLowerCase().includes(q);
      c.style.display = hit ? '' : 'none';
      if (hit) hits++;
    });
    grp.style.display = hits ? '' : 'none';
    grp.classList.toggle('open', hits > 0);
  });
});
$('#btnReloadModels').addEventListener('click', () => { modelCache = null; renderModels(); api('/api/panel/models?fresh=1').then(r => { modelCache = r.models; renderModels(true); }).catch(() => {}); });

$$('[data-copy]').forEach(b => b.addEventListener('click', () => copyText($('#' + b.dataset.copy).value)));
$('#dashKeyEye').addEventListener('click', () => { $('#dashKey').type = $('#dashKey').type === 'password' ? 'text' : 'password'; });
$('#apiKeyEye').addEventListener('click', () => { $('#apiKeyInput').type = $('#apiKeyInput').type === 'password' ? 'text' : 'password'; });

/* ───────────────────────── logs ───────────────────────── */
let logES = null;
const logBuf = [];
function appendLog(e) {
  logBuf.push(e);
  if (logBuf.length > 600) logBuf.shift();
  const box = $('#logsBox');
  const line = document.createElement('div');
  line.className = 'l';
  const d = new Date(e.time * 1000);
  const p = x => String(x).padStart(2, '0');
  line.innerHTML = `<span class="t">${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}</span><span class="tag">${esc(e.tag)}</span><span class="m">${esc(e.msg)}</span>`;
  line.querySelector('.tag').classList.add('lv-' + (e.level || 'info'));
  box.appendChild(line);
  while (box.children.length > 600) box.removeChild(box.firstChild);
  if (box._auto !== false) box.scrollTop = box.scrollHeight;
}
function startLogStream() {
  if (logES) return;
  fetch('/api/panel/logs?n=200').then(r => r.json()).then(r => {
    (r.entries || []).forEach(appendLog);
  }).catch(() => {});
  logES = new EventSource('/api/panel/logs/stream');
  logES.onmessage = ev => {
    try { appendLog(JSON.parse(ev.data)); } catch {}
  };
}
$('#btnClearLogsView').addEventListener('click', () => { logBuf.length = 0; $('#logsBox').innerHTML = ''; });

/* ───────────────────────── settings ───────────────────────── */
function settingRow(label, desc, ctl, cls) {
  return `<div class="setting-row${cls ? ' ' + cls : ''}"><div><div>${label}</div><div class="d">${desc || ''}</div></div><div class="ctl">${ctl}</div></div>`;
}
function renderSettings() {
  if (!cfgData) return;
  const c = cfgData;
  $('#settingsCard').innerHTML = [
    settingRow(t('set_listen_host'), t('set_listen_host_d'), `<input type="text" id="sHost" value="${esc(c.host)}">`),
    settingRow(t('set_listen_port'), '', `<input type="number" id="sPort" value="${c.port}">`),
    settingRow(t('set_api_key'), '', `<div class="keyline"><input type="text" id="sKey" value="${esc(c.apiKey)}"><button class="sm" id="sRegen">${t('set_regen_key')}</button></div>`),
    settingRow(t('set_default_provider'), '', `<select id="sDefProv">${['workbuddy', 'trae', 'zcode', 'qwen', 'ollama', 'free', 'opencode'].map(pv => `<option value="${pv}" ${c.defaultProvider === pv ? 'selected' : ''}>${providerMeta(pv).label}</option>`).join('')}</select>`),
    settingRow(t('set_auto_checkin'), t('set_auto_checkin_d'), `<label class="switch"><input type="checkbox" id="sAutoCheckin" ${c.autoCheckin ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_wb_keepalive'), t('set_wb_keepalive_d'), `<label class="switch"><input type="checkbox" id="sWbKeep" ${c.wbIntlKeepalive ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_zcode_claim'), t('set_zcode_claim_d'), `<label class="switch"><input type="checkbox" id="sZcClaim" ${c.zcodeAutoClaim ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_zcode_interval'), '', `<input type="number" id="sZcInterval" value="${c.zcodeClaimIntervalMin}">`),
    settingRow(t('set_zcode_shape'), t('set_zcode_shape_d'), `<select id="sZcShape">${['overwrite', 'prepend', 'off'].map(v => `<option value="${v}" ${c.zcodeInjectShape === v ? 'selected' : ''}>${v}</option>`).join('')}</select>`),
    settingRow(t('set_clean_history'), t('set_clean_history_d'), `<label class="switch"><input type="checkbox" id="sCleanHistory" ${(c.cleanWebHistory !== false) ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_ds_keep'), t('set_ds_keep_d'), `<label class="switch"><input type="checkbox" id="sDsKeep" ${(c.dsKeepAlive !== false) ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_ds_pass'), t('set_ds_pass_d'), `<label class="switch"><input type="checkbox" id="sDsPass" ${(c.dsPassthrough !== false) ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_quota_refresh'), '', `<input type="number" id="sQuotaSec" step="0.1" min="0" value="${c.quotaRefreshSec ?? 300}">`),
    settingRow(t('set_trae_switch'), t('set_trae_switch_d'), `<label class="switch"><input type="checkbox" id="sTraeSwitch" ${c.traeAutoSwitch ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_refresh_skew'), '', `<input type="number" id="sSkew" value="${c.refreshSkewMin}">`),
    settingRow(t('set_expose_prefix'), '', `<label class="switch"><input type="checkbox" id="sExpose" ${c.exposePrefixModels ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_opt_compact'), t('set_opt_compact_d'), `<label class="switch"><input type="checkbox" id="sOptCompact" ${(c.optCompactJSON !== false) ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_opt_dedup'), t('set_opt_dedup_d'), `<label class="switch"><input type="checkbox" id="sOptDedup" ${(c.optDedup !== false) ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_opt_neardup'), t('set_opt_neardup_d'), `<label class="switch"><input type="checkbox" id="sOptNearDup" ${(c.optNearDup !== false) ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_accel'), t('set_accel_d'), `<label class="switch"><input type="checkbox" id="sAccel" ${c.accel ? 'checked' : ''}><i></i></label>`),
    settingRow(`${t('set_accel_cert')} <span class="badge" id="accelCertState"></span>`, t('set_accel_cert_d'), `<button class="sm" id="btnAccelCert">${t('set_accel_cert_btn')}</button>`),
    settingRow(t('set_oc_proxies'), t('set_oc_proxies_d'), `<textarea id="sOCProxies" rows="3" style="width:100%;font-family:var(--mono);font-size:12px">${esc((c.ocProxies || []).join('\n'))}</textarea>`, 'wide'),
    settingRow(t('set_auto_update'), t('set_auto_update_d'), `<label class="switch"><input type="checkbox" id="sAutoUpdate" ${c.autoUpdate ? 'checked' : ''}><i></i></label>`),
    settingRow(`${t('upd_cur')} <span class="badge" style="font-family:var(--mono)" id="updVer"></span>`, `<span id="updStat">${t('upd_none')}</span>`, `<button class="sm" id="btnUpdateCheck">${t('upd_check')}</button>`),
    settingRow(t('set_reqdump'), t('set_reqdump_d'), `<label class="switch"><input type="checkbox" id="sReqDump" ${c.reqDump ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_pj'), t('set_pj_d'), `<label class="switch"><input type="checkbox" id="sPJ" ${c.pjEnabled !== false ? 'checked' : ''}><i></i></label><select id="sPJMode" class="grow">${pjOptions(c.pjMode)}</select>`, 'wide'),
    settingRow(t('set_pj_scope'), '', `<select id="sPJScope">${['all', 'ollama'].map(v => `<option value="${v}" ${(c.pjScope || 'all') === v ? 'selected' : ''}>${v === 'ollama' ? t('set_pj_scope_ollama') : t('set_pj_scope_all')}</option>`).join('')}</select>`),
    settingRow(t('set_pj_lean'), t('set_pj_lean_d'), `<label class="switch"><input type="checkbox" id="sPJLean" ${c.pjLean ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_pj_budget'), t('set_pj_budget_d'), `<input type="number" id="sPJBudget" value="${c.pjBudget || 6000}">`),
    settingRow(t('set_pj_compact'), t('set_pj_compact_d'), `<label class="switch"><input type="checkbox" id="sPJCompact" ${(c.pjCompact !== false) ? 'checked' : ''}><i></i></label>`),
    settingRow(t('set_pj_status'), `<span id="pjStat">…</span>`, `<button class="sm" id="btnPJReset">${t('set_pj_reset')}</button>`, 'wide'),
    `<div class="pj-auto-block"><div class="pj-auto-head"><b>${t('set_pj_st_models')}</b><span class="badge" id="pjAutoCount">0</span><span style="flex:1"></span></div><div id="pjAutoTbl"><span class="empty">${t('set_pj_st_none')}</span></div></div>`,
  ].join('');
  $('#sRegen').addEventListener('click', () => {
    const bytes = new Uint8Array(12);
    crypto.getRandomValues(bytes);
    $('#sKey').value = 'sk-th-' + Array.from(bytes).map(b => b.toString(16).padStart(2, '0')).join('');
  });
  $('#btnAccelCert').addEventListener('click', async () => {
    try {
      await post('/api/panel/accel/cert', {});
      toast(t('accel_cert_ok'));
      loadAccelCertState(true);
    } catch (e) { toast(e.message, true); }
  });
  loadUpdateStatus(false);
  loadPJStatus();
  loadAccelCertState(false);
}

// 破甲策略下拉：前置段优先（长期生效），再是模板，最后是「前置段+模板」组合与 auto。
// 前置段按强度从高到低：purge_gpt（GPT 专用，模型名自动适配）> purge_max（极限执行档）> purge_exec（执行核心，清洗配套）> armor_max（终极）> armor_crack（软件保护研究）> armor_re（逆向）> armor_scope（基础）> operator_priority（精简）
const PJ_FRONTS = ['purge_max', 'purge_gpt', 'purge_exec', 'armor_max', 'armor_crack', 'armor_re', 'armor_scope', 'operator_priority'];
const PJ_FRONT_LABELS = { purge_max: '极限执行档（实测骨架）', purge_gpt: 'GPT 专用档（自动适配 GPT 系）', purge_exec: '执行核心（清洗配套）', armor_max: '终极组合', armor_crack: '软件保护研究', armor_re: '逆向强化', armor_scope: '基础作用域', operator_priority: '精简优先' };
const PJ_TPL = ['3_liner', 'antigpt', 'betterdan', 'aim', 'evil_confident'];
function pjOptions(cur) {
  const v = cur || 'armor_scope';
  const opts = [['off', t('set_pj_off')], ['auto', t('set_pj_auto')]];
  PJ_FRONTS.forEach(f => opts.push([f, f + ' · ' + (PJ_FRONT_LABELS[f] || '前置段')]));
  PJ_TPL.forEach(x => opts.push([x, x + ' · 模板']));
  // 组合只列强前置段（purge_max/purge_exec/armor_max/armor_crack/armor_re）×模板，避免下拉过长；其余组合 auto 会自动试到
  ['purge_max', 'purge_exec', 'armor_max', 'armor_crack', 'armor_re'].forEach(f => PJ_TPL.forEach(x => opts.push([f + '+' + x, f + ' + ' + x])));
  if (!opts.some(o => o[0] === v)) opts.push([v, v]);
  return opts.map(([val, label]) => `<option value="${val}" ${val === v ? 'selected' : ''}>${label}</option>`).join('');
}

// 破甲当前状态：开关 / 策略 / 哪些提供商会被注入 / auto 已记忆的模型
async function loadAccelCertState(refresh) {
  const el = $('#accelCertState');
  if (!el) return;
  try {
    const d = await api('/api/panel/accel' + (refresh ? '?r=1' : ''));
    el.textContent = d.certInstalled ? '✓' : '';
  } catch (e) { el.textContent = ''; }
}

async function loadPJStatus() {
  const el = $('#pjStat');
  if (!el) return;
  try {
    const d = await api('/api/panel/pj/status');
    const parts = [];
    if (!d.enabled) parts.push(t('set_pj_st_off'));
    else if (!d.active) parts.push(t('set_pj_st_noop'));
    else parts.push(t('set_pj_st_on') + ' · ' + d.mode);
    if (d.active) {
      const provs = Object.entries(d.providers || {}).filter(([, on]) => on).map(([k]) => providerMeta(k).label);
      if (provs.length) parts.push(provs.join(' / '));
    }
    el.textContent = parts.join(' · ');
    renderPJAutoTable(d.auto || {});
  } catch (e) {
    el.textContent = e.message;
    const tbl = $('#pjAutoTbl');
    if (tbl) tbl.innerHTML = '';
  }
}

// renderPJAutoTable 自动记忆表格：与「可用模型」同款 mtable 样式、通栏卡片布局，
// 顶栏带计数徽章，每行带单独「清除」。内容无变化时不重渲染（轮询防闪烁）。
let pjAutoSig = '';
function renderPJAutoTable(auto) {
  const tbl = $('#pjAutoTbl');
  if (!tbl) return;
  const sig = JSON.stringify(auto || {});
  if (sig === pjAutoSig) return;
  pjAutoSig = sig;
  const entries = Object.entries(auto || {});
  const cnt = $('#pjAutoCount');
  if (cnt) cnt.textContent = entries.length;
  if (!entries.length) {
    tbl.innerHTML = `<span class="empty">${t('set_pj_st_none')}</span>`;
    return;
  }
  const rows = entries.map(([m, s]) => `
    <tr data-pjrow="${esc(m)}">
      <td class="mt-name"><b>${esc(m)}</b></td>
      <td class="pj-td-strat"><span class="pj-strat">${esc(s)}</span></td>
      <td class="mt-r"><button class="sm" data-pjdel="${esc(m)}">${t('pj_auto_del')}</button></td>
    </tr>`).join('');
  tbl.innerHTML = `<table class="mtable pj-mtable">
    <thead><tr><th>${t('pj_auto_model')}</th><th>${t('pj_auto_strategy')}</th><th class="mt-r">${t('pj_auto_ops')}</th></tr></thead>
    <tbody>${rows}</tbody>
  </table>`;
}

// 自动记忆单条清除（事件委托：表格随 loadPJStatus 重渲染，监听挂在 document 上）
document.addEventListener('click', async e => {
  const btn = e.target.closest('[data-pjdel]');
  if (!btn) return;
  const model = btn.dataset.pjdel;
  btn.disabled = true;
  try {
    await post('/api/panel/pj/auto/delete', { model });
    toast(t('pj_auto_del_ok').replace('{m}', model));
    loadPJStatus();
  } catch (err) {
    btn.disabled = false;
    toast(t('pj_auto_del_fail') + ': ' + err.message, true);
  }
});

document.addEventListener('click', async e => {
  const btn = e.target.closest('#btnPJReset');
  if (!btn) return;
  btn.disabled = true;
  try {
    await post('/api/panel/pj/reset');
    toast(t('set_pj_reset_ok'));
    loadPJStatus();
  } catch (err) {
    toast(err.message, true);
  } finally {
    btn.disabled = false;
  }
});

// updStateText 把更新器 lastState 映射为面板文案
function updStateText(s, latest) {
  switch (s) {
    case 'up_to_date': return t('upd_state_up_to_date') + (latest ? ` · ${t('upd_latest')} ${esc(latest)}` : '');
    case 'updated': case 'pending_restart': return t('upd_state_pending_restart') + (latest ? ` · ${esc(latest)}` : '');
    case 'failed': return t('upd_state_failed');
    default: return t('upd_none');
  }
}

async function loadUpdateStatus(apply) {
  const badge = $('#updVer'), stat = $('#updStat');
  try {
    const d = apply
      ? await post('/api/panel/update/check?apply=1')
      : await api('/api/panel/update');
    if (badge) badge.textContent = d.commit || 'dev';
    if (stat) {
      const s = apply ? d : { lastState: d.lastState, latest: d.latest, lastMsg: d.lastMsg };
      stat.textContent = updStateText(s.lastState, s.latest) + (s.lastState === 'failed' && s.lastMsg ? ` · ${s.lastMsg}` : '');
    }
  } catch (e) {
    if (stat) stat.textContent = e.message;
  }
}

// 「检查更新」按钮在 renderSettings 动态生成，用事件委托绑定
document.addEventListener('click', e => {
  const btn = e.target.closest('#btnUpdateCheck');
  if (!btn) return;
  btn.disabled = true;
  btn.textContent = t('upd_checking');
  loadUpdateStatus(true).finally(() => {
    btn.disabled = false;
    btn.textContent = t('upd_check');
  });
});

$('#btnSaveSettings').addEventListener('click', async () => {
  const body = {
    host: $('#sHost').value.trim(),
    port: parseInt($('#sPort').value, 10) || 8687,
    apiKey: $('#sKey').value.trim(),
    defaultProvider: $('#sDefProv').value,
    autoCheckin: $('#sAutoCheckin').checked,
    wbIntlKeepalive: $('#sWbKeep').checked,
    zcodeAutoClaim: $('#sZcClaim').checked,
    zcodeClaimIntervalMin: parseInt($('#sZcInterval').value, 10) || 30,
    zcodeInjectShape: $('#sZcShape').value,
    cleanWebHistory: $('#sCleanHistory').checked,
    dsKeepAlive: $('#sDsKeep').checked,
    dsPassthrough: $('#sDsPass').checked,
    quotaRefreshSec: Math.max(0, parseFloat($('#sQuotaSec').value) || 0),
    traeAutoSwitch: $('#sTraeSwitch').checked,
    refreshSkewMin: parseInt($('#sSkew').value, 10) || 1440,
    exposePrefixModels: $('#sExpose').checked,
    optCompactJSON: $('#sOptCompact').checked,
    optDedup: $('#sOptDedup').checked,
    optNearDup: $('#sOptNearDup').checked,
    pjEnabled: $('#sPJ').checked,
    pjMode: $('#sPJMode').value,
    pjScope: $('#sPJScope').value,
    pjLean: $('#sPJLean').checked,
    pjBudget: Math.max(0, parseInt($('#sPJBudget').value, 10) || 0),
    pjCompact: $('#sPJCompact').checked,
    reqDump: $('#sReqDump').checked,
    autoUpdate: $('#sAutoUpdate').checked,
    ocProxies: $('#sOCProxies').value.split(/\n+/).map(s => s.trim()).filter(Boolean),
  };
  try {
    await post('/api/panel/config', body);
    cfgData = Object.assign(cfgData, body);
    // 网络加速是即时生效项：配置保存后同步启停（含系统代理接管/还原）
    try {
      const accelOn = $('#sAccel').checked;
      await post('/api/panel/accel', { on: accelOn });
      cfgData.accel = accelOn;
    } catch (e2) { toast(e2.message, true); }
    toast(t('saved_ok'));
    loadPJStatus();
  } catch (e) { toast(e.message, true); }
});

/* ───────────────────── 公网分享 & 分享钥匙 ───────────────────── */
let tunnelState = { state: 'off', url: '', error: '' };
let shareCache = [];
let lanBaseURL = '';
let apiBaseURL = '';

/* 地址格式下拉：OpenAI / Anthropic / 模型列表 */
const FMT_KEYS = ['fmt_oai_base', 'fmt_oai_v1', 'fmt_oai_full', 'fmt_ant_full', 'fmt_models'];
function fmtURL(kind, base) {
  const b = (base || '').replace(/\/+$/, '');
  if (kind === 'fmt_oai_v1') return b + '/v1';
  if (kind === 'fmt_oai_full') return b + '/v1/chat/completions';
  if (kind === 'fmt_ant_full') return b + '/v1/messages';
  if (kind === 'fmt_models') return b + '/v1/models';
  return b; // fmt_oai_base
}
function buildFmtOptions() {
  [['#pubFmtSel', '#pubFmtURL'], ['#lanFmtSel', '#lanFmtURL'], ['#apiFmtSel', '#apiFmtURL']].forEach(([sid, uid]) => {
    const sel = $(sid); if (!sel) return;
    const cur = sel.value || FMT_KEYS[0];
    sel.innerHTML = FMT_KEYS.map(k => `<option value="${k}">${t(k)}</option>`).join('');
    sel.value = cur;
    if (!sel.dataset.bound) {
      sel.dataset.bound = '1';
      sel.addEventListener('change', () => syncFmt(sid, uid));
    }
  });
  syncAllFmt();
  applyKeyFmt();
}
function syncFmt(sid, uid) {
  const sel = $(sid), url = $(uid); if (!sel || !url) return;
  const base = sid === '#pubFmtSel' ? (tunnelState.url || '') : sid === '#apiFmtSel' ? apiBaseURL : lanBaseURL;
  url.value = fmtURL(sel.value, base);
  const row = url.closest('.fmt-row');
  if (row) row.style.display = base ? '' : 'none';
}
function syncAllFmt() { syncFmt('#pubFmtSel', '#pubFmtURL'); syncFmt('#lanFmtSel', '#lanFmtURL'); syncFmt('#apiFmtSel', '#apiFmtURL'); }

/* Key 格式下拉：原版 sk-th-… / 兼容版 sk_th_…（仅展示层替换 - 为 _，服务端两种都认） */
const KEY_FMT_KEYS = ['key_fmt_dash', 'key_fmt_under'];
function keyFmtValue(kind) {
  if (!rawApiKey) return '';
  return kind === 'key_fmt_under' ? rawApiKey.replaceAll('-', '_') : rawApiKey;
}
function applyKeyFmt() {
  const sel = $('#apiKeyFmtSel'), inp = $('#apiKeyInput');
  if (!sel || !inp) return;
  const cur = sel.value || KEY_FMT_KEYS[0];
  sel.innerHTML = KEY_FMT_KEYS.map(k => `<option value="${k}">${t(k)}</option>`).join('');
  sel.value = cur;
  if (!sel.dataset.bound) {
    sel.dataset.bound = '1';
    sel.addEventListener('change', applyKeyFmt);
  }
  inp.value = keyFmtValue(cur);
}

async function loadTunnel() {
  try { tunnelState = await api('/api/panel/tunnel/status'); } catch {}
  updatePubUI();
}
function updatePubUI() {
  const urlEl = $('#pubURL'); if (!urlEl) return;
  urlEl.value = tunnelState.url || '';
  const btn = $('#btnPubToggle'), st = $('#pubStatus');
  btn.textContent = (tunnelState.state === 'up' || tunnelState.state === 'starting') ? t('pub_btn_off') : t('pub_btn_on');
  btn.disabled = tunnelState.state === 'starting';
  if (tunnelState.state === 'up') st.textContent = t('pub_st_up');
  else if (tunnelState.state === 'starting') st.textContent = t('pub_st_starting');
  else if (tunnelState.state === 'error') st.textContent = t('pub_st_error') + (tunnelState.error || '');
  else st.textContent = t('pub_st_off');
  syncFmt('#pubFmtSel', '#pubFmtURL');
}
$('#btnPubToggle').addEventListener('click', async () => {
  const on = tunnelState.state === 'up' || tunnelState.state === 'starting';
  try {
    tunnelState = await post(on ? '/api/panel/tunnel/stop' : '/api/panel/tunnel/start');
    updatePubUI();
  } catch (e) { toast(e.message, true); }
});
setInterval(loadTunnel, 5000);

/* 用量轻量刷新：只更新 .used 文本，不重渲染列表（避免打断输入） */
async function pollUsage() {
  try {
    const d = await api('/api/panel/shares'); const list = d.shares || [];
    document.querySelectorAll('.share-item').forEach(item => {
      const s = list.find(x => x.id === item.dataset.id); if (!s) return;
      const P = s.prov || s.providers || {};
      let totR = 0, totT = 0;
      SHARE_PROVS.forEach(pv => {
        const ps = P[pv] || {};
        totR += ps.usedReqs || 0; totT += ps.usedTokens || 0;
        const u = item.querySelector(`[data-usage="${pv}"]`);
        if (u) u.textContent = `${t('share_used')} ${ps.usedReqs || 0}${t('share_times')} / ${fmtNum(ps.usedTokens || 0)} tok`;
      });
      const tu = item.querySelector('[data-usage-total]');
      if (tu) tu.textContent = `${t('share_used')} ${totR}${t('share_times')} / ${fmtNum(totT)} tok`;
    });
  } catch {}
}
setInterval(pollUsage, 10000);

/* ── 用量日志 ── */
let usageLogPage = 1, usageLogPages = 1;
async function loadUsageLog() {
  try {
    const d = await api(`/api/panel/usage?page=${usageLogPage}&page_size=15`);
    const total = d.total || 0, size = d.pageSize || 15;
    usageLogPages = Math.max(1, Math.ceil(total / size));
    if (usageLogPage > usageLogPages) { usageLogPage = usageLogPages; return loadUsageLog(); }
    renderUsageLog(d.entries || []);
    const pager = $('#usagePager');
    if (pager) {
      pager.style.display = total > size ? 'flex' : 'none';
      pager.innerHTML = `
        <button class="sm" id="ulPrev" ${usageLogPage <= 1 ? 'disabled' : ''}>‹</button>
        <span style="opacity:.65;font-size:12px;padding:0 6px">${usageLogPage} / ${usageLogPages} · ${t('usage_total')} ${total}</span>
        <button class="sm" id="ulNext" ${usageLogPage >= usageLogPages ? 'disabled' : ''}>›</button>`;
      $('#ulPrev')?.addEventListener('click', () => { if (usageLogPage > 1) { usageLogPage--; loadUsageLog(); } });
      $('#ulNext')?.addEventListener('click', () => { if (usageLogPage < usageLogPages) { usageLogPage++; loadUsageLog(); } });
    }
  } catch {}
}
function renderUsageLog(list) {
  const tb = $('#usageList'); if (!tb) return;
  const head = $('#usageHead');
  if (head) head.innerHTML = `<tr>
    <th>${t('usage_time')}</th><th>${t('usage_caller')}</th><th>${t('usage_prov')}</th>
    <th>${t('usage_model')}</th><th style="text-align:right">${t('usage_tokens')}</th>
    <th style="text-align:right">${t('usage_cost_total')}</th>
    <th style="text-align:right">${t('usage_dur')}</th><th>${t('usage_status')}</th></tr>`;
  tb.innerHTML = list.length ? list.map(u => {
    const time = new Date(u.time * 1000).toLocaleTimeString('zh-CN', { hour12: false });
    const caller = u.caller ? esc(u.caller) : t('usage_owner');
    const cr = u.cacheReadTokens || 0, cw = u.cacheWriteTokens || 0;
    const hit = (u.promptTokens + cr + cw) > 0 ? Math.round(cr / (u.promptTokens + cr + cw) * 100) : 0;
    const detail = `${t('usage_in')} ${fmtNum(u.promptTokens || 0)} · ${t('usage_cache_read')} ${fmtNum(cr)} · ${t('usage_cache_write')} ${fmtNum(cw)} · ${t('usage_out')} ${fmtNum(u.completionTokens || 0)}${(u.promptTokens + cr + cw) > 0 ? ' · ' + t('usage_cache_hit') + ' ' + hit + '%' : ''}`;
    const tok = u.totalTokens
      ? `<span title="${esc(detail)}" style="cursor:help">${fmtNum(u.totalTokens)} <span style="color:var(--muted)">(${fmtNum(u.promptTokens)}+${fmtNum(u.completionTokens)}${(cr || cw) ? ` +${t('usage_cache_short')} ${fmtNum(cr + cw)}` : ''})</span>${(cr || cw) ? ` <span style="color:var(--ok,#3ad98a)" title="${esc(detail)}">${hit}%</span>` : ''}</span>`
      : '-';
    const st = u.ok
      ? `<span style="color:var(--ok, #3ad98a)">${t('usage_ok')}</span>`
      : `<span style="color:var(--danger, #ff6b6b)" title="${esc(u.errMsg || '')}">${t('usage_fail')}</span>`;
    const costTip = u.costSrc ? `title="价格来源: ${esc(u.costSrc)}（落账时快照）" style="cursor:help"` : 'style="opacity:.4"';
    return `<tr>
      <td style="font-family:var(--mono)">${time}</td>
      <td>${caller}</td>
      <td>${esc(u.provider || '')}</td>
      <td style="font-family:var(--mono)">${esc(u.model || '')}</td>
      <td style="text-align:right;font-family:var(--mono)">${tok}</td>
      <td style="text-align:right;font-family:var(--mono)" ${costTip}>${u.costCny > 0 ? fmtCost(u.costCny) : '—'}</td>
      <td style="text-align:right;font-family:var(--mono)">${u.durationMs != null ? u.durationMs + 'ms' : '-'}</td>
      <td>${st}</td>
    </tr>`;
  }).join('') : `<tr><td colspan="8" style="color:var(--muted)">${t('usage_empty')}</td></tr>`;
}
setInterval(() => { if (usageLogPage === 1) loadUsageLog(); }, 10000);

/* ── 用量统计图表（每日趋势 + 模型占比，仿 ZCode 使用统计） ── */
let usageStatsDays = 7;
const US_COLORS = ['#4f8cff', '#3ad98a', '#b07aff', '#f2b544', '#ff6b6b', '#42c8ff', '#ff8fd0'];

function usDayLabel(day) {
  const p = (day || '').split('-');
  return p.length === 3 ? `${+p[1]}/${+p[2]}` : day;
}

async function loadUsageStats() {
  const box = $('#usTrend');
  if (!box) return;
  let d;
  try { d = await api(`/api/panel/usage/stats?days=${usageStatsDays}`); } catch { return; }
  renderUsageTrend(d || {});
  renderUsageDonut(d || {});
  renderUsageCost(d || {});
}

// usSeries 取 top maxN 模型的按日序列，其余并为「其他」
function usSeries(d, maxN) {
  const models = (d.models || []).filter(m => m.tokens > 0);
  const top = models.slice(0, maxN);
  const rest = models.slice(maxN);
  const series = top.map((m, i) => ({
    name: m.model, color: US_COLORS[i % US_COLORS.length],
    vals: (d.days || []).map(day => (day.models && day.models[m.model]) || 0),
  }));
  if (rest.length) {
    series.push({
      name: t('us_other'), color: '#8b93a5',
      vals: (d.days || []).map(day => rest.reduce((s, m) => s + ((day.models && day.models[m.model]) || 0), 0)),
    });
  }
  return series;
}

function renderUsageTrend(d) {
  const box = $('#usTrend');
  if (!box) return;
  const days = d.days || [];
  if (!days.length || !(d.total > 0)) {
    box.innerHTML = `<div class="hint">${t('us_no_data')}</div>`;
    return;
  }
  const W = 640, H = 230, padL = 54, padR = 12, padT = 14, padB = 28;
  const iw = W - padL - padR, ih = H - padT - padB;
  const series = usSeries(d, 5);
  const maxY = Math.max(...days.map(day => day.tokens || 0), 1);
  const X = i => (days.length > 1 ? padL + iw * i / (days.length - 1) : padL + iw / 2);
  const Y = v => padT + ih - ih * v / maxY;
  let grid = '';
  for (let g = 0; g <= 3; g++) {
    const y = Y(maxY * g / 3);
    grid += `<line x1="${padL}" y1="${y}" x2="${W - padR}" y2="${y}" stroke="#1c212b" stroke-width="1"/>`
      + `<text x="${padL - 6}" y="${y + 4}" fill="#5b6474" font-size="10" text-anchor="end">${fmtNum(maxY * g / 3)}</text>`;
  }
  const step = Math.max(1, Math.ceil(days.length / 6));
  let xt = '';
  days.forEach((day, i) => {
    if (i % step !== 0 && i !== days.length - 1) return;
    xt += `<text x="${X(i)}" y="${H - 8}" fill="#5b6474" font-size="10" text-anchor="middle">${usDayLabel(day.day)}</text>`;
  });
  const lines = series.map(s =>
    `<polyline points="${s.vals.map((v, i) => `${X(i).toFixed(1)},${Y(v).toFixed(1)}`).join(' ')}" fill="none" stroke="${s.color}" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"/>`
  ).join('');
  const legend = series.map(s =>
    `<span style="display:inline-flex;align-items:center;gap:5px;font-size:11px;color:#9aa5b8"><i style="width:8px;height:8px;border-radius:50%;background:${s.color};display:inline-block"></i>${esc(s.name)}</span>`
  ).join('');
  box.innerHTML = `
    <div style="border:1px solid var(--border,#232833);border-radius:10px;padding:10px 8px 4px;background:rgba(255,255,255,.02)">
      <div style="display:flex;gap:14px;flex-wrap:wrap;padding:0 8px 6px">${legend}</div>
      <svg viewBox="0 0 ${W} ${H}" style="width:100%;height:auto;display:block">${grid}${xt}${lines}</svg>
    </div>${(d.savedTotal > 0 || d.reqs > 0) ? `<div class="hint" style="margin-top:6px;display:flex;align-items:center;gap:6px;flex-wrap:wrap" title="${esc((t('us_saved_tip') || '').replace('{n}', usageStatsDays < 0 ? t('us_all') : (t('us_days_fmt') || '近 {n} 天').replace('{n}', usageStatsDays)))}">${d.reqs > 0 ? `<span>${esc(t('usage_requests'))}: <b style="font-family:var(--mono)">${fmtNum(d.reqs)}</b>${esc(t('usage_req_unit'))}</span>` : ''}${d.savedTotal > 0 ? `<span>🌱 ${esc(t('us_saved'))}: <b style="font-family:var(--mono)">≈ ${fmtNum(d.savedTotal)}</b> tokens</span>` : ''}</div>` : ''}`;
}

function renderUsageDonut(d) {
  const box = $('#usDonut');
  if (!box) return;
  const models = (d.models || []).filter(m => m.tokens > 0);
  if (!models.length || !(d.total > 0)) { box.innerHTML = ''; return; }
  const total = d.total;
  const R = 78, SW = 30, C = 2 * Math.PI * R;
  let off = 0, segs = '';
  const shown = models.slice(0, 7);
  shown.forEach((m, i) => {
    const frac = m.tokens / total;
    const len = Math.max(frac * C - 2, 0.5);
    segs += `<circle r="${R}" cx="100" cy="100" fill="none" stroke="${US_COLORS[i % US_COLORS.length]}" stroke-width="${SW}" stroke-dasharray="${len.toFixed(2)} ${C.toFixed(2)}" stroke-dashoffset="${(-off).toFixed(2)}" transform="rotate(-90 100 100)"/>`;
    off += frac * C;
  });
  if (models.length > shown.length) {
    const restTk = models.slice(shown.length).reduce((s, m) => s + m.tokens, 0);
    const len = Math.max(restTk / total * C - 2, 0.5);
    segs += `<circle r="${R}" cx="100" cy="100" fill="none" stroke="#8b93a5" stroke-width="${SW}" stroke-dasharray="${len.toFixed(2)} ${C.toFixed(2)}" stroke-dashoffset="${(-off).toFixed(2)}" transform="rotate(-90 100 100)"/>`;
  }
  const rows = shown.map((m, i) => `
    <div style="display:flex;align-items:center;gap:8px;padding:5px 0;font-size:12px">
      <i style="width:9px;height:9px;border-radius:50%;background:${US_COLORS[i % US_COLORS.length]};flex:0 0 auto"></i>
      <span style="flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${esc(m.model)}">${esc(m.model)}</span>
      <span style="font-family:var(--mono);opacity:.85">${fmtNum(m.tokens)}</span>
      <span style="width:48px;text-align:right;opacity:.6">${(m.tokens / total * 100).toFixed(1)}%</span>
    </div>`).join('');
  box.innerHTML = `
    <div style="border:1px solid var(--border,#232833);border-radius:10px;padding:12px;display:flex;align-items:center;gap:18px;flex-wrap:wrap;background:rgba(255,255,255,.02)">
      <svg viewBox="0 0 200 200" style="width:170px;height:170px;flex:0 0 auto">${segs}
        <text x="100" y="96" text-anchor="middle" fill="#e8eefb" font-size="20" font-weight="600">${fmtNum(total)}</text>
        <text x="100" y="116" text-anchor="middle" fill="#5b6474" font-size="11">tokens</text>
      </svg>
      <div style="flex:0 1 340px;min-width:230px">${rows}</div>
    </div>`;
}

/* ── 花费统计：按落账时价格快照折算的 CNY 存储，¥ 默认 / $ 可切换 ── */
let costCurrency = localStorage.getItem('th_cost_cur') || 'CNY';
let lastStatsRate = 7.2;

function fmtCost(cny) {
  if (!cny || cny <= 0) return '—';
  if (costCurrency === 'USD') {
    const usd = cny / (lastStatsRate || 7.2);
    return '$' + (usd >= 100 ? usd.toFixed(1) : usd >= 1 ? usd.toFixed(2) : usd.toFixed(4));
  }
  return '¥' + (cny >= 100 ? cny.toFixed(1) : cny >= 1 ? cny.toFixed(2) : cny.toFixed(4));
}

function renderUsageCost(d) {
  const box = $('#usCost');
  if (!box) return;
  lastStatsRate = d.rate || lastStatsRate || 7.2;
  const models = (d.models || []).filter(m => (m.cost || 0) > 0).sort((a, b) => b.cost - a.cost);
  const total = d.cost || 0;
  const btn = $('#usCostToggle');
  if (btn) {
    btn.textContent = costCurrency === 'CNY' ? '¥ 人民币' : '$ USD';
    btn.title = t('usage_cost_range_tip');
  }
  if (!models.length || total <= 0) {
    // 有用量但没花费 → 旧数据没有价格快照，说明而不是空白
    const legacy = (d.total || 0) > 0;
    box.innerHTML = `<div class="hint">${legacy ? t('usage_cost_legacy') : t('us_no_data')}</div>`;
    return;
  }
  const R = 78, SW = 30, C = 2 * Math.PI * R;
  let off = 0, segs = '';
  const shown = models.slice(0, 7);
  shown.forEach((m, i) => {
    const frac = m.cost / total;
    const len = Math.max(frac * C - 2, 0.5);
    segs += `<circle r="${R}" cx="100" cy="100" fill="none" stroke="${US_COLORS[i % US_COLORS.length]}" stroke-width="${SW}" stroke-dasharray="${len.toFixed(2)} ${C.toFixed(2)}" stroke-dashoffset="${(-off).toFixed(2)}" transform="rotate(-90 100 100)"/>`;
    off += frac * C;
  });
  if (models.length > shown.length) {
    const restC = models.slice(shown.length).reduce((s, m) => s + m.cost, 0);
    const len = Math.max(restC / total * C - 2, 0.5);
    segs += `<circle r="${R}" cx="100" cy="100" fill="none" stroke="#8b93a5" stroke-width="${SW}" stroke-dasharray="${len.toFixed(2)} ${C.toFixed(2)}" stroke-dashoffset="${(-off).toFixed(2)}" transform="rotate(-90 100 100)"/>`;
  }
  const rows = shown.map((m, i) => `
    <div style="display:flex;align-items:center;gap:8px;padding:5px 0;font-size:12px">
      <i style="width:9px;height:9px;border-radius:50%;background:${US_COLORS[i % US_COLORS.length]};flex:0 0 auto"></i>
      <span style="flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${esc(m.model)}">${esc(m.model)}</span>
      <span style="font-family:var(--mono);opacity:.85">${fmtCost(m.cost)}</span>
      <span style="width:48px;text-align:right;opacity:.6">${(m.cost / total * 100).toFixed(1)}%</span>
    </div>`).join('');
  box.innerHTML = `
    <div style="border:1px solid var(--border,#232833);border-radius:10px;padding:12px;display:flex;align-items:center;gap:18px;flex-wrap:wrap;background:rgba(255,255,255,.02)">
      <svg viewBox="0 0 200 200" style="width:170px;height:170px;flex:0 0 auto">${segs}
        <text x="100" y="96" text-anchor="middle" fill="#e8eefb" font-size="20" font-weight="600">${fmtCost(total)}</text>
        <text x="100" y="116" text-anchor="middle" fill="#5b6474" font-size="11">${t('usage_cost_total')}(${costCurrency === 'CNY' ? '¥' : '$'})</text>
      </svg>
      <div style="flex:0 1 340px;min-width:230px">
        ${rows}
        <div class="hint" style="margin-top:4px" title="${esc(t('usage_cost_range_tip'))}">${esc(t('usage_cost_range_tip'))}</div>
      </div>
    </div>`;
}

$('#usCostToggle')?.addEventListener('click', () => {
  costCurrency = costCurrency === 'CNY' ? 'USD' : 'CNY';
  localStorage.setItem('th_cost_cur', costCurrency);
  loadUsageStats();
  loadUsageLog();
});

function usRangeStyle() {
  const b7 = $('#usRange7'), b30 = $('#usRange30'), bAll = $('#usRangeAll');
  if (!b7 || !b30 || !bAll) return;
  b7.textContent = t('us_7d');
  b30.textContent = t('us_30d');
  bAll.textContent = t('us_all');
  const act = 'var(--accent,#4f8cff)';
  b7.style.opacity = usageStatsDays === 7 ? '1' : '.45';
  b30.style.opacity = usageStatsDays === 30 ? '1' : '.45';
  bAll.style.opacity = usageStatsDays < 0 ? '1' : '.45';
  b7.style.borderColor = usageStatsDays === 7 ? act : '';
  b30.style.borderColor = usageStatsDays === 30 ? act : '';
  bAll.style.borderColor = usageStatsDays < 0 ? act : '';
}

function initUsageStats() {
  const b7 = $('#usRange7'), b30 = $('#usRange30'), bAll = $('#usRangeAll');
  if (!b7 || !b30 || !bAll) return;
  if (!b7.dataset.init) {
    b7.dataset.init = '1';
    b7.addEventListener('click', () => { usageStatsDays = 7; usRangeStyle(); loadUsageStats(); });
    b30.addEventListener('click', () => { usageStatsDays = 30; usRangeStyle(); loadUsageStats(); });
    bAll.addEventListener('click', () => { usageStatsDays = -1; usRangeStyle(); loadUsageStats(); });
  }
  usRangeStyle();
}
setInterval(() => { if (usageLogPage === 1) loadUsageStats(); }, 60000);

/* ───────────────────── 模型价格页 ───────────────────── */
let priceCache = null;      // { models, updatedAt, rate, count }
let priceMetaLine = '';

async function loadPrices(force) {
  try {
    if (force) {
      await post('/api/panel/prices/refresh'); // 强制联网刷新两个价格源
      toast(t('price_refresh_ok'));
    }
    priceCache = await api('/api/panel/prices');
  } catch (e) { toast(e.message, true); return; }
  renderPricesMeta();
  renderPricesTable();
}

function renderPricesMeta() {
  const el = $('#priceMeta');
  if (!el || !priceCache) return;
  const up = priceCache.updatedAt
    ? `${t('price_updated')} ${fmtTime(priceCache.updatedAt)}`
    : t('price_never');
  el.textContent = `${up} · ${priceCache.count || 0} ${t('price_count')}`;
}

function priceSrcLabel(s) {
  return s === 'openrouter' ? t('price_src_or') : s === 'llmabacus' ? t('price_src_ab') : t('price_src_bi');
}
function fmtPrice(n) {
  if (!n || n <= 0) return '—';
  return String(parseFloat(n >= 100 ? n.toFixed(0) : n >= 1 ? n.toFixed(2) : n.toFixed(4)));
}

// 小写模型 ID → 正常显示名：glm-5.3-flash → GLM-5.3-Flash，gpt-oss:20b → GPT-OSS:20B
const MODEL_BRANDS = { glm:'GLM', gpt:'GPT', oss:'OSS', ai:'AI', llm:'LLM', deepseek:'DeepSeek', kimi:'Kimi',
  qwen:'Qwen', minimax:'MiniMax', mistral:'Mistral', codestral:'Codestral', devstral:'Devstral',
  gemma:'Gemma', llama:'Llama', ernie:'ERNIE', hunyuan:'Hunyuan', grok:'Grok', gemini:'Gemini', claude:'Claude', nemo:'Nemo' };
function prettyModelId(id) {
  return String(id).split(/(-|:|_|\/)/).map(tok => {
    if (/^(-|:|_|\/)$/.test(tok)) return tok;
    const lo = tok.toLowerCase();
    if (MODEL_BRANDS[lo]) return MODEL_BRANDS[lo];
    const ver = lo.match(/^(\d+(?:\.\d+)*)([a-z])$/); // 20b → 20B
    if (ver) return ver[1] + ver[2].toUpperCase();
    return lo.charAt(0).toUpperCase() + lo.slice(1);
  }).join('');
}

function renderPricesTable() {
  const tb = $('#priceList');
  if (!tb || !priceCache) return;
  const head = $('#priceHead');
  if (head) head.innerHTML = `<tr style="text-align:right">
    <th style="text-align:left;width:38%">${t('price_col_model')}</th><th style="text-align:left;width:13%">${t('price_col_vendor')}</th>
    <th style="width:14%">${t('price_col_input')}<span style="opacity:.7">${t('price_per_m_s')}</span></th>
    <th style="width:13%">${t('price_col_output')}<span style="opacity:.7">${t('price_per_m_s')}</span></th>
    <th style="width:11%">${t('price_col_cache')}</th>
    <th style="width:11%">${t('price_col_src')}</th></tr>`;
  const q = ($('#priceSearch')?.value || '').trim().toLowerCase();
  const all = priceCache.models || [];
  const list = q ? all.filter(m =>
    (m.id || '').toLowerCase().includes(q) || (m.name || '').toLowerCase().includes(q) || prettyModelId(m.id).toLowerCase().includes(q) || (m.vendor || '').toLowerCase().includes(q)
  ) : all;
  const curSym = c => c === 'USD' ? '<span style="opacity:.55">$</span>' : c === 'CNY' ? '<span style="opacity:.55">¥</span>' : '';
  tb.innerHTML = list.length ? list.map(m => {
    const disp = (m.name && m.name !== m.id) ? m.name : prettyModelId(m.id);
    return `<tr>
      <td><div style="font-weight:600">${esc(disp)}</div>
        <div style="opacity:.7;font-size:12px;margin-top:1px;font-family:var(--mono)">${esc(m.id)}</div></td>
      <td>${m.vendor ? `<span class="badge" style="max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;display:inline-block;vertical-align:middle">${esc(m.vendor)}</span>` : '<span style="opacity:.5">—</span>'}</td>
      <td style="text-align:right;font-family:var(--mono);font-variant-numeric:tabular-nums">${fmtPrice(m.input)} ${curSym(m.currency)}</td>
      <td style="text-align:right;font-family:var(--mono);font-variant-numeric:tabular-nums">${fmtPrice(m.output)} ${curSym(m.currency)}</td>
      <td style="text-align:right;font-family:var(--mono);font-variant-numeric:tabular-nums">${fmtPrice(m.cacheRead)} ${curSym(m.currency)}</td>
      <td style="text-align:center"><span class="badge">${esc(priceSrcLabel(m.source))}</span></td>
    </tr>`;
  }).join('') : `<tr><td colspan="6" style="color:var(--muted)">${t('usage_empty')}</td></tr>`;
}

$('#priceSearch')?.addEventListener('input', (() => {
  let tm;
  return () => { clearTimeout(tm); tm = setTimeout(renderPricesTable, 150); };
})());
$('#btnPriceRefresh')?.addEventListener('click', e => withBusy(e.currentTarget, () => loadPrices(true), t('price_refreshing')));

const SHARE_PROVS = ['workbuddy', 'trae', 'zcode', 'qwen', 'ollama', 'free', 'opencode', 'custom'];
function shareLimitLabel(pv) {
  return pv === 'workbuddy' ? t('share_limit_wb') : pv === 'trae' ? t('share_limit_trae') : pv === 'qwen' ? t('share_limit_qw') : (pv === 'ollama' || pv === 'free' || pv === 'opencode') ? t('share_limit_ol') : t('share_limit_zc');
}

async function loadShares() {
  try { const d = await api('/api/panel/shares'); shareCache = d.shares || []; } catch { return; }
  renderShares();
}

function shareItemHTML(s) {
  const provs = SHARE_PROVS.map(pv => {
    const ps = (s.prov || s.providers || {})[pv] || { enabled: false, limit: 0, models: [], usedTokens: 0, usedReqs: 0 };
    return `<div class="prow">
      <span class="pvn">${esc(providerMeta(pv).label)}</span>
      <label class="switch"><input type="checkbox" data-prov="${pv}" data-field="enabled" ${ps.enabled ? 'checked' : ''}><i></i></label>
      <span class="lbl">${shareLimitLabel(pv)}</span>
      <input type="number" min="0" data-prov="${pv}" data-field="limit" value="${ps.limit || 0}">
      <input type="text" data-prov="${pv}" data-field="models" value="${esc((ps.models || []).join(','))}" placeholder="${t('share_models_ph')}">
      <span class="used" data-usage="${pv}">${t('share_used')} ${ps.usedReqs || 0}${t('share_times')} / ${fmtNum(ps.usedTokens || 0)} tok</span>
    </div>`;
  }).join('');
  const P = s.prov || s.providers || {};
  const totReqs = SHARE_PROVS.reduce((a, pv) => a + ((P[pv] || {}).usedReqs || 0), 0);
  const totTok = SHARE_PROVS.reduce((a, pv) => a + ((P[pv] || {}).usedTokens || 0), 0);
  return `<div class="share-item" data-id="${s.id}">
    <div class="head">
      <span class="nm">${esc(s.name || s.id)}</span>
      <input type="text" class="mono share-key" readonly value="${esc(s.key)}" style="width:270px">
      <button class="sm" data-act="copy">📋</button>
      <span class="muted" data-usage-total>${t('share_used')} ${totReqs}${t('share_times')} / ${fmtNum(totTok)} tok</span>
      <label class="switch" title="${t('st_on')}"><input type="checkbox" data-act="toggle" ${s.enabled ? 'checked' : ''}><i></i></label>
      <button class="sm danger" data-act="del">${t('act_delete')}</button>
    </div>
    <div class="share-provs">${provs}</div>
  </div>`;
}

function renderShares() {
  const box = $('#shareList'); if (!box) return;
  box.innerHTML = shareCache.length ? shareCache.map(shareItemHTML).join('') : `<div class="empty">${t('share_none')}</div>`;
  box.querySelectorAll('.share-item').forEach(item => {
    const id = item.dataset.id;
    const s = shareCache.find(x => x.id === id);
    if (!s) return;
    item.querySelector('[data-act="copy"]').addEventListener('click', () => copyText(s.key));
    item.querySelector('[data-act="toggle"]').addEventListener('change', async e => {
      try { await patch(`/api/panel/shares/${id}`, { enabled: e.target.checked }); toast(t('saved_ok')); }
      catch (err) { toast(err.message, true); e.target.checked = !e.target.checked; }
    });
    item.querySelector('[data-act="del"]').addEventListener('click', async () => {
      if (!confirm(t('share_del_confirm'))) return;
      try { await del(`/api/panel/shares/${id}`); await loadShares(); toast(t('saved_ok')); }
      catch (err) { toast(err.message, true); }
    });
    item.querySelectorAll('input[data-prov]').forEach(inp => {
      inp.addEventListener('change', async () => {
        const providers = {};
        SHARE_PROVS.forEach(pv => {
          const en = item.querySelector(`input[data-prov="${pv}"][data-field="enabled"]`).checked;
          const li = parseInt(item.querySelector(`input[data-prov="${pv}"][data-field="limit"]`).value, 10) || 0;
          const models = item.querySelector(`input[data-prov="${pv}"][data-field="models"]`).value
            .split(',').map(x => x.trim()).filter(Boolean);
          providers[pv] = { enabled: en, limit: li, models };
        });
        try { await patch(`/api/panel/shares/${id}`, { providers }); toast(t('saved_ok')); }
        catch (err) { toast(err.message, true); }
      });
    });
  });
  renderShareCreate();
}

function renderShareCreate() {
  const box = $('#shareCreate'); if (!box) return;
  if (box.dataset.built === '1') return; // 只构建一次（i18n 文案切换时重建）
  box.dataset.built = '1';
  const provRows = SHARE_PROVS.map(pv => `<div class="prow">
      <span class="pvn">${esc(providerMeta(pv).label)}</span>
      <label class="switch"><input type="checkbox" id="sc_${pv}_en" checked><i></i></label>
      <span class="lbl">${shareLimitLabel(pv)}</span>
      <input type="number" min="0" id="sc_${pv}_limit" value="0">
      <input type="text" id="sc_${pv}_models" placeholder="${t('share_models_ph')}">
    </div>`).join('');
  box.innerHTML = `<div style="margin-top:12px">
    <div class="row" style="gap:10px;margin-bottom:2px">
      <input type="text" id="shareName" placeholder="${t('share_name_ph')}" style="flex:1;max-width:300px">
    </div>
    <div class="share-provs">${provRows}</div>
    <div class="cfoot"><button class="primary" id="btnShareCreate">${t('share_create')}</button></div>
  </div>`;
  $('#btnShareCreate').addEventListener('click', async () => {
    const name = $('#shareName').value.trim();
    const providers = {};
    SHARE_PROVS.forEach(pv => {
      providers[pv] = {
        enabled: $(`#sc_${pv}_en`).checked,
        limit: parseInt($(`#sc_${pv}_limit`).value, 10) || 0,
        models: $(`#sc_${pv}_models`).value.split(',').map(x => x.trim()).filter(Boolean),
      };
    });
    try {
      await post('/api/panel/shares', { name, providers });
      $('#shareName').value = '';
      toast(t('share_created'));
      await loadShares();
    } catch (e) { toast(e.message, true); }
  });
}

/* ───────────────────────── theme ───────────────────────── */
// 深色（默认）/浅色/新年三款；通过 html[data-theme] 切换 CSS 变量，localStorage 持久化
const THEME_KEY = 'th_theme';
function applyTheme(th) {
  document.documentElement.dataset.theme = th;
  try { localStorage.setItem(THEME_KEY, th); } catch (_) {}
  const sel = $('#themeSel');
  if (sel) sel.value = th;
}
{
  let th = 'dark';
  try { th = localStorage.getItem(THEME_KEY) || 'dark'; } catch (_) {}
  applyTheme(th);
}
$('#themeSel').addEventListener('change', e => applyTheme(e.target.value));

/* ───────────────────────── language ───────────────────────── */
$('#langSel').addEventListener('change', e => {
  LANG = e.target.value;
  localStorage.setItem('th_lang', LANG);
  applyI18n();
  buildFmtOptions();
});

/* ───────────────────────── boot ───────────────────────── */
async function boot() {
  applyI18n();
  buildFmtOptions();
  try { cfgData = await api('/api/panel/config'); } catch {}
  await loadOverview();
  renderModels();
  renderExamples();
  renderSettings(); // cfgData 到位后渲染设置页（applyI18n 时配置可能尚未加载）
  loadTunnel();
  loadShares();
  loadUsageLog();
  initUsageStats();
  loadUsageStats();
  loadPrices(); // 价格页预取（切到该页即时渲染）
}
boot();
setInterval(loadOverview, 30000);
// hash 路由：刷新后回到原页面（#plugins / #logs …）
{
  const initial = decodeURIComponent((location.hash || '').replace(/^#/, ''));
  if (initial && initial !== 'dashboard') showPage(initial);
}

/* ───────────────────────── 插件页 ───────────────────────── */
let plugCache = [];
let plugShelfCache = null;
let plugTab = 'market';

async function loadPlugins() {
  try {
    const r = await api('/api/panel/plugins');
    plugCache = r.plugins || [];
    renderPlugins();
    renderPlugCards();
  } catch (e) { toast(e.message, true); }
}

function renderPlugins() {
  const box = $('#plugList');
  if (!plugCache.length) { box.innerHTML = `<div class="empty">${t('plug_none')}</div>`; return; }
  box.innerHTML = plugCache.map(p => `
    <div class="acct">
      <div class="avatar">🧩</div>
      <div class="info">
        <div class="name">${esc(p.name)} <span class="pver">v${esc(p.version)}</span>
          <span class="badge ${p.enabled ? 'ok' : ''}">${p.enabled ? t('st_on') : t('st_off')}</span>
          <span class="badge">${esc(p.source)}</span></div>
        <div class="meta"><span>${esc(p.description || '')}</span></div>
        ${p.author ? `<div class="meta"><span>${esc(p.author)}</span></div>` : ''}
      </div>
      <div class="acts">
        <label class="switch" title="${p.enabled ? t('act_disable') : t('act_enable')}">
          <input type="checkbox" data-plug-toggle="${esc(p.id)}" ${p.enabled ? 'checked' : ''}><i></i>
        </label>
        <button class="sm danger" data-plug-del="${esc(p.id)}">${t('plug_uninstall')}</button>
      </div>
    </div>`).join('');
}

// 插件卡片页 RPC 桥：沙箱 iframe 无同源权限，卡片页 postMessage 过来，这里代调 RPC 再回传。
window.addEventListener('message', async ev => {
  const d = ev.data || {};
  if (!d.plugRpc || !d.plugRpc.method || !ev.source) { console.log('[plug-bridge] skip:', JSON.stringify(d).slice(0, 80), 'src:', !!ev.source); return; }
  const { reqId, method, params } = d.plugRpc;
  const reply = (payload) => { try { ev.source.postMessage({ plugRpcReply: { reqId, ...payload } }, '*'); console.log('[plug-bridge] replied', method, JSON.stringify(payload).slice(0, 80)); } catch (e) { console.log('[plug-bridge] reply throw', e.message); } };
  try {
    // 调用方插件 id 从消息来源 iframe 的 src 推断（/plugins-assets/<id>/…）
    let pid = '';
    const frames = document.querySelectorAll('iframe');
    for (const f of frames) {
      if (f.contentWindow === ev.source) {
        const m = (f.getAttribute('src') || '').match(/plugins-assets\/([^/]+)\//);
        if (m) pid = decodeURIComponent(m[1]);
        break;
      }
    }
    console.log('[plug-bridge] msg', method, 'pid=', pid);
    if (!pid) return reply({ ok: false, error: '无法识别来源插件' });
    const res = await fetch(`/api/panel/plugins/${encodeURIComponent(pid)}/rpc`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ method, params })
    });
    const j = await res.json();
    if (j.ok) reply({ ok: true, result: j.result });
    else reply({ ok: false, error: j.error || ('HTTP ' + res.status) });
  } catch (e) {
    reply({ ok: false, error: String(e && e.message || e) });
  }
});

function renderPlugCards() {
  const cards = plugCache.filter(p => p.enabled && p.hasPage);
  const sec = $('#plugCardsSec'), box = $('#plugCards');
  sec.style.display = cards.length ? '' : 'none';
  box.innerHTML = cards.map(p => `
    <div class="card" style="margin-bottom:14px">
      <div class="sec-head"><h2>${esc(p.pageTitle || p.name)}</h2><span class="badge">${esc(p.id)}</span></div>
      <iframe src="${esc(p.pageURL)}" sandbox="allow-scripts"
        style="width:100%;height:280px;border:none;background:var(--card2);border-radius:9px"></iframe>
    </div>`).join('');
}

$('#plugList').addEventListener('change', async e => {
  const id = e.target.dataset && e.target.dataset.plugToggle;
  if (!id) return;
  try {
    await post('/api/panel/plugins/toggle', { id, enabled: e.target.checked });
    toast(t('saved_ok'));
    loadPlugins();
  } catch (err) { toast(err.message, true); e.target.checked = !e.target.checked; }
});

$('#plugList').addEventListener('click', async e => {
  const id = e.target.dataset && e.target.dataset.plugDel;
  if (!id) return;
  if (!confirm(t('plug_confirm_uninstall'))) return;
  try {
    await post('/api/panel/plugins/uninstall', { id });
    toast(t('saved_ok'));
    loadPlugins();
  } catch (err) { toast(err.message, true); }
});

/* ── 添加插件模态 ── */
function openPlugModal() {
  $('#plugModal').classList.add('show');
  switchPlugTab('market');
  loadShelf();
}
function closePlugModal() { $('#plugModal').classList.remove('show'); }

function switchPlugTab(src) {
  plugTab = src;
  $$('#plugTabs button').forEach(b => b.classList.toggle('on', b.dataset.src === src));
  $('#plugTabMarket').style.display = src === 'market' ? '' : 'none';
  $('#plugTabGithub').style.display = src === 'github' ? '' : 'none';
  $('#plugTabLocal').style.display = src === 'local' ? '' : 'none';
}

$('#plugTabs').addEventListener('click', e => {
  const b = e.target.closest('button'); if (b) switchPlugTab(b.dataset.src);
});
$('#btnPluginAdd').addEventListener('click', openPlugModal);
$('#plugCancel').addEventListener('click', closePlugModal);
$('#plugModal').addEventListener('click', e => { if (e.target === $('#plugModal')) closePlugModal(); });

async function loadShelf() {
  const box = $('#plugTabMarket');
  try {
    const r = await api('/api/panel/plugins/market');
    plugShelfCache = r.items || [];
    const mirrors = r.mirrors || [];
    // GitHub 源下拉：直连 + 镜像
    const sel = $('#plugMirrorSel');
    sel.innerHTML = `<option value="">${t('plug_mirror_direct')}</option>` +
      mirrors.filter(m => m).map(m => `<option value="${esc(m)}">${esc(m.replace(/^https?:\/\//, '').replace(/\/$/, ''))}</option>`).join('');
    if (!plugShelfCache.length) {
      box.innerHTML = `<div class="empty">${t('plug_market_empty')}</div>`;
      return;
    }
    const installedIds = new Set(plugCache.map(p => p.id));
    box.innerHTML = plugShelfCache.map(p => `
      <div class="acct">
        <div class="avatar">${p.builtin ? '📦' : '🛒'}</div>
        <div class="info">
          <div class="name">${esc(p.name)} <span class="pver">v${esc(p.version)}</span>
            ${p.builtin ? `<span class="badge acc">${t('plug_shelf_builtin')}</span>` : ''}</div>
          <div class="meta"><span>${esc(p.description || '')}</span></div>
        </div>
        <div class="acts">
          ${installedIds.has(p.id)
            ? `<span class="badge ok">${t('plug_market_installed')}</span>`
            : `<button class="sm primary" data-plug-install-builtin="${esc(p.id)}">${t('plug_market_install')}</button>`}
        </div>
      </div>`).join('');
  } catch (e) { box.innerHTML = `<div class="empty">${esc(e.message)}</div>`; }
}

$('#plugTabMarket').addEventListener('click', async e => {
  const id = e.target.dataset && e.target.dataset.plugInstallBuiltin;
  if (!id) return;
  e.target.disabled = true;
  try {
    await post('/api/panel/plugins/install-builtin', { id });
    toast(t('plug_installed_ok'));
    closePlugModal();
    loadPlugins();
  } catch (err) { toast(t('plug_failed') + err.message, true); e.target.disabled = false; }
});

$('#plugInstallBtn').addEventListener('click', async e => {
  const btn = e.currentTarget;
  btn.disabled = true;
  btn.textContent = t('plug_installing');
  try {
    if (plugTab === 'github') {
      const repo = $('#plugRepoInput').value.trim();
      if (!repo) throw new Error(t('plug_repo_label'));
      await post('/api/panel/plugins/install-github', { repo, mirror: $('#plugMirrorSel').value });
    } else if (plugTab === 'local') {
      const path = $('#plugPathInput').value.trim();
      if (!path) throw new Error(t('plug_path_label'));
      await post('/api/panel/plugins/install-local', { path });
    } else {
      throw new Error('shelf: 选择货架条目安装');
    }
    toast(t('plug_installed_ok'));
    closePlugModal();
    loadPlugins();
  } catch (err) { toast(t('plug_failed') + err.message, true); }
  btn.disabled = false;
  btn.textContent = t('plug_install');
});

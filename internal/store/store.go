// Package store 多账号凭据与运行状态持久化（data/accounts.json，0600 原子写）。
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	PWorkBuddy = "workbuddy"
	PTrae      = "trae"
	PZCode     = "zcode"
	PQwen      = "qwen"
	POllama    = "ollama"
	PCustom    = "custom"
	PFree      = "free"
	POpencode  = "opencode"
	PDeepSeek  = "deepseek"
)

// QuotaPart 额度明细（权益包 / 额度窗口）。
type QuotaPart struct {
	Name      string  `json:"name"`
	Total     float64 `json:"total"`
	Used      float64 `json:"used"`
	Remain    float64 `json:"remain"`
	Unit      string  `json:"unit,omitempty"`
	Pending   bool    `json:"pending,omitempty"`
	ExpiresAt int64   `json:"expiresAt,omitempty"`
}

// QuotaSnapshot 一次额度查询的统一快照。
type QuotaSnapshot struct {
	Total     float64     `json:"total"`
	Used      float64     `json:"used"`
	Remain    float64     `json:"remain"`
	Unit      string      `json:"unit,omitempty"`
	Plan      string      `json:"plan,omitempty"`
	Source    string      `json:"source,omitempty"`
	Packs     int         `json:"packs,omitempty"`
	Parts     []QuotaPart `json:"parts,omitempty"`
	Note      string      `json:"note,omitempty"`
	UpdatedAt int64       `json:"updatedAt"`
}

// Account 一个第三方账号（凭据 + 运行状态）。
type Account struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`        // workbuddy | trae | zcode
	Realm    string `json:"realm,omitempty"` // workbuddy: cn|global；zcode: bigmodel|zai
	UID      string `json:"uid,omitempty"`
	Nickname string `json:"nickname,omitempty"`
	Email    string `json:"email,omitempty"`
	Enabled  bool   `json:"enabled"`

	// 凭据（WorkBuddy / Trae 为主凭据；ZCode 的 AccessToken = zcode JWT）
	AccessToken  string            `json:"accessToken,omitempty"`
	RefreshToken string            `json:"refreshToken,omitempty"`
	ExpiresAt    int64             `json:"expiresAt,omitempty"` // unix 秒
	Domain       string            `json:"domain,omitempty"`
	EnterpriseID string            `json:"enterpriseId,omitempty"`
	Extra        map[string]string `json:"extra,omitempty"` // provider 专属字段

	CreatedAt   int64 `json:"createdAt"`
	LastRefresh int64 `json:"lastRefresh,omitempty"`

	// 池状态（持久化，重启保留）
	CooldownUntil  int64  `json:"cooldownUntil,omitempty"`
	CooldownReason string `json:"cooldownReason,omitempty"`
	Dead           bool   `json:"dead,omitempty"`
	DeadReason     string `json:"deadReason,omitempty"`

	LastCheckinDay string         `json:"lastCheckinDay,omitempty"`
	LastCheckinAt  int64          `json:"lastCheckinAt,omitempty"`
	LastCheckinMsg string         `json:"lastCheckinMsg,omitempty"`
	LastQuota      *QuotaSnapshot `json:"lastQuota,omitempty"`
}

// Extra 键（各 provider 约定）
const (
	ExtraTraeMachineID = "machineId"
	ExtraTraeDeviceID  = "deviceId"
	ExtraTraeAPIHost   = "apiHost"
	// 本机 Trae 客户端已注册的设备身份（iCubeAuthInfo://icube-dc:*）。
	// 对话通道（agent-v3）的 JWT 绑定设备：本机同步的 token 只认客户端
	// 自己的 device_id（未注册的随机号会被 4011 access_rejected 拒绝）。
	// 签到/额度仍用随机号（ExtraTraeDeviceID）隔离风控。
	ExtraTraeClientDeviceID  = "clientDeviceId"
	ExtraTraeClientMachineID = "clientMachineId"
	// Trae 客户端登录信封（storage.json 里 tc 加密串原样保存，供一键切换回写 IDE）
	ExtraTraeAuthEnvelope   = "traeAuthEnv"   // iCubeAuthInfo://icube.cloudide
	ExtraTraeEntEnvelope    = "traeEntEnv"    // iCubeEntitlementInfo://icube.cloudide
	ExtraTraeServerEnvelope = "traeServerEnv" // iCubeServerData://icube.cloudide
	ExtraZCodeDeviceMid     = "deviceMid"
	ExtraZCodeCredentials   = "credentials" // 原始 credentials.json 内容（多为 enc:v1 密文）
	ExtraZCodeLoginProvider = "loginProvider"
	ExtraZCodeBigmodelAT    = "bigmodelAccessToken"
	ExtraZCodeBigmodelRT    = "bigmodelRefreshToken"
	ExtraZCodeZaiAT         = "zaiAccessToken"

	// wb-switch 导出文件导入时保留的元数据（仅展示/诊断，不参与鉴权）
	ExtraWBSessionState     = "wbSessionState"     // auth_raw.sessionState，用于登出/失效检测
	ExtraWBRefreshExpiresAt = "wbRefreshExpiresAt" // refresh_token 过期时刻（unix 秒）
	ExtraWBImportSource     = "wbImportSource"     // 来源标记：wb-switch / manual / local
	ExtraWBPhone            = "wbPhone"            // profile_raw.phoneNumber
	ExtraWBUin              = "wbUin"              // profile_raw.uin

	// custom（外部 API）账号字段
	ExtraCustomBaseURL = "customBaseURL" // 上游地址，如 https://api.deepseek.com
	ExtraCustomStyle   = "customStyle"   // openai（默认）| anthropic
	ExtraCustomModels  = "customModels"  // 逗号分隔模型列表；空 = 自动发现
	ExtraCustomSlug    = "customSlug"    // 模型前缀别名，如 deepseek → "deepseek:模型名"
)

func NewID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Store 账号集合（内存 + 磁盘）。
type Store struct {
	mu       sync.RWMutex
	path     string
	accounts []*Account
	deleted  map[string]int64 // 删除墓碑 key=provider|uid → 删除时间：防启动自动导入复活（2026-12-19）
}

func deletedKey(provider, uid string) string { return provider + "|" + uid }

func Load(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{
		path:    filepath.Join(dataDir, "accounts.json"),
		deleted: map[string]int64{},
	}
	if b, err := os.ReadFile(s.path); err == nil && len(b) > 0 {
		if err := json.Unmarshal(b, &s.accounts); err != nil {
			return nil, err
		}
	}
	// 墓碑文件缺省/损坏都不阻塞启动（最坏情况 = 被删账号重启后被自动导入复活）
	if b, err := os.ReadFile(filepath.Join(dataDir, "deleted.json")); err == nil && len(b) > 0 {
		_ = json.Unmarshal(b, &s.deleted)
	}
	return s, nil
}

func (s *Store) Save() error {
	s.mu.RLock()
	data, err := json.MarshalIndent(s.accounts, "", "  ")
	var del []byte
	if s.deleted != nil {
		del, _ = json.MarshalIndent(s.deleted, "", "  ")
	}
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	// 墓碑随每次落盘一起持久化（deleted.json）
	if del != nil {
		dpath := filepath.Join(filepath.Dir(s.path), "deleted.json")
		dtmp := dpath + ".tmp"
		if os.WriteFile(dtmp, append(del, '\n'), 0o600) == nil {
			_ = os.Rename(dtmp, dpath)
		}
	}
	return nil
}

func (s *Store) All() []*Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Account, 0, len(s.accounts))
	for _, a := range s.accounts {
		out = append(out, a.Clone())
	}
	return out
}

func (s *Store) ByProvider(name string) []*Account {
	var out []*Account
	for _, a := range s.All() {
		if a.Provider == name {
			out = append(out, a)
		}
	}
	return out
}

func (s *Store) Get(id string) *Account {
	for _, a := range s.All() {
		if a.ID == id {
			return a
		}
	}
	return nil
}

// Upsert 按 ID 插入或替换并落盘。
func (s *Store) Upsert(a *Account) error {
	// 带 UID 的显式添加/更新 = 用户明确意图，自动清除该账号的删除墓碑
	s.ClearDeleted(a.Provider, a.UID)
	s.mu.Lock()
	replaced := false
	for i, e := range s.accounts {
		if e.ID == a.ID {
			s.accounts[i] = a
			replaced = true
			break
		}
	}
	if !replaced {
		s.accounts = append(s.accounts, a)
	}
	s.mu.Unlock()
	return s.Save()
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	for i, e := range s.accounts {
		if e.ID == id {
			// 留墓碑：本机客户端的登录凭据还在，重启自动导入会按 uid 复活已删账号
			if e.UID != "" {
				if s.deleted == nil {
					s.deleted = map[string]int64{}
				}
				s.deleted[deletedKey(e.Provider, e.UID)] = time.Now().Unix()
			}
			s.accounts = append(s.accounts[:i], s.accounts[i+1:]...)
			break
		}
	}
	s.mu.Unlock()
	return s.Save()
}

// IsDeleted 该 provider+uid 的账号是否被用户删除过（墓碑），启动自动导入据此跳过。
func (s *Store) IsDeleted(provider, uid string) bool {
	if uid == "" {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.deleted[deletedKey(provider, uid)]
	return ok
}

// ClearDeleted 清除墓碑（手动重新导入/添加同一账号视为用户的明确意图）。
func (s *Store) ClearDeleted(provider, uid string) {
	if uid == "" {
		return
	}
	s.mu.Lock()
	k := deletedKey(provider, uid)
	if _, ok := s.deleted[k]; !ok {
		s.mu.Unlock()
		return
	}
	delete(s.deleted, k)
	s.mu.Unlock()
	_ = s.Save()
}

// Mutate 原地修改账号（拷贝-写回-落盘）。
func (s *Store) Mutate(id string, fn func(a *Account)) error {
	s.mu.Lock()
	var target *Account
	for _, e := range s.accounts {
		if e.ID == id {
			target = e
			break
		}
	}
	s.mu.Unlock()
	if target == nil {
		return os.ErrNotExist
	}
	fn(target)
	return s.Save()
}

func (a *Account) Clone() *Account {
	cp := *a
	if a.Extra != nil {
		cp.Extra = make(map[string]string, len(a.Extra))
		for k, v := range a.Extra {
			cp.Extra[k] = v
		}
	}
	return &cp
}

func (a *Account) ExtraGet(k string) string {
	if a.Extra == nil {
		return ""
	}
	return a.Extra[k]
}

func (a *Account) ExtraSet(k, v string) {
	if a.Extra == nil {
		a.Extra = map[string]string{}
	}
	a.Extra[k] = v
}

func (a *Account) NeedsRefresh(skew time.Duration) bool {
	if a.RefreshToken == "" || a.ExpiresAt <= 0 {
		return false
	}
	return time.Now().Unix() >= a.ExpiresAt-int64(skew.Seconds())
}

// DisplayedName 面板展示名。
func (a *Account) DisplayedName() string {
	if a.Nickname != "" {
		return a.Nickname
	}
	if a.Email != "" {
		return a.Email
	}
	if a.UID != "" {
		return a.UID
	}
	return a.ID
}

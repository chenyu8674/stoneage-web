package world

// 幸存者账号 meta：多线路共用一份（对照 Families / ShareFamilies）。
// 只经本管理器读写 store.AccountMeta；不进 w.players，不复用 Family/Trade 协议。

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"sa/server/internal/store"
)

// AccountMetas 是跨线路共享的账号幸存徽章与局外强化。
type AccountMetas struct {
	mu  sync.Mutex
	db  store.Store
	log *slog.Logger
}

// NewAccountMetas 创建共享管理器（开机时挂到各线路）。
func NewAccountMetas(db store.Store, log *slog.Logger) *AccountMetas {
	return &AccountMetas{db: db, log: log}
}

func (a *AccountMetas) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second)
}

// Get 读账号 meta；无行时 store 侧会建默认全 0。
func (a *AccountMetas) Get(accountID int64) (store.AccountMeta, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ctx, cancel := a.ctx()
	defer cancel()
	return a.db.GetAccountMeta(ctx, accountID)
}

// AddBadge 增加幸存徽章（amount≥0）；并发安全。
func (a *AccountMetas) AddBadge(accountID int64, amount int) (store.AccountMeta, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ctx, cancel := a.ctx()
	defer cancel()
	return a.db.AddSurvivorBadge(ctx, accountID, amount)
}

// SpendBadge 扣除幸存徽章；不足回 store.ErrInsufficientBadge，余额不变。
func (a *AccountMetas) SpendBadge(accountID int64, amount int) (store.AccountMeta, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ctx, cancel := a.ctx()
	defer cancel()
	return a.db.SpendSurvivorBadge(ctx, accountID, amount)
}

// GetUnlockLv 读局外强化等级（未知 key 为 0）。
func (a *AccountMetas) GetUnlockLv(accountID int64, key string) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ctx, cancel := a.ctx()
	defer cancel()
	return a.db.GetUnlockLv(ctx, accountID, key)
}

// SetUnlockLv 写局外强化等级。
func (a *AccountMetas) SetUnlockLv(accountID int64, key string, lv int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	ctx, cancel := a.ctx()
	defer cancel()
	return a.db.SetUnlockLv(ctx, accountID, key, lv)
}

// AccountMetas 回传这条线路用的账号 meta；ShareAccountMetas 让几条线路共用同一份。
func (w *World) AccountMetas() *AccountMetas { return w.ameta }

func (w *World) ShareAccountMetas(m *AccountMetas) {
	if m == nil {
		return
	}
	w.ameta = m
}

// SurvivorRuns 回传跨线路共享的幸存者局表；ShareSurvivorRuns 挂载同一份。
func (w *World) SurvivorRuns() *SurvivorRuns { return w.sruns }

func (w *World) ShareSurvivorRuns(r *SurvivorRuns) {
	if r == nil {
		return
	}
	w.sruns = r
}

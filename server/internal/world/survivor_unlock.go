package world

// 幸存者局外强化：费用曲线与首批可购目录（S1.2）。
// 不复用 shopBuy；扩展关卡不可跳级。

import (
	"errors"
	"fmt"

	"sa/server/internal/store"
)

// 强化标的 ID（存进 account_meta.unlocks）
const (
	UnlockStartShell   = "start_shell"   // 开局甲片：100 + 5×Lv
	UnlockExtendFloors = "extend_floors" // 扩展关卡：Lv1→29，Lv2→30
)

// ErrUnlockDenied 是升级被拒（满级 / 徽章不足 / 未知项 / 跳级等）
var ErrUnlockDenied = errors.New("局外强化升级被拒")

// UnlockDef 是局外强化目录项。
type UnlockDef struct {
	Key     string
	Name    string
	MaxLv   int
	Effect  string // 给客户端的说明
	Initial int    // 效果初始值（开局甲片用）
	PerLv   int    // 每级加算
}

// SurvivorUnlockCatalog 是 S1.2 首批可购（其余主表在 S1.3）。
var SurvivorUnlockCatalog = []UnlockDef{
	{Key: UnlockStartShell, Name: "开局甲片", MaxLv: 10, Effect: "开局甲片=100+5×Lv", Initial: 100, PerLv: 5},
	{Key: UnlockExtendFloors, Name: "扩展关卡", MaxLv: 2, Effect: "Lv1可进29；Lv2可进30", Initial: 0, PerLv: 1},
}

// UnlockUpgradeCost 是升到第 L 级的当级费：22+7×(L-1)；L<1 回 0。
func UnlockUpgradeCost(level int) int {
	if level < 1 {
		return 0
	}
	return 22 + 7*(level-1)
}

func unlockDef(key string) (UnlockDef, bool) {
	for _, d := range SurvivorUnlockCatalog {
		if d.Key == key {
			return d, true
		}
	}
	return UnlockDef{}, false
}

// StartShellAmount 是开局甲片数量（无强化=100）。
func StartShellAmount(lv int) int {
	if lv < 0 {
		lv = 0
	}
	return 100 + 5*lv
}

// BuyUnlock 花徽章把 key 从当前 Lv 升 1 级；不可跳级、不可超 MaxLv。
func (a *AccountMetas) BuyUnlock(accountID int64, key string) (store.AccountMeta, int, int, error) {
	return a.BuyUnlockTo(accountID, key, -1)
}

// BuyUnlockTo 升到 targetLv；targetLv<0 表示只升一级。目标必须是 cur+1（禁止跳级）。
func (a *AccountMetas) BuyUnlockTo(accountID int64, key string, targetLv int) (meta store.AccountMeta, newLv int, cost int, err error) {
	def, ok := unlockDef(key)
	if !ok {
		return store.AccountMeta{}, 0, 0, fmt.Errorf("%w: 未知强化", ErrUnlockDenied)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	ctx, cancel := a.ctx()
	defer cancel()

	m, err := a.db.GetAccountMeta(ctx, accountID)
	if err != nil {
		return store.AccountMeta{}, 0, 0, err
	}
	cur := m.Unlocks[key]
	if cur >= def.MaxLv {
		return m, cur, 0, fmt.Errorf("%w: 已满级", ErrUnlockDenied)
	}
	next := cur + 1
	if targetLv >= 0 && targetLv != next {
		return m, cur, 0, fmt.Errorf("%w: 不可跳级", ErrUnlockDenied)
	}
	cost = UnlockUpgradeCost(next)
	if m.Badge < cost {
		return m, cur, cost, store.ErrInsufficientBadge
	}
	if _, err = a.db.SpendSurvivorBadge(ctx, accountID, cost); err != nil {
		return m, cur, cost, err
	}
	if err := a.db.SetUnlockLv(ctx, accountID, key, next); err != nil {
		_, _ = a.db.AddSurvivorBadge(ctx, accountID, cost)
		got, _ := a.db.GetAccountMeta(ctx, accountID)
		return got, cur, cost, err
	}
	got, err := a.db.GetAccountMeta(ctx, accountID)
	return got, next, cost, err
}

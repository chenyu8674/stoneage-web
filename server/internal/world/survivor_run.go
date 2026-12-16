package world

// 幸存者单局：空白进场、与大地图隔离（不调 World.Enter，不进 w.players，不写 characters）。

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"sa/server/internal/store"
)

// 局内三资源初始值（无强化）
const (
	SurvivorStartResource = 100
	SurvivorStartLevel    = 1
)

// 局状态
const (
	RunPhasePrep     = "prep"      // 准备区（可开战前放弃）
	RunPhaseFight    = "fight"     // 战斗中
	RunPhasePostWin  = "post_win"  // 胜后等奖励员
	RunPhaseDone     = "done"      // 已退局/通关（管理器内会删）
)

var (
	ErrSurvivorRunExists   = errors.New("已有进行中的幸存者局")
	ErrSurvivorRunNone     = errors.New("没有进行中的幸存者局")
	ErrSurvivorBadPhase    = errors.New("当前阶段不允许此操作")
)

// SurvivorRun 是一局内存态（退局即毁，不落主角色档）。
type SurvivorRun struct {
	AccountID int64
	Level     int
	Shell     int // 甲片
	Shellfish int // 海贝
	Cookie    int // 饼干
	Floor     int // 当前层（1 起）
	Wins      int // 已领奖胜场
	Phase     string
}

// SurvivorRuns 跨线路共享的进行中局表（一账号一局）。
type SurvivorRuns struct {
	mu   sync.Mutex
	log  *slog.Logger
	ameta *AccountMetas
	byAcc map[int64]*SurvivorRun
}

func NewSurvivorRuns(ameta *AccountMetas, log *slog.Logger) *SurvivorRuns {
	return &SurvivorRuns{ameta: ameta, log: log, byAcc: map[int64]*SurvivorRun{}}
}

func (r *SurvivorRuns) Get(accountID int64) (*SurvivorRun, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.byAcc[accountID]
	if !ok || run == nil {
		return nil, false
	}
	cp := *run
	return &cp, true
}

// Start 开空白局；已有局则拒绝。开局资源读局外强化。
func (r *SurvivorRuns) Start(accountID int64) (*SurvivorRun, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byAcc[accountID]; ok {
		return nil, ErrSurvivorRunExists
	}
	shell := SurvivorStartResource
	if r.ameta != nil {
		if lv, err := r.ameta.GetUnlockLv(accountID, UnlockStartShell); err == nil {
			shell = StartShellAmount(lv)
		}
		// 海贝/饼干强化在 S1.3；S2.1 暂固定 100
	}
	run := &SurvivorRun{
		AccountID: accountID,
		Level:     SurvivorStartLevel,
		Shell:     shell,
		Shellfish: SurvivorStartResource,
		Cookie:    SurvivorStartResource,
		Floor:     1,
		Wins:      0,
		Phase:     RunPhasePrep,
	}
	r.byAcc[accountID] = run
	cp := *run
	return &cp, nil
}

// Abandon 开战前（prep）放弃：不补发徽章，销毁局。
func (r *SurvivorRuns) Abandon(accountID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.byAcc[accountID]
	if !ok || run == nil {
		return ErrSurvivorRunNone
	}
	if run.Phase != RunPhasePrep {
		return fmt.Errorf("%w: 仅准备区可开战前放弃", ErrSurvivorBadPhase)
	}
	delete(r.byAcc, accountID)
	return nil
}

// Destroy 任意阶段清局（战败/断线/通关）；不补发未领徽章。
func (r *SurvivorRuns) Destroy(accountID int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byAcc, accountID)
}

// SnapshotMain 对照用：主角色关键字段拷贝（测试断言字节级不变）。
func SnapshotMain(c store.Character) store.Character {
	return c
}

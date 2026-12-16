package world

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"sa/server/internal/store"
)

func newRuns(t *testing.T) (*SurvivorRuns, *AccountMetas, int64) {
	t.Helper()
	_, ameta, id := openMetaTestStore(t)
	runs := NewSurvivorRuns(ameta, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})))
	return runs, ameta, id
}

// T2.1.1：无局外强化开局 → 等级1；三资源100；空装（本结构无装字段即空）
func TestSurvivorStartBlank(t *testing.T) {
	runs, _, id := newRuns(t)
	run, err := runs.Start(id)
	if err != nil {
		t.Fatal(err)
	}
	if run.Level != 1 || run.Shell != 100 || run.Shellfish != 100 || run.Cookie != 100 {
		t.Fatalf("空白开局不对：%+v", run)
	}
	if run.Floor != 1 || run.Wins != 0 || run.Phase != RunPhasePrep {
		t.Fatalf("初始层/阶段不对：%+v", run)
	}
}

// T2.1.2：开局甲片 Lv10 → 甲片150；海贝/饼干仍100
func TestSurvivorStartWithShellUnlock(t *testing.T) {
	runs, ameta, id := newRuns(t)
	if _, err := ameta.AddBadge(id, 1000); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		if _, _, _, err := ameta.BuyUnlock(id, UnlockStartShell); err != nil {
			t.Fatal(err)
		}
	}
	run, err := runs.Start(id)
	if err != nil {
		t.Fatal(err)
	}
	if run.Shell != 150 {
		t.Fatalf("甲片应为150，得到 %d", run.Shell)
	}
	if run.Shellfish != 100 || run.Cookie != 100 {
		t.Fatalf("海贝/饼干应仍100：%d %d", run.Shellfish, run.Cookie)
	}
}

// T2.1.3：已有进行局再开 → 拒绝
func TestSurvivorStartRejectDuplicate(t *testing.T) {
	runs, _, id := newRuns(t)
	if _, err := runs.Start(id); err != nil {
		t.Fatal(err)
	}
	if _, err := runs.Start(id); !errors.Is(err, ErrSurvivorRunExists) {
		t.Fatalf("应拒绝第二局：%v", err)
	}
}

// T2.1.4：开局不改主角色存档字段
func TestSurvivorStartDoesNotTouchCharacter(t *testing.T) {
	db, err := store.OpenSQLite(t.TempDir() + "/char.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	acc, err := db.CreateAccount(ctx, "MainChar", "secret", "code")
	if err != nil {
		t.Fatal(err)
	}
	c, err := db.CreateCharacter(ctx, store.Character{
		AccountID: acc.ID, Name: "主角", Sprite: 100000, Level: 42,
		Floor: 1000, X: 10, Y: 20, Gold: 7777, Items: `{"x":1}`, Pets: `{"p":2}`,
		EndEvents: "1,2", NowEvents: "3",
	})
	if err != nil {
		t.Fatal(err)
	}
	before, err := db.GetCharacter(ctx, acc.ID, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	ameta := NewAccountMetas(db, slog.Default())
	runs := NewSurvivorRuns(ameta, slog.Default())
	if _, err := runs.Start(acc.ID); err != nil {
		t.Fatal(err)
	}
	after, err := db.GetCharacter(ctx, acc.ID, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if before.Level != after.Level || before.Gold != after.Gold || before.Items != after.Items ||
		before.Pets != after.Pets || before.EndEvents != after.EndEvents || before.NowEvents != after.NowEvents ||
		before.Floor != after.Floor || before.X != after.X || before.Y != after.Y {
		t.Fatalf("主角色被改动：\nbefore=%+v\nafter=%+v", before, after)
	}
}

// T2.2.1 / T2.2.3：开战前放弃 → badge+0；局销毁；主角色不变（无主角色时只验局与徽章）
func TestSurvivorAbandonBeforeFight(t *testing.T) {
	runs, ameta, id := newRuns(t)
	if _, err := ameta.AddBadge(id, 7); err != nil {
		t.Fatal(err)
	}
	if _, err := runs.Start(id); err != nil {
		t.Fatal(err)
	}
	if err := runs.Abandon(id); err != nil {
		t.Fatal(err)
	}
	if _, ok := runs.Get(id); ok {
		t.Fatal("放弃后局应销毁")
	}
	m, err := ameta.Get(id)
	if err != nil || m.Badge != 7 {
		t.Fatalf("放弃不得补发徽章：badge=%d err=%v", m.Badge, err)
	}
}

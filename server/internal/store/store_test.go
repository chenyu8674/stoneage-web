package store

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestStore(t *testing.T) {
	ctx := context.Background()
	s, err := OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	a, err := s.CreateAccount(ctx, "Alice", "secret", "code")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateAccount(ctx, "alice", "x", "code"); !errors.Is(err, ErrExists) {
		t.Fatalf("账号名应不区分大小写唯一，得到 %v", err)
	}
	if _, err := s.Authenticate(ctx, "alice", "wrong"); !errors.Is(err, ErrBadLogin) {
		t.Fatal("错误密码应失败")
	}
	if _, err := s.Authenticate(ctx, "nobody", "x"); !errors.Is(err, ErrBadLogin) {
		t.Fatal("不存在的账号应失败")
	}
	if got, err := s.Authenticate(ctx, "ALICE", "secret"); err != nil || got.ID != a.ID {
		t.Fatalf("登录失败：%v", err)
	}

	c, err := s.CreateCharacter(ctx, Character{AccountID: a.ID, Name: "石器勇者", Sprite: 100000, Level: 1, Floor: 1006, X: 15, Y: 22})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCharacter(ctx, Character{AccountID: a.ID, Name: "石器勇者", Sprite: 100005}); !errors.Is(err, ErrExists) {
		t.Fatal("角色名应唯一")
	}
	if err := s.SavePosition(ctx, c.ID, 1000, 5, 6, 3); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetCharacter(ctx, a.ID, c.ID)
	if got.Floor != 1000 || got.X != 5 || got.Y != 6 || got.Dir != 3 {
		t.Fatalf("存档位置不对：%+v", got)
	}
	if _, err := s.GetCharacter(ctx, a.ID+1, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("不能读到别人账号下的角色")
	}
	if err := s.DeleteCharacter(ctx, a.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListCharacters(ctx, a.ID); len(list) != 0 {
		t.Fatal("删除后列表应为空")
	}
	if _, err := s.CreateCharacter(ctx, Character{AccountID: a.ID, Name: "石器勇者", Sprite: 100000}); err != nil {
		t.Fatalf("删除后名字应可重用：%v", err)
	}
}

// T0.1.1 / T0.1.2 / T0.1.3：账号 meta 默认值、Spend 成功与不足拒绝
func TestAccountMetaBadge(t *testing.T) {
	ctx := context.Background()
	s, err := OpenSQLite(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	a, err := s.CreateAccount(ctx, "Surv", "secret", "code")
	if err != nil {
		t.Fatal(err)
	}

	// T0.1.1：旧库无 meta → 读出 badge=0、强化全 0
	m, err := s.GetAccountMeta(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if m.Badge != 0 || m.ClaimedWins != 0 || m.BestWins != 0 {
		t.Fatalf("默认 meta 应全 0：%+v", m)
	}
	if len(m.Unlocks) != 0 {
		t.Fatalf("默认 unlocks 应为空：%v", m.Unlocks)
	}
	if lv, err := s.GetUnlockLv(ctx, a.ID, "start_shell"); err != nil || lv != 0 {
		t.Fatalf("默认强化 Lv 应为 0：lv=%d err=%v", lv, err)
	}

	if _, err := s.AddSurvivorBadge(ctx, a.ID, 100); err != nil {
		t.Fatal(err)
	}
	// T0.1.2：badge=100 Spend 30 → 70
	m, err = s.SpendSurvivorBadge(ctx, a.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	if m.Badge != 70 {
		t.Fatalf("Spend 后 badge 应为 70，得到 %d", m.Badge)
	}

	// 调到 10 再测不足
	if _, err := s.SpendSurvivorBadge(ctx, a.ID, 60); err != nil {
		t.Fatal(err)
	}
	m, err = s.GetAccountMeta(ctx, a.ID)
	if err != nil || m.Badge != 10 {
		t.Fatalf("准备不足用例失败：badge=%d err=%v", m.Badge, err)
	}
	// T0.1.3：badge=10 Spend 30 → 拒绝，仍为 10
	m, err = s.SpendSurvivorBadge(ctx, a.ID, 30)
	if !errors.Is(err, ErrInsufficientBadge) {
		t.Fatalf("徽章不足应回 ErrInsufficientBadge，得到 %v", err)
	}
	if m.Badge != 10 {
		t.Fatalf("拒绝后 badge 仍应为 10，得到 %d", m.Badge)
	}
	if m.Badge < 0 {
		t.Fatal("badge 不可为负")
	}

	if err := s.SetUnlockLv(ctx, a.ID, "start_shell", 3); err != nil {
		t.Fatal(err)
	}
	if lv, err := s.GetUnlockLv(ctx, a.ID, "start_shell"); err != nil || lv != 3 {
		t.Fatalf("SetUnlockLv 失败：lv=%d err=%v", lv, err)
	}
	m, err = s.GetAccountMeta(ctx, a.ID)
	if err != nil || m.Unlocks["start_shell"] != 3 {
		t.Fatalf("Unlocks 未持久化：%+v err=%v", m, err)
	}
}

// T0.1.4：SaveProgress 字段列表与改前字节级一致（集合不增不减）
func TestSaveProgressColsFrozen(t *testing.T) {
	want := "level,exp,dp,charm,hp,mp,points,vital,str,tgh,dex,earth,water,fire,wind,trans,gold,items,elder,savepoints,fame,pool,endevent,nowevent,pets,magic,addexp,pig,addressbook,family,luck,luck_time,trans_eq"
	if SaveProgressCols != want {
		t.Fatalf("SaveProgress 列集合被改动：\nwant %s\ngot  %s", want, SaveProgressCols)
	}
	// charCols 仍须覆盖同一批进度字段（不含 id/account 等身份列）
	for _, col := range strings.Split(want, ",") {
		if !strings.Contains(charCols, col) {
			t.Fatalf("charCols 缺少进度列 %q", col)
		}
	}
	// 徽章不得写进角色行；survivor 分型列可读但不进 SaveProgress
	for _, forbidden := range []string{"badge", "unlocks", "account_meta"} {
		if strings.Contains(charCols, forbidden) {
			t.Fatalf("charCols 不得含 %q", forbidden)
		}
	}
	if !strings.Contains(charCols, "survivor") {
		t.Fatal("charCols 应含 survivor 分型列")
	}
	if strings.Contains(SaveProgressCols, "survivor") || strings.Contains(SaveProgressCols, "badge") {
		t.Fatal("SaveProgress 不得含 survivor/badge")
	}
}

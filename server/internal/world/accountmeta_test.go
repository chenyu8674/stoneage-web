package world

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"sa/server/internal/store"
)

func openMetaTestStore(t *testing.T) (store.Store, *AccountMetas, int64) {
	t.Helper()
	db, err := store.OpenSQLite(filepath.Join(t.TempDir(), "ameta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a, err := db.CreateAccount(context.Background(), "MetaUser", "secret", "code")
	if err != nil {
		t.Fatal(err)
	}
	m := NewAccountMetas(db, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})))
	return db, m, a.ID
}

// T0.2.1：两条线路（两份 World 指针）共用一份 AccountMetas，并发 Add 不丢
func TestAccountMetasConcurrentAdd(t *testing.T) {
	_, meta, id := openMetaTestStore(t)
	w1 := &World{ameta: meta}
	w2 := &World{ameta: meta}
	w1.ShareAccountMetas(meta)
	w2.ShareAccountMetas(meta)
	if w1.AccountMetas() != w2.AccountMetas() {
		t.Fatal("ShareAccountMetas 后两线路应指向同一管理器")
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if _, err := w1.AccountMetas().AddBadge(id, 50); err != nil {
			t.Errorf("line1 Add: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if _, err := w2.AccountMetas().AddBadge(id, 50); err != nil {
			t.Errorf("line2 Add: %v", err)
		}
	}()
	wg.Wait()

	got, err := meta.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Badge != 100 {
		t.Fatalf("并发 Add(50)+Add(50) 终态应为 100，得到 %d", got.Badge)
	}
}

// T0.2.2：badge=40 并发 Spend(30)×2 → 恰好一次成功一次拒，终态 10
func TestAccountMetasConcurrentSpend(t *testing.T) {
	_, meta, id := openMetaTestStore(t)
	if _, err := meta.AddBadge(id, 40); err != nil {
		t.Fatal(err)
	}

	var okN, failN atomic.Int32
	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			defer wg.Done()
			_, err := meta.SpendBadge(id, 30)
			if err == nil {
				okN.Add(1)
				return
			}
			if errors.Is(err, store.ErrInsufficientBadge) {
				failN.Add(1)
				return
			}
			t.Errorf("意外错误：%v", err)
		}()
	}
	wg.Wait()
	if okN.Load() != 1 || failN.Load() != 1 {
		t.Fatalf("期望 1 成功 1 拒绝，得到 ok=%d fail=%d", okN.Load(), failN.Load())
	}
	got, err := meta.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Badge != 10 {
		t.Fatalf("终态 badge 应为 10，得到 %d", got.Badge)
	}
}

// T0.2.3：进程重启（关库再开）后 meta 一致
func TestAccountMetasPersistAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "persist.db")
	db1, err := store.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := db1.CreateAccount(context.Background(), "Persist", "secret", "code")
	if err != nil {
		t.Fatal(err)
	}
	m1 := NewAccountMetas(db1, slog.Default())
	if _, err := m1.AddBadge(a.ID, 77); err != nil {
		t.Fatal(err)
	}
	if err := m1.SetUnlockLv(a.ID, "start_shell", 2); err != nil {
		t.Fatal(err)
	}
	before, err := m1.Get(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	db1.Close()

	db2, err := store.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	m2 := NewAccountMetas(db2, slog.Default())
	after, err := m2.Get(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Badge != before.Badge || after.Unlocks["start_shell"] != 2 {
		t.Fatalf("重启后不一致：before=%+v after=%+v", before, after)
	}
}

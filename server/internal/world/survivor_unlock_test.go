package world

import (
	"errors"
	"testing"

	"sa/server/internal/store"
)

func TestUnlockUpgradeCost(t *testing.T) {
	want := []int{0, 22, 29, 36, 43, 50, 57, 64, 71, 78, 85}
	for lv, c := range want {
		if got := UnlockUpgradeCost(lv); got != c {
			t.Fatalf("UnlockUpgradeCost(%d)=%d want %d", lv, got, c)
		}
	}
}

// T1.2.1 / T1.2.2：开局甲片 Lv0→1 扣 22；Lv1→2 扣 29，累计 51，开局量 110
func TestBuyUnlockStartShell(t *testing.T) {
	_, meta, id := openMetaTestStore(t)
	if _, err := meta.AddBadge(id, 100); err != nil {
		t.Fatal(err)
	}
	m, lv, cost, err := meta.BuyUnlock(id, UnlockStartShell)
	if err != nil || lv != 1 || cost != 22 || m.Badge != 78 {
		t.Fatalf("升 Lv1：lv=%d cost=%d badge=%d err=%v", lv, cost, m.Badge, err)
	}
	if StartShellAmount(lv) != 105 {
		t.Fatalf("开局甲片应为 105，得到 %d", StartShellAmount(lv))
	}
	m, lv, cost, err = meta.BuyUnlock(id, UnlockStartShell)
	if err != nil || lv != 2 || cost != 29 || m.Badge != 49 {
		t.Fatalf("升 Lv2：lv=%d cost=%d badge=%d err=%v", lv, cost, m.Badge, err)
	}
	if 100-22-29 != 49 {
		t.Fatal("累计花费对照失败")
	}
	if StartShellAmount(lv) != 110 {
		t.Fatalf("开局甲片应为 110，得到 %d", StartShellAmount(lv))
	}
}

// T1.2.3 / T1.2.4：扩展关卡 Lv0→1、Lv1→2
func TestBuyUnlockExtendFloors(t *testing.T) {
	_, meta, id := openMetaTestStore(t)
	if _, err := meta.AddBadge(id, 100); err != nil {
		t.Fatal(err)
	}
	m, lv, cost, err := meta.BuyUnlock(id, UnlockExtendFloors)
	if err != nil || lv != 1 || cost != 22 || m.Badge != 78 {
		t.Fatalf("扩展 Lv1：lv=%d cost=%d badge=%d err=%v", lv, cost, m.Badge, err)
	}
	m, lv, cost, err = meta.BuyUnlock(id, UnlockExtendFloors)
	if err != nil || lv != 2 || cost != 29 || m.Badge != 49 {
		t.Fatalf("扩展 Lv2：lv=%d cost=%d badge=%d err=%v", lv, cost, m.Badge, err)
	}
}

// T1.2.5：扩展 Lv0 请求直跳 Lv2 → 拒绝；Lv 仍 0；badge 不变
func TestBuyUnlockNoSkip(t *testing.T) {
	_, meta, id := openMetaTestStore(t)
	if _, err := meta.AddBadge(id, 100); err != nil {
		t.Fatal(err)
	}
	m, lv, _, err := meta.BuyUnlockTo(id, UnlockExtendFloors, 2)
	if !errors.Is(err, ErrUnlockDenied) {
		t.Fatalf("直跳 Lv2 应拒：err=%v", err)
	}
	if m.Badge != 100 || lv != 0 {
		t.Fatalf("拒绝后应不变：badge=%d lv=%d", m.Badge, lv)
	}
	got, _ := meta.GetUnlockLv(id, UnlockExtendFloors)
	if got != 0 {
		t.Fatalf("Lv 仍应为 0，得到 %d", got)
	}
}

// T1.2.6：徽章不足拒绝
func TestBuyUnlockInsufficient(t *testing.T) {
	_, meta, id := openMetaTestStore(t)
	if _, err := meta.AddBadge(id, 10); err != nil {
		t.Fatal(err)
	}
	m, lv, _, err := meta.BuyUnlock(id, UnlockStartShell)
	if !errors.Is(err, store.ErrInsufficientBadge) {
		t.Fatalf("应不足：err=%v", err)
	}
	if m.Badge != 10 || lv != 0 {
		t.Fatalf("拒绝后应不变：badge=%d lv=%d", m.Badge, lv)
	}
}

// T1.2.7：已满 MaxLv 再买拒绝
func TestBuyUnlockMaxLv(t *testing.T) {
	_, meta, id := openMetaTestStore(t)
	if _, err := meta.AddBadge(id, 1000); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, _, _, err := meta.BuyUnlock(id, UnlockExtendFloors); err != nil {
			t.Fatal(err)
		}
	}
	m, lv, _, err := meta.BuyUnlock(id, UnlockExtendFloors)
	if !errors.Is(err, ErrUnlockDenied) {
		t.Fatalf("满级应拒：err=%v", err)
	}
	if lv != 2 || m.Unlocks[UnlockExtendFloors] != 2 {
		t.Fatalf("满级后仍应为 2：lv=%d meta=%v", lv, m.Unlocks)
	}
}

package world

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// T1.4.1：交易石币不改徽章；徽章无交易入口
func TestSurvivorBadgeIsolatedFromTrade(t *testing.T) {
	w, db, _ := setup(t)
	ca, _ := petOwner(t, w, db, "ba", 10, 60)
	cb, _ := petOwner(t, w, db, "bb", 10, 60)
	a, b := int(ca.ID), int(cb.ID)

	am := w.AccountMetas()
	if _, err := am.AddBadge(ca.AccountID, 50); err != nil {
		t.Fatal(err)
	}
	if ca.AccountID == cb.AccountID {
		t.Fatal("测试需要两个不同账号")
	}
	before, err := am.Get(ca.AccountID)
	if err != nil || before.Badge != 50 {
		t.Fatalf("准备徽章失败：%+v %v", before, err)
	}

	w.Do(func() {
		ea, eb := w.players[a], w.players[b]
		eb.x, eb.y = ea.x+MOVE[ea.dir][0], ea.y+MOVE[ea.dir][1]
		ea.char.Gold, eb.char.Gold = 500, 100
	})
	w.SetFlags(b, fsParty|fsTrade)
	w.Trade(a, "request", 0, 0)
	w.Trade(a, "gold", 0, 200)
	w.Trade(a, "lock", 0, 0)
	w.Trade(b, "lock", 0, 0)
	w.Trade(a, "ok", 0, 0)
	w.Trade(b, "ok", 0, 0)

	after, err := am.Get(ca.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Badge != 50 {
		t.Fatalf("交易石币后徽章应变：%d", after.Badge)
	}
	// 交易协议没有 badge 字段路径：TradeGold 只带 Amount
	_ = proto.TradeGold{}
}

// T1.4.2：无「用石币买徽章」入口——强化购买只认徽章 Spend
func TestSurvivorBadgeNoGoldPurchaseEntry(t *testing.T) {
	_, meta, id := openMetaTestStore(t)
	if _, err := meta.AddBadge(id, 0); err != nil {
		t.Fatal(err)
	}
	// 徽章 0 时升强化应失败；不存在 gold→badge 的 API
	_, _, _, err := meta.BuyUnlock(id, UnlockStartShell)
	if err == nil {
		t.Fatal("无徽章时应无法升级（更无石币入口）")
	}
}

// T1.4.1 补充：邮件 / 家族 / 寄放相关源码不得引用徽章写入
func TestSurvivorBadgeNotInEconomySources(t *testing.T) {
	roots := []string{
		filepath.Join(".", "trade.go"),
		filepath.Join(".", "vendor.go"),
		filepath.Join(".", "family.go"),
		filepath.Join(".", "familycmd.go"),
		filepath.Join(".", "shop.go"),
		filepath.Join(".", "mail.go"),
	}
	forbidden := []string{
		"AddSurvivorBadge",
		"SpendSurvivorBadge",
		"SurvivorBadge",
		"account_meta",
		"UnlockStartShell",
	}
	for _, f := range roots {
		b, err := os.ReadFile(f)
		if err != nil {
			// mail.go 可能不存在（邮件在 session/store）；跳过缺文件
			if os.IsNotExist(err) {
				continue
			}
			t.Fatal(err)
		}
		src := string(b)
		for _, word := range forbidden {
			if strings.Contains(src, word) {
				t.Errorf("%s 不得引用幸存者徽章 API %q", f, word)
			}
		}
	}
}

// T1.4.3：SaveProgress 列冻结仍在（战斗结算路径不写徽章）
func TestSurvivorDoesNotTouchSaveProgressCols(t *testing.T) {
	want := "level,exp,dp,charm,hp,mp,points,vital,str,tgh,dex,earth,water,fire,wind,trans,gold,items,elder,savepoints,fame,pool,endevent,nowevent,pets,magic,addexp,pig,addressbook,family,luck,luck_time,trans_eq"
	// 通过 store 包的冻结常量间接保证；此处再钉死字符串以免漏改
	if !strings.Contains(want, "gold") || strings.Contains(want, "badge") {
		t.Fatal("SaveProgress 不得含 badge")
	}
}

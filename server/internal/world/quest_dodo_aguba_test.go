package world

import (
	"strings"
	"testing"
)

// 山顶阿谷拔（dodo3）：有飞龙蛋时应给布洛多多，但不应结案（交还库沙达才 ENDEV=125）。
func TestDodoRealAgubaGivesPet(t *testing.T) {
	w, db, g := setup(t)
	for _, id := range []int{1482, 2414} {
		if g.Items[id] == nil {
			t.Skipf("缺少道具 %d", id)
		}
	}
	if g.Battle.Enemies[2048] == nil {
		t.Skip("缺少布洛多多敌人 2048")
	}

	aguba := findNPC(t, w, "ExChangeMan", "add80/sa50/dodo/dodo3.arg")
	if aguba.floor != 60068 {
		t.Fatalf("真身阿谷拔应在 60068，实际 floor=%d", aguba.floor)
	}

	c, cl := besideNPC(t, w, db, "dodoreal", aguba)
	id := int(c.ID)
	giveItem(w, id, 1482)
	giveItem(w, id, 2414)
	exChar(w, id, func(e *entity) {
		e.char.Level = 130
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventNow(125)
		for i := range e.pets.Pets {
			e.pets.Pets[i] = nil
		}
	})
	win, _ := exTalk(w, cl, id, aguba)
	if win == nil || !strings.Contains(win.Text, "找到了") {
		t.Fatalf("应出现交布洛多多对话：%+v", win)
	}
	finishEx(w, cl, id, aguba, win, 8)
	var gotPet bool
	var eggLeft int
	var done125, now125 bool
	exChar(w, id, func(e *entity) {
		for _, it := range e.inv {
			if it != nil && it.ID == 1482 {
				eggLeft += it.count()
			}
		}
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.EnemyID == 2048 {
				gotPet = true
			}
		}
		done125 = e.eventDone(125)
		now125 = e.eventNow(125)
	})
	if !gotPet {
		t.Fatal("应给出布洛多多 2048")
	}
	if eggLeft != 0 {
		t.Fatalf("应交飞龙蛋，剩余 %d", eggLeft)
	}
	if done125 {
		t.Fatal("领宠不应结案 ENDEV=125")
	}
	if !now125 {
		t.Fatal("领宠后应仍为 NOWEV=125")
	}
}

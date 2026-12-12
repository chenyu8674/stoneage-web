package world

import (
	"strings"
	"testing"
)

// 库沙达收回 50 级布洛多多后才结案（ENDEV=125）。
func TestDodoKushadaTakeLv50(t *testing.T) {
	w, db, g := setup(t)
	if g.Items[2414] == nil || g.Items[21344] == nil {
		t.Skip("缺少贝壳或奖励道具")
	}
	if g.Battle.Enemies[2048] == nil || g.Battle.Temps[1042] == nil {
		t.Skip("缺少布洛多多")
	}
	n := findNPC(t, w, "ExChangeMan", "add80/sa50/dodo/dodo4.arg")
	c, cl := besideNPC(t, w, db, "dodokusa", n)
	id := int(c.ID)
	giveItem(w, id, 2414)
	exChar(w, id, func(e *entity) {
		e.char.Level = 130
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventNow(125)
		for i := range e.pets.Pets {
			e.pets.Pets[i] = nil
		}
		pet := w.petFromEnemy(g.Battle.Enemies[2048])
		pet.Level = 50
		pet.EventPet = false
		w.addPet(e, pet)
	})
	win, _ := exTalk(w, cl, id, n)
	if win == nil || strings.Contains(win.Text, "瘦小") {
		t.Fatalf("50 级应可交还，不应说瘦小：%+v", win)
	}
	if !strings.Contains(win.Text, "布洛多多") {
		t.Fatalf("应出现交还对话：%+v", win)
	}
	finishEx(w, cl, id, n, win, 8)
	var hasReward, hasPet, done125, now125 bool
	exChar(w, id, func(e *entity) {
		for _, it := range e.inv {
			if it != nil && it.ID == 21344 {
				hasReward = true
			}
		}
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.TempNo == 1042 {
				hasPet = true
			}
		}
		done125 = e.eventDone(125)
		now125 = e.eventNow(125)
	})
	if !hasReward {
		t.Fatal("应得到奖励 21344")
	}
	if hasPet {
		t.Fatal("应收回布洛多多")
	}
	if !done125 {
		t.Fatal("交还后应 ENDEV=125")
	}
	if now125 {
		t.Fatal("交还后应清除 NOWEV=125")
	}
}

// 阿谷拔误关 ENDEV=125 后，库沙达仍应收下 50 级布洛多多。
func TestDodoKushadaTakeAfterEarlyEndFlag(t *testing.T) {
	w, db, g := setup(t)
	if g.Items[2414] == nil || g.Items[21344] == nil || g.Battle.Enemies[2048] == nil {
		t.Skip("缺少资料")
	}
	n := findNPC(t, w, "ExChangeMan", "add80/sa50/dodo/dodo4.arg")
	c, cl := besideNPC(t, w, db, "dodokusa2", n)
	id := int(c.ID)
	giveItem(w, id, 2414)
	exChar(w, id, func(e *entity) {
		e.char.Level = 130
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventDone(125) // 旧流程在阿谷拔处已结案
		for i := range e.pets.Pets {
			e.pets.Pets[i] = nil
		}
		pet := w.petFromEnemy(g.Battle.Enemies[2048])
		pet.Level = 50
		pet.EventPet = false
		w.addPet(e, pet)
	})
	win, _ := exTalk(w, cl, id, n)
	if win == nil || strings.Contains(win.Text, "瘦小") {
		t.Fatalf("误关标后仍应可交还：%+v", win)
	}
	finishEx(w, cl, id, n, win, 8)
	var hasReward, hasPet bool
	exChar(w, id, func(e *entity) {
		for _, it := range e.inv {
			if it != nil && it.ID == 21344 {
				hasReward = true
			}
		}
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.TempNo == 1042 {
				hasPet = true
			}
		}
	})
	if !hasReward || hasPet {
		t.Fatalf("应发奖并收回宠：reward=%v pet=%v", hasReward, hasPet)
	}
}

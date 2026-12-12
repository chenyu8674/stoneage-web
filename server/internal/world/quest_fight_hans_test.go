package world

import (
	"strings"
	"testing"
)

// 汉斯收千年枪铠（EventNo:102）：应交古瓜与枪铠、设 ENDEV=102；之后古瓜用尼斯特产换谢礼，英嘉给戒指（104），汉斯给战士铠（105）。
func TestFightHansHandIn102(t *testing.T) {
	w, db, g := setup(t)
	for _, id := range []int{20167, 20168, 20169, 20150, 20170} {
		if g.Items[id] == nil {
			t.Skipf("缺少道具 %d", id)
		}
	}
	hans := findNPC(t, w, "ExChangeMan", "add80/eden2/fight/fight-hans")
	kuga := findNPC(t, w, "ExChangeMan", "add80/eden2/fight/fight-kuga")
	engua := findNPC(t, w, "ExChangeMan", "add80/eden2/fight/fight-engua")
	grown := enemyOfTemp(t, g, 914)

	c, cl := besideNPC(t, w, db, "hans102", hans)
	id := int(c.ID)
	givePet(t, w, id, grown, 1)
	giveItem(w, id, 20168)
	giveItem(w, id, 20167)
	exChar(w, id, func(e *entity) {
		e.char.Level = 100
		e.setEventDone(101)
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.TempNo == 914 {
				pet.EventPet = true
			}
		}
	})

	win, _ := exTalk(w, cl, id, hans)
	if win == nil {
		t.Fatalf("LV100 应交枪铠应弹出 ACCEPT：%s", savekingFlags(w, id))
	}
	if !strings.Contains(win.Text, "千年枪铠") {
		t.Fatalf("应提到千年枪铠：%q flags=%s", win.Text, savekingFlags(w, id))
	}
	finishEx(w, cl, id, hans, win, 16)

	var haveArmor, havePet, done102 bool
	exChar(w, id, func(e *entity) {
		done102 = e.eventDone(102)
		haveArmor = w.countItem(e, 20168) > 0
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.TempNo == 914 {
				havePet = true
			}
		}
	})
	if !done102 || haveArmor || havePet {
		t.Fatalf("应交后应 ENDEV=102 且收走枪铠与古瓜：done=%v armor=%v pet=%v %s", done102, haveArmor, havePet, savekingFlags(w, id))
	}

	// 古瓜：有尼斯特产时应换谢礼
	w.Do(func() { w.placeOnFloor(w.players[id], kuga.floor, kuga.x+1, kuga.y, 2) })
	cl.take()
	win, _ = exTalk(w, cl, id, kuga)
	if win == nil {
		t.Fatal("交完汉斯后跟古瓜应有对话")
	}
	finishEx(w, cl, id, kuga, win, 12)
	if exCount(w, id, 20167) != 0 {
		t.Fatalf("古瓜应收回尼斯特产，对话=%q", win.Text)
	}
	if exCount(w, id, 20170) < 1 {
		t.Fatalf("古瓜应给谢礼 20170，剩特产=%d 谢礼=%d", exCount(w, id, 20167), exCount(w, id, 20170))
	}

	// 英嘉：ENDEV=102 领戒指 → ENDEV=104
	w.Do(func() { w.placeOnFloor(w.players[id], engua.floor, engua.x+1, engua.y, 2) })
	cl.take()
	win, _ = exTalk(w, cl, id, engua)
	if win == nil || !strings.Contains(win.Text, "戒指") && !strings.Contains(win.Text, "交给他们") {
		t.Fatalf("应找英嘉领谢礼：%+v", win)
	}
	finishEx(w, cl, id, engua, win, 8)
	var done104 bool
	exChar(w, id, func(e *entity) { done104 = e.eventDone(104) })
	if !done104 || exCount(w, id, 20169) < 1 {
		t.Fatalf("英嘉后应 ENDEV=104 与戒指：%s count=%d", savekingFlags(w, id), exCount(w, id, 20169))
	}

	// 汉斯：ENDEV=104 领战士铠 → ENDEV=105
	w.Do(func() { w.placeOnFloor(w.players[id], hans.floor, hans.x+1, hans.y, 2) })
	cl.take()
	win, _ = exTalk(w, cl, id, hans)
	if win == nil {
		t.Fatal("ENDEV=104 时应能向汉斯领战士铠")
	}
	finishEx(w, cl, id, hans, win, 8)
	var done105 bool
	exChar(w, id, func(e *entity) { done105 = e.eventDone(105) })
	if !done105 || exCount(w, id, 20150) < 1 {
		t.Fatalf("汉斯铠后应 ENDEV=105：%s armor=%d", savekingFlags(w, id), exCount(w, id, 20150))
	}
}

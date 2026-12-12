package world

import (
	"strings"
	"testing"
)

// 风城小猪：只有把 60 级莱比交给欧弟（EndSetFlg:113）才算已完成；仅 ENDEV=121 仍进行中。
func TestWindPigCompleteOnOodyLv60(t *testing.T) {
	w, db, g := setup(t)
	if g.Battle.Enemies[1929] == nil || g.Battle.Temps[966] == nil {
		t.Skip("缺少莱比")
	}
	n := findNPC(t, w, "ExChangeMan", "eden3/pig/oody")
	c, cl := besideNPC(t, w, db, "pigend", n)
	id := int(c.ID)

	questState := func() string {
		var state string
		w.Do(func() {
			for _, q := range w.questLog(w.players[id]) {
				if q.ID == 43 {
					state = q.State
				}
			}
		})
		return state
	}

	// 只有从莱多拿到莱比（ENDEV=121）时仍进行中
	exChar(w, id, func(e *entity) {
		e.char.Level = 100
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventDone(112)
		e.setEventDone(121)
		e.setEventNow(113)
	})
	if s := questState(); !strings.Contains(s, "进行") {
		t.Fatalf("仅 ENDEV=121 应进行中，实际 %q", s)
	}

	givePet(t, w, id, g.Battle.Enemies[1929], 60)
	win, _ := exTalk(w, cl, id, n)
	if win == nil || !strings.Contains(win.Text, "莱比") {
		t.Fatalf("应出现交还莱比对白：%+v", win)
	}
	finishEx(w, cl, id, n, win, 8)

	var done113, now113, hasLabi, hasGift bool
	exChar(w, id, func(e *entity) {
		done113 = e.eventDone(113)
		now113 = e.eventNow(113)
		for _, pet := range e.pets.Pets {
			if pet == nil {
				continue
			}
			if pet.TempNo == 966 {
				hasLabi = true
			}
			if pet.EnemyID == 1559 || pet.TempNo == 726 {
				hasGift = true
			}
		}
	})
	if !done113 {
		t.Fatal("交还后应 ENDEV=113")
	}
	if now113 {
		t.Fatal("交还后应清除 NOWEV=113")
	}
	if hasLabi {
		t.Fatal("应收回 60 级莱比")
	}
	if !hasGift {
		t.Fatal("应得到回礼小猪（乌力莱德 1559）")
	}
	if s := questState(); !strings.Contains(s, "完成") {
		t.Fatalf("交还欧弟后应已完成，实际 %q", s)
	}
}

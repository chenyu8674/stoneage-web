package world

import (
	"strings"
	"testing"
)

// 地精灵任务：把威灵石交给大地精灵后才 ENDEV=181 结案。
func TestEarthSpiritCompleteOnStoneReturn(t *testing.T) {
	w, db, g := setup(t)
	if g.Items[19560] == nil {
		t.Skip("缺少威灵石资料")
	}
	elf := findNPC(t, w, "ExChangeMan", "earth60101_47_32")
	c, cl := besideNPC(t, w, db, "earthstone", elf)
	id := int(c.ID)
	giveItem(w, id, 19560)
	exChar(w, id, func(e *entity) {
		e.char.Level = 100
		for _, ev := range []int{4, 81, 83, 171, 172, 173, 174} {
			e.setEventDone(ev)
		}
	})
	// TYPE:MESSAGE：说话当下就收威灵石、发灵石并 EndSetFlg:181
	win, _ := exTalk(w, cl, id, elf)
	t.Logf("对话窗口：%+v", win)
	var done181 bool
	var stoneLeft, spirit int
	exChar(w, id, func(e *entity) {
		done181 = e.eventDone(181)
		for _, it := range e.inv {
			if it == nil {
				continue
			}
			if it.ID == 19560 {
				stoneLeft += it.count()
			}
			if it.ID == 2282 || it.ID == 2283 || it.ID == 2284 {
				spirit += it.count()
			}
		}
	})
	if stoneLeft != 0 {
		t.Fatalf("应收走威灵石，剩余 %d", stoneLeft)
	}
	if spirit != 1 {
		t.Fatalf("应得到灵石 2282..2284 之一，实际 %d", spirit)
	}
	if !done181 {
		t.Fatal("交还威灵石后应 ENDEV=181")
	}

	// 任务日志：已完成
	var state string
	w.Do(func() {
		for _, q := range w.questLog(w.players[id]) {
			if q.ID == 60 {
				state = q.State
			}
		}
	})
	if !strings.Contains(state, "完成") {
		t.Fatalf("地精灵任务应显示已完成，实际 %q", state)
	}
}

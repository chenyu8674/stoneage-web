package world

import (
	"strings"
	"testing"
)

// 拯救布洛多多：拿到飞龙蛋后与萨伊洛山洞第四层阿谷拔对话，应推进并传到五层找真身。
func TestDodoEggReturnToAguba(t *testing.T) {
	w, db, g := setup(t)
	for _, id := range []int{1482, 2414} {
		if g.Items[id] == nil {
			t.Skipf("缺少道具 %d", id)
		}
	}
	aguba := findNPC(t, w, "ExChangeMan", "add80/sa50/dodo/dodo2.arg")
	c, cl := besideNPC(t, w, db, "dodoegg", aguba)
	id := int(c.ID)
	giveItem(w, id, 1482)
	giveItem(w, id, 2414)
	exChar(w, id, func(e *entity) {
		e.char.Level = 130
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventNow(125)
	})

	win, _ := exTalk(w, cl, id, aguba)
	if win == nil || !strings.Contains(win.Text, "蛋") {
		t.Fatalf("有飞龙蛋时应推进交蛋对话：%+v", win)
	}
	finishEx(w, cl, id, aguba, win, 8)
	var floor, x, y int
	exChar(w, id, func(e *entity) {
		floor, x, y = e.floor, e.x, e.y
	})
	if floor != 60067 || abs(x-121) > 2 || abs(y-8) > 2 {
		t.Fatalf("交蛋后应传到 60067 (121,8) 附近，实际 %d (%d,%d)", floor, x, y)
	}
}

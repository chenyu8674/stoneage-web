package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 拯救布洛多多：巧克力交过后被暴龙 GP 团打飞，帕加应补发巧克力；布洛沙达有骨头 KEY 时可再进。
func TestDodoChocolateRefillAndReenter(t *testing.T) {
	w, db, g := setup(t)
	for _, id := range []int{1480, 1481, 2414} {
		if g.Items[id] == nil {
			t.Skipf("缺少道具 %d", id)
		}
	}
	paga := findNPC(t, w, "ExChangeMan", "add80/sa50/dodo/dodo.arg")
	shada := findNPC(t, w, "WarpMan", "add80/sa50/dodo/dodowarp1.arg")

	c, cl := besideNPC(t, w, db, "dodochoco", paga)
	id := int(c.ID)
	giveItem(w, id, 1481)
	giveItem(w, id, 2414)
	exChar(w, id, func(e *entity) {
		e.char.Level = 130
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventNow(125)
	})

	win, _ := exTalk(w, cl, id, paga)
	if win == nil || !strings.Contains(win.Text, "巧克力") {
		t.Fatalf("丢了巧克力应向帕加补发：%+v", win)
	}
	finishEx(w, cl, id, paga, win, 8)
	if exCount(w, id, 1480) < 1 {
		t.Fatal("帕加应补发巧克力 1480")
	}

	// 布洛沙达：只有骨头 KEY + 贝壳、没有巧克力时也可再进
	c2, cl2 := besideNPC(t, w, db, "dodoreenter", shada)
	id2 := int(c2.ID)
	giveItem(w, id2, 1481)
	giveItem(w, id2, 2414)
	exChar(w, id2, func(e *entity) {
		e.char.Level = 130
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventNow(125)
	})
	w.Talk(id2, shada.id)
	msgs := cl2.take()
	win2, ok := find[*proto.NpcWindow](msgs)
	if !ok || win2.Buttons&BtnYesNo == 0 {
		t.Fatalf("有骨头 KEY 时应可再进：%+v %v", win2, warpChats(msgs))
	}
	t.Logf("再进窗口 seq=%d text=%q", win2.Seq, win2.Text)
	_, msgs = exReply(w, cl2, id2, shada, win2, BtnYes)
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok || ef.Floor != 60075 {
		var floor int
		exChar(w, id2, func(e *entity) { floor = e.floor })
		t.Fatalf("应传到 60075：ef=%+v floor=%d chats=%v", ef, floor, warpChats(msgs))
	}
}

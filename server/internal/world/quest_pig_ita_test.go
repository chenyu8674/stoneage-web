package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 风城小猪：伊塔 CHANGEBBI:100821 应变成小猪形象；再对话可 CHANGEBBI:MYBBI 变回（需 ENDEV=113）。
func TestItaChangeBBIToPig(t *testing.T) {
	w, db, _ := setup(t)
	n := findNPC(t, w, "WarpMan", "eden3/karo/etar")
	c, cl := besideNPC(t, w, db, "itapig", n)
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 100
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventDone(112)
		e.setEventNow(113)
	})

	w.Talk(id, n.id)
	win, ok := find[*proto.NpcWindow](cl.take())
	if !ok || win.Buttons != BtnYesNo {
		t.Fatalf("应弹出变身确认：%+v", win)
	}
	if !strings.Contains(win.Text, "变身") {
		t.Fatalf("对话应对应变身：%q", win.Text)
	}
	w.NpcWindowReply(id, n.id, win.Seq, BtnYes, "")
	cl.take()
	w.Do(func() {
		e := w.players[id]
		if e.changeBBI != 100821 {
			t.Fatalf("应变身 100821，实际 changeBBI=%d sprite=%d", e.changeBBI, e.sprite)
		}
		if e.sprite != 100821 {
			t.Fatalf("显示形象应为 100821，实际 %d", e.sprite)
		}
	})

	// 已是小猪：再说一次应提示可再来变回
	w.Talk(id, n.id)
	win, ok = find[*proto.NpcWindow](cl.take())
	if !ok || !strings.Contains(win.Text, "变回") {
		t.Fatalf("已变身时应提示可变回：%+v", win)
	}
}

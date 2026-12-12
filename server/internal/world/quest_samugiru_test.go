package world

import (
	"strings"
	"testing"
)

// 萨姆吉尔任务（事件 63）完成后，老爷爷的孙女（poru/girl）的换勾玉。
// 脚本：ENDEV=63 且身上有勾玉才换（一颗一颗换，或五颗一起换）。
func TestSamugiruGirlExchangeAfterDone(t *testing.T) {
	w, db, _ := setup(t)
	girl := findNPC(t, w, "ExChangeMan", "poru/girl")
	c, cl := besideNPC(t, w, db, "samugiru_girl", girl)
	id := int(c.ID)
	exChar(w, id, func(e *entity) { e.char.Level = 50 })
	exChar(w, id, func(e *entity) { e.setEventDone(63) })
	giveItem(w, id, 18538)
	giveItem(w, id, 18539)
	giveItem(w, id, 18540)
	giveItem(w, id, 18541)

	win, _ := exTalk(w, cl, id, girl)
	t.Logf("first window: seq=%d buttons=%d text=%q", win.Seq, win.Buttons, win.Text)
	msgs := exFinish(w, cl, id, girl, win)
	t.Logf("after finish: msgs=%d", len(msgs))
	if exCount(w, id, 18543) < 1 {
		t.Fatalf("ENDEV 63 后应能用勾玉换 18543，实际没有")
	}
	_ = strings.Contains
}

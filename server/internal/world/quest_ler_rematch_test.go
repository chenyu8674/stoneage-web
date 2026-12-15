package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 雷尔任务完成后进主人官邸：7000 传送到 8519，对话为再次挑战。
func TestLerRematchAskAfterDone(t *testing.T) {
	w, db, _ := setup(t)
	n := findNPC(t, w, "NPCEnemy", "sa75/ler/lerpk5.arg")
	h := data.Hometowns[0]
	c := newChar(t, db, "leragain", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	cl.take()
	id := int(c.ID)
	w.Do(func() {
		e := w.players[id]
		e.char.Level = 120
		e.char.Trans = 5
		for _, ev := range []int{4, 81, 174, 116, 111, 115, 175, 176} {
			e.setEventDone(ev)
		}
		w.placeOnFloor(e, n.floor, n.x+1, n.y, 2)
	})
	cl.take()
	w.Talk(id, n.id)
	win, ok := find[*proto.NpcWindow](cl.take())
	if !ok || !strings.Contains(win.Text, "再次挑战魔界的力量") {
		t.Fatalf("任务完成后应问再次挑战：%+v", win)
	}
}

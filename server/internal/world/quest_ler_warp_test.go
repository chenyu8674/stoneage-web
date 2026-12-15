package world

import (
	"testing"

	"sa/server/internal/data"
)

// 雷尔（伊甸乐园主人官邸）同名多层：收齐四精灵力量后应传到 8518 交付，否则 7021 接任务。
func TestQuestWarpLerSpiritPowers(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "lerwarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	hint := "雷尔（伊甸乐园主人官邸）"
	w.Do(func() {
		e := w.players[id]
		e.char.Level = 120
		e.setEventNow(175)
		fl, _, _, _, _, ok := w.questWarpDest(e, hint)
		if !ok || fl != 7021 {
			t.Fatalf("未收齐力量应传到 7021：%d ok=%v", fl, ok)
		}
	})
	for _, it := range []int{20601, 20602, 20603, 20604} {
		giveItem(w, id, it)
	}
	w.Do(func() {
		e := w.players[id]
		fl, _, _, _, _, ok := w.questWarpDest(e, hint)
		if !ok || fl != 8518 {
			t.Fatalf("收齐四精灵力量应传到 8518：%d ok=%v", fl, ok)
		}
	})
	w.Do(func() {
		e := w.players[id]
		e.setEventDone(175)
		e.setEventDone(176)
		fl, _, _, _, _, ok := w.questWarpDest(e, hint)
		if !ok || fl != 8519 {
			t.Fatalf("雷尔任务完成后应传到 8519 再战：%d ok=%v", fl, ok)
		}
	})
}

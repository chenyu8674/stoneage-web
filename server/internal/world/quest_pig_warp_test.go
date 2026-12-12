package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 风城小猪（日志 43，事件 113）：详情应有伊塔，双击可传到伊塔工作室。
func TestQuestWarpWindPigIta(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "pigita", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 100
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventDone(112)
		e.setEventNow(113)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 43 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("风城小猪进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.HasPrefix(s, "伊塔") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("提示应含伊塔：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok || ef.Floor != 60343 {
		t.Fatalf("伊塔应传到 60343（不是同名的 60306/60312）：%+v %v", ef, warpChats(msgs))
	}
	w.Do(func() {
		e := w.players[id]
		if e.floor != 60343 {
			t.Fatalf("实际楼层应为 60343，得到 %d", e.floor)
		}
		if abs(e.x-22) > 2 || abs(e.y-21) > 2 {
			t.Fatalf("应站在伊塔附近，实际 (%d,%d)", e.x, e.y)
		}
	})
}

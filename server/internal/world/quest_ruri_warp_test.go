package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 琉璃洞窟（日志 22，事件 39）：详情应有伊布，双击可传到加鲁卡岛出生点（158,1005）。
func TestQuestWarpRuriIbu(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "ruriibu", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 80
		e.setEventDone(4)
		e.setEventNow(39)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 22 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("琉璃洞窟进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.HasPrefix(s, "伊布") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("提示应含伊布：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok || ef.Floor != 200 {
		t.Fatalf("伊布应传到 200：%+v %v", ef, warpChats(msgs))
	}
	w.Do(func() {
		e := w.players[id]
		if e.floor != 200 {
			t.Fatalf("实际楼层应为 200，得到 %d", e.floor)
		}
		if abs(e.x-158) > 2 || abs(e.y-1005) > 2 {
			t.Fatalf("应站在伊布附近，实际 (%d,%d)", e.x, e.y)
		}
	})
}

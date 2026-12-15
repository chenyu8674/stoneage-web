package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 强恩一族可接：去掉奇喀喀花后，起点应是吉德，不是沙拉。
func TestQuestJaruga14AvailableJide(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "jideavail", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 30
		e.setEventDone(4)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	var got *proto.QuestEntry
	for i := range q.Available {
		if q.Available[i].ID == 14 {
			got = &q.Available[i]
			break
		}
	}
	if got == nil {
		t.Fatalf("应列出强恩一族可接/未满足：%v", q.Available)
	}
	if got.State != "可接" {
		t.Fatalf("无花也应可接吉德：%+v", got)
	}
	if !strings.Contains(got.Hint, "吉德") {
		t.Fatalf("找应是吉德，得到：%s", got.Hint)
	}
	if strings.Contains(got.Hint, "沙拉") {
		t.Fatalf("不应直接跳到沙拉：%s", got.Hint)
	}
}

package world

import (
	"testing"

	"sa/server/internal/proto"
)

// 强恩一族（任务 14）：和强恩说完话、拿到山贼的羽饰（事件 22 做完）时还没完成；把给双亲的信交给吉德（事件 21 做完）才算完成。
func TestQuestJaruga14(t *testing.T) {
	w, db, _ := setup(t)
	c := newChar(t, db, "kiyan", 1000, 47, 82)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	state := func() string {
		t.Helper()
		w.QuestReq(id)
		q, ok := find[*proto.QuestLog](cl.take())
		if !ok {
			t.Fatal("应收到任务日志")
		}
		for _, e := range q.Quests {
			if e.ID == 14 {
				return e.State
			}
		}
		return ""
	}

	// 拿到信、还没交（事件 21 进行中）：强恩一族进行中
	w.Do(func() { w.players[id].setEventNow(21) })
	if st := state(); st != "进行中" {
		t.Fatalf("送信途中应进行中：%q", st)
	}

	// 和强恩说完话、拿到山贼的羽饰（事件 22 做完）：还没把信交到双亲那边，不该完成
	w.Do(func() { w.players[id].setEventDone(22) })
	if st := state(); st != "进行中" {
		t.Fatalf("拿到羽饰时不该完成：%q", st)
	}

	// 把信交给吉德（事件 21 做完）：完成
	w.Do(func() {
		e := w.players[id]
		e.setEventDone(21)
		e.clearEventNow(21)
	})
	if st := state(); st != "已完成" {
		t.Fatalf("送到双亲那边后应已完成：%q", st)
	}
}

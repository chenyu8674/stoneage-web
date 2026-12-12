package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 卡坦的愿望（任务 20）：第一阶段事件 35 做完后不算全部完成；第二阶段（火鸡系换朵拉比斯）用事件 109，
// 进行中显示「卡坦的愿望（二）」，做完 109 才已完成。
func TestQuestKatanStage2(t *testing.T) {
	w, db, _ := setup(t)
	c := newChar(t, db, "katan2", 100, 230, 180)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	state := func() (name, st string) {
		t.Helper()
		w.QuestReq(id)
		q, ok := find[*proto.QuestLog](cl.take())
		if !ok {
			t.Fatal("应收到任务日志")
		}
		for _, e := range q.Quests {
			if e.ID == 20 {
				return e.Name, e.State
			}
		}
		return "", ""
	}
	availStage2 := func() bool {
		t.Helper()
		w.QuestReq(id)
		q, ok := find[*proto.QuestLog](cl.take())
		if !ok {
			t.Fatal("应收到任务日志")
		}
		for _, e := range q.Available {
			// 第二阶段事件 109，可接列表也用日志编号 20
			if e.ID == 20 && strings.Contains(e.Name, "卡坦的愿望") {
				return true
			}
		}
		return false
	}

	// 第一阶段进行中
	w.Do(func() { w.players[id].setEventNow(35) })
	if name, st := state(); name != "卡坦的愿望" || st != "进行中" {
		t.Fatalf("第一阶段应进行中：%q %q", name, st)
	}

	// 第一阶段做完、第二阶段还没接：我的任务里不再显示已完成；可接里应有 109
	w.Do(func() {
		e := w.players[id]
		e.setEventDone(35)
		e.clearEventNow(35)
	})
	if name, st := state(); name != "" || st != "" {
		t.Fatalf("第一阶段做完后不应再以已完成挂在日志：%q %q", name, st)
	}
	if !availStage2() {
		t.Fatal("第一阶段做完后第二阶段应可接（日志 20）")
	}

	// 第二阶段进行中
	w.Do(func() { w.players[id].setEventNow(109) })
	if name, st := state(); name != "卡坦的愿望（二）" || st != "进行中" {
		t.Fatalf("第二阶段应进行中：%q %q", name, st)
	}

	// 第二阶段做完
	w.Do(func() {
		e := w.players[id]
		e.setEventDone(109)
		e.clearEventNow(109)
	})
	if name, st := state(); name != "卡坦的愿望" || st != "已完成" {
		t.Fatalf("第二阶段做完后应已完成：%q %q", name, st)
	}
	if availStage2() {
		t.Fatal("做完后不应再可接第二阶段")
	}
}

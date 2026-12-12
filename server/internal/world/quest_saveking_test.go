package world

import (
	"fmt"
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

func savekingFlags(w *World, id int) (s string) {
	w.Do(func() {
		c := w.players[id].char
		s = fmt.Sprintf("end=%q now=%q", c.EndEvents, c.NowEvents)
	})
	return
}

func findDarkKingEnemy(t *testing.T, w *World) *entity {
	t.Helper()
	var found *entity
	w.Do(func() {
		for _, e := range w.floors[60033] {
			if e.npc != nil && e.npc.Name == "黑暗精灵王" && e.npc.Function == "NPCEnemy" {
				found = e
				return
			}
		}
	})
	if found == nil {
		t.Fatal("找不到 60033 的黑暗精灵王 NPCEnemy（缺少 saveking2pk.template？）")
	}
	return found
}

// 神秘老人任务：带着 NOWEV=84 找幻影之界的黑暗精灵王（ExChangeMan），应能对话并设 ENDEV=84（任务仍进行中）。
func TestSavekingDarkKingTalk(t *testing.T) {
	w, db, _ := setup(t)
	n := findNPC(t, w, "ExChangeMan", "add80/eden1/saveking/saveking2")
	if n.floor != 60034 {
		t.Fatalf("黑暗精灵王应在 60034，实际 %d (%d,%d)", n.floor, n.x, n.y)
	}
	c, cl := besideNPC(t, w, db, "darkkingtalk", n)
	id := int(c.ID)
	exChar(w, id, func(e *entity) { e.setEventNow(84) })

	win, msgs := exTalk(w, cl, id, n)
	if win == nil {
		var chats []string
		for _, m := range msgs {
			if c, ok := m.(*proto.Chat); ok {
				chats = append(chats, c.Text)
			}
		}
		t.Fatalf("NOWEV=84 时应弹出 AcceptMsg，实际无窗口；flags=%s chat=%v msgs=%d", savekingFlags(w, id), chats, len(msgs))
	}
	if !strings.Contains(win.Text, "幻影") && !strings.Contains(win.Text, "结界") {
		t.Fatalf("应是解救对话：%q", win.Text)
	}
	exFinish(w, cl, id, n, win)

	exChar(w, id, func(e *entity) {
		if !e.eventDone(84) {
			t.Fatalf("对话结束后应 ENDEV=84：%s", savekingFlags(w, id))
		}
		got := w.hasItem(e, 19731) || w.hasItem(e, 19732)
		if !got {
			t.Fatalf("应拿到 19731/19732 之一")
		}
	})
	// 回报神秘老人拿 LV2 戒指前，任务仍是进行中
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	state := ""
	for _, e := range q.Quests {
		if e.ID == 34 {
			state = e.State
			break
		}
	}
	if state != "进行中" {
		t.Fatalf("黑暗精灵王后任务应仍进行中，实际 %q flags=%s", state, savekingFlags(w, id))
	}
}

// 神秘老人任务：从神秘老人处拿到 LV2 魔法戒指（19729/19730）并设 ENDEV=80 才算已完成。
func TestSavekingOldManRingCompletes(t *testing.T) {
	w, db, _ := setup(t)
	n := findNPC(t, w, "ExChangeMan", "add80/eden1/saveking/saveking1")
	c, cl := besideNPC(t, w, db, "oldmanring", n)
	id := int(c.ID)
	exChar(w, id, func(e *entity) {
		for _, ev := range []int{71, 72, 82, 83, 84} {
			e.setEventDone(ev)
		}
	})

	win, msgs := exTalk(w, cl, id, n)
	if win == nil {
		t.Fatalf("应弹出感谢并给戒指：flags=%s msgs=%d", savekingFlags(w, id), len(msgs))
	}
	exFinish(w, cl, id, n, win)

	exChar(w, id, func(e *entity) {
		if !e.eventDone(80) {
			t.Fatalf("应 ENDEV=80：%s", savekingFlags(w, id))
		}
		if !(w.hasItem(e, 19729) || w.hasItem(e, 19730)) {
			t.Fatalf("应从老人拿到 19729/19730")
		}
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	state := ""
	for _, e := range q.Quests {
		if e.ID == 34 {
			state = e.State
			break
		}
	}
	if state != "已完成" {
		t.Fatalf("拿到老人戒指后应已完成，实际 %q", state)
	}
}

// 60033 战斗黑暗精灵王：有模板后应能对话开战（askbattlemsg）。
func TestSavekingDarkKingEnemyTalk(t *testing.T) {
	w, db, _ := setup(t)
	n := findDarkKingEnemy(t, w)
	c, cl := besideNPC(t, w, db, "darkkingenemy", n)
	id := int(c.ID)

	exChar(w, id, func(e *entity) {
		for _, ev := range []int{69, 70, 71, 72} {
			e.setEventDone(ev)
		}
		e.setEventNow(84)
		// npcEnemyTalk 要求站在面前一格
		e.x, e.y, e.dir = n.x, n.y+1, 0
	})

	w.Talk(id, n.id)
	msgs := cl.take()
	win, _ := find[*proto.NpcWindow](msgs)
	if win == nil || !strings.Contains(win.Text, "阴魂不散") {
		chat := ""
		for _, m := range msgs {
			if c, ok := m.(*proto.Chat); ok {
				chat += c.Text
			}
		}
		t.Fatalf("应弹出挑战确认：win=%v chat=%q flags=%s", win, chat, savekingFlags(w, id))
	}
}


// 流浪铸造师（日志 35，事件 85）：未拿奇特的石头时应显示还差，并注明来自神秘老人任务。
func TestSavekingSmithMissingStone(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "smithmiss", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	var hit *proto.QuestEntry
	for i := range q.Available {
		if q.Available[i].ID == 35 {
			hit = &q.Available[i]
			break
		}
	}
	if hit == nil {
		t.Fatal("应列出流浪铸造师")
	}
	if hit.State != "未满足" {
		t.Fatalf("没石头时应是未满足：%+v", hit)
	}
	if !strings.Contains(hit.Hint, "奇特的石头") || !strings.Contains(hit.Hint, "神秘老人") {
		t.Fatalf("还差应注明奇特的石头来自神秘老人任务：%q", hit.Hint)
	}
	if !strings.Contains(hit.Hint, "流浪铸造师") {
		t.Fatalf("提示应有流浪铸造师：%q", hit.Hint)
	}

	// 拿到石头后应可接
	giveItem(w, id, 19726)
	w.QuestReq(id)
	q, ok = find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应再次收到任务日志")
	}
	hit = nil
	for i := range q.Available {
		if q.Available[i].ID == 35 {
			hit = &q.Available[i]
			break
		}
	}
	if hit == nil || hit.State != "可接" {
		t.Fatalf("有石头后应可接：%+v", hit)
	}
	if strings.Contains(hit.Hint, "还差") {
		t.Fatalf("可接时不应还差：%q", hit.Hint)
	}
}

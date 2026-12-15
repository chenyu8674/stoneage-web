package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 盐矿任务（日志 36）：详情应有咍罗山的医生（不再重复列哈罗山顶的医生），双击可传到 20105。
func TestQuestWarpSaltDoctor(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "saltdoc", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.setEventDone(81)
		e.setEventNow(87)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 36 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("盐矿任务进行中应有提示")
	}
	if strings.Contains(hint, "哈罗山顶的医生") {
		t.Fatalf("不应再列哈罗山顶的医生：%s", hint)
	}
	if !strings.Contains(hint, "咍罗山的医生") {
		t.Fatalf("提示应有咍罗山的医生：%s", hint)
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	docs := 0
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.Contains(s, "医生") {
			docs++
			if target == "" {
				target = s
			}
		}
	}
	if docs != 1 {
		t.Fatalf("医生传送项应只有一个，实际 %d：%s", docs, hint)
	}
	if target == "" {
		t.Fatalf("找不到医生传送项：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok {
		t.Fatalf("应传到哈罗山顶：%v", warpChats(msgs))
	}
	if ef.Floor != 20105 {
		t.Fatalf("应传到 20105，实际 %d %s", ef.Floor, ef.Name)
	}
}

// 盐矿任务：沙尔特给采盐证（ENDEV=87）后仍进行中；交给盐商比兹（ENDEV=73）才已完成。
func TestSaltQuestCompleteOnHandPermit(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "salthand", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	questState := func() string {
		w.QuestReq(id)
		q, ok := find[*proto.QuestLog](cl.take())
		if !ok {
			t.Fatal("应收到任务日志")
		}
		for _, e := range q.Quests {
			if e.ID == 36 {
				return e.State
			}
		}
		return ""
	}

	// 已拿证、未交岩商
	exChar(w, id, func(e *entity) {
		e.char.Level = 91
		e.setEventDone(81)
		e.setEventDone(86)
		e.setEventDone(87)
		w.addItem(e.inv, w.newItem(w.game.Items[20122]))
	})
	if s := questState(); s != "进行中" {
		t.Fatalf("有采盐证未交时应进行中，实际 %q", s)
	}

	n := findNPC(t, w, "ExChangeMan", "add80/eden2/salt/salt86_02")
	w.Do(func() {
		e := w.players[id]
		w.placeOnFloor(e, n.floor, n.x+1, n.y, 2)
	})
	cl.take()

	win, _ := exTalk(w, cl, id, n)
	if win == nil {
		t.Fatal("应弹出交采盐证对话")
	}
	exFinish(w, cl, id, n, win)

	exChar(w, id, func(e *entity) {
		if !e.eventDone(73) {
			t.Fatalf("交证后应 ENDEV=73：%s", savekingFlags(w, id))
		}
		if w.hasItem(e, 20122) {
			t.Fatal("采盐证应交掉")
		}
	})
	if s := questState(); s != "已完成" {
		t.Fatalf("交给盐商后应已完成，实际 %q", s)
	}
}

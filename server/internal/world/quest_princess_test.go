package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 水城顽皮公主：仅 ENDEV=116（吉德收公主）仍进行中；阿葵丽雅给戒指后 ENDEV=117 才已完成。
func TestPrincessCompleteOnAqua(t *testing.T) {
	w, db, g := setup(t)
	if g.Items[20180] == nil {
		t.Skip("缺少水精灵戒指")
	}
	n := findNPC(t, w, "ExChangeMan", "eden3/princess/aqua")
	c, cl := besideNPC(t, w, db, "aquaend", n)
	id := int(c.ID)

	questState := func() string {
		var state string
		w.Do(func() {
			for _, q := range w.questLog(w.players[id]) {
				if q.ID == 46 {
					state = q.State
				}
			}
		})
		return state
	}

	exChar(w, id, func(e *entity) {
		e.char.Level = 100
		for _, ev := range []int{4, 81, 112, 116, 124} {
			e.setEventDone(ev)
		}
	})
	if s := questState(); !strings.Contains(s, "进行") {
		t.Fatalf("吉德结案后未领戒指应进行中，实际 %q", s)
	}

	win, _ := exTalk(w, cl, id, n)
	if win == nil || (!strings.Contains(win.Text, "戒指") && !strings.Contains(win.Text, "娜丽斯")) {
		t.Fatalf("应出现领戒指对白：%+v", win)
	}
	finishEx(w, cl, id, n, win, 8)

	var done117, hasRing bool
	exChar(w, id, func(e *entity) {
		done117 = e.eventDone(117)
		for _, it := range e.inv {
			if it != nil && it.ID == 20180 {
				hasRing = true
			}
		}
	})
	if !hasRing {
		t.Fatal("应得到水精灵戒指 20180")
	}
	if !done117 {
		t.Fatal("领戒指后应 ENDEV=117")
	}
	if s := questState(); !strings.Contains(s, "完成") {
		t.Fatalf("找阿葵丽雅后应已完成，实际 %q", s)
	}
}

// 水城顽皮公主进行中：详情应有阿葵丽雅，双击传到水精灵洞窟。
func TestQuestWarpPrincessAqua(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "aquawarp", h.Floor, h.X, h.Y)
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
		e.setEventDone(124)
		e.setEventNow(116)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 46 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("顽皮公主进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.HasPrefix(s, "阿葵丽雅") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("提示应含阿葵丽雅：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok || ef.Floor != 60215 {
		t.Fatalf("阿葵丽雅应传到 60215：%+v %v", ef, warpChats(msgs))
	}
	w.Do(func() {
		e := w.players[id]
		if abs(e.x-13) > 2 || abs(e.y-11) > 2 {
			t.Fatalf("应站在阿葵丽雅附近，实际 (%d,%d)", e.x, e.y)
		}
	})
}

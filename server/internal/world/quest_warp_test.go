package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 双击详情里的一个目标：可接、未满足、进行中、已完成，传到指定的那一个 NPC 旁边。
// 整段用「、」接起来的提示不算，客户端编的地点不算。战斗中不传。
func TestQuestWarp(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "warper", h.Floor, h.X, h.Y)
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
	pick := func(list []proto.QuestEntry, state string) string {
		for _, e := range list {
			if e.State == state && strings.Contains(e.Hint, "（") {
				return e.Hint
			}
		}
		return ""
	}
	can, unmet := pick(q.Available, "可接"), pick(q.Available, "未满足")
	for _, e := range q.Available {
		if e.Name == "成人礼" && strings.Contains(e.Hint, "仪式的审判") {
			can = e.Hint
			break
		}
	}
	if can == "" && unmet == "" {
		t.Fatal("应有带地点的可接或未满足任务")
	}

	warpAndCheck := func(hint string) {
		t.Helper()
		w.QuestWarp(id, hint)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok {
			t.Fatalf("传送 %q 应换地图，聊天：%v", hint, warpChats(msgs))
		}
		label := ""
		for _, m := range msgs {
			if cm, ok := m.(*proto.ChatMsg); ok && strings.Contains(cm.Text, "传送到") {
				label = cm.Text
			}
		}
		part := strings.TrimSuffix(strings.TrimPrefix(label, "传送到 "), " 身边。")
		if part == "" || part == label {
			t.Fatalf("应提示传到谁身边：%q", label)
		}
		name, floorName := part, ""
		if i := strings.LastIndex(part, "（"); i >= 0 && strings.HasSuffix(part, "）") {
			name = part[:i]
			floorName = strings.TrimSuffix(part[i+len("（"):], "）")
		}
		if floorName != "" && ef.Name != floorName {
			t.Fatalf("应在 %s，实际 %s（%s）", floorName, ef.Name, part)
		}
		if part != strings.TrimSpace(hint) {
			t.Fatalf("应传到指定目标 %q，实际 %q", hint, part)
		}
		w.Do(func() {
			e := w.players[id]
			if e == nil || e.floor != ef.Floor || e.x != ef.X || e.y != ef.Y {
				t.Fatalf("人应在 EnterFloor 的位置")
			}
			near := false
			for _, n := range w.floors[e.floor] {
				if n.kind == "npc" && n.name == name && max(abs(n.x-e.x), abs(n.y-e.y)) <= 6 {
					near = true
				}
			}
			if !near {
				t.Errorf("没有站在 %s 附近，人在 %s (%d,%d)", name, ef.Name, e.x, e.y)
			}
		})
	}
	if can != "" {
		warpAndCheck(questTarget(can, false))
		if strings.Contains(can, "、") {
			warpAndCheck(questTarget(can, true))
		}
	}
	if unmet != "" && unmet != can {
		warpAndCheck(questTarget(unmet, false))
	}

	var floor, x, y int
	w.Do(func() {
		e := w.players[id]
		floor, x, y = e.floor, e.x, e.y
	})
	if strings.Contains(can, "、") {
		w.QuestWarp(id, can)
		if _, ok := find[*proto.EnterFloor](cl.take()); ok {
			t.Fatal("整段提示不该直接传送")
		}
	}
	w.QuestWarp(id, "不存在的人（不存在的楼）")
	if _, ok := find[*proto.EnterFloor](cl.take()); ok {
		t.Fatal("不在任务列表里的地点不该传送")
	}
	w.Do(func() {
		e := w.players[id]
		if e.floor != floor || e.x != x || e.y != y {
			t.Fatalf("编造的地点把人传走了：%d (%d,%d)", e.floor, e.x, e.y)
		}
	})

	if can != "" {
		w.Do(func() { w.players[id].fight = &fight{} })
		w.QuestWarp(id, can)
		msgs := cl.take()
		if _, ok := find[*proto.EnterFloor](msgs); ok {
			t.Fatal("战斗中不该传送")
		}
		if !hasChat(msgs, "战斗中不能传送") {
			t.Fatalf("战斗中应提示不能传送：%v", warpChats(msgs))
		}
		w.Do(func() { w.players[id].fight = nil })
	}

	w.Do(func() { w.players[id].setEventNow(7) })
	w.QuestReq(id)
	q, ok = find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("改旗标后应重送任务日志")
	}
	mine := ""
	for _, e := range q.Quests {
		if e.ID == 7 && strings.Contains(e.State, "进行") && strings.Contains(e.Hint, "（") {
			mine = e.Hint
		}
	}
	if mine == "" {
		t.Fatal("事件 7 进行中应有地点提示")
	}
	warpAndCheck(questTarget(mine, false))
	if strings.Contains(mine, "、") {
		warpAndCheck(questTarget(mine, true))
	}

	w.Do(func() {
		e := w.players[id]
		e.setEventDone(8)
		e.clearEventNow(7)
	})
	w.QuestReq(id)
	q, ok = find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("完成后应重送任务日志")
	}
	done := ""
	for _, e := range q.Quests {
		if e.ID == 7 && (strings.Contains(e.State, "完成") || strings.Contains(e.State, "结束")) && e.Hint != "" {
			done = e.Hint
		}
	}
	if done == "" {
		t.Fatal("事件 7 完成后应有提示")
	}
	warpAndCheck(questTarget(done, false))
}

func questTarget(hint string, last bool) string {
	who, _, _ := strings.Cut(hint, "　还差：")
	var parts []string
	for _, seg := range strings.Split(who, "、") {
		if s := strings.TrimSpace(seg); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return strings.TrimSpace(hint)
	}
	if last {
		return parts[len(parts)-1]
	}
	return parts[0]
}

func warpChats(msgs []proto.Message) []string {
	var s []string
	for _, m := range msgs {
		if c, ok := m.(*proto.ChatMsg); ok {
			s = append(s, c.Text)
		}
	}
	return s
}

func hasChat(msgs []proto.Message, part string) bool {
	for _, text := range warpChats(msgs) {
		if strings.Contains(text, part) {
			return true
		}
	}
	return false
}

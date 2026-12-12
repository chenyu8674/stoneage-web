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

// 塔姆塔姆村药草：详情里应有咍罗山的医生，双击可传到他身边。
func TestQuestWarpTamtamHerbDoctor(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "herbwarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.setEventNow(1)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 1 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("塔姆塔姆村药草进行中应有提示")
	}
	if !strings.Contains(hint, "咍罗山的医生") {
		t.Fatalf("提示应包含咍罗山的医生：%s", hint)
	}
	target := ""
	who, _, _ := strings.Cut(hint, "　还差：")
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.Contains(s, "咍罗山的医生") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("找不到医生目标：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok {
		t.Fatalf("传送到医生应换地图：%v", warpChats(msgs))
	}
	if ef.Floor != 20105 {
		t.Fatalf("应传到 20105，实际 %d %s", ef.Floor, ef.Name)
	}
}

// 梦德洞窟（日志 8，事件 9/10/11）：除村姑外还应有卡坦的年轻人、盗贼、梦德（族长）可传送。
func TestQuestWarpMondeCave(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "mondewarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.setEventNow(9)
		e.setEventNow(10)
		e.setEventNow(11)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 8 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("梦德洞窟进行中应有提示")
	}
	for _, name := range []string{"村姑", "卡坦的年轻人", "盗贼", "梦德（族长）"} {
		if !strings.Contains(hint, name) {
			t.Fatalf("提示应包含 %s：%s", name, hint)
		}
	}
	if strings.Count(hint, "村姑（") < 2 {
		t.Fatalf("应同时有柯尔克与霍特尔两位村姑：%s", hint)
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	for _, want := range []struct {
		name  string
		floor int
	}{
		{"盗贼", 100},
		{"梦德（族长）", 11107},
	} {
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.Contains(s, want.name) {
				target = s
				break
			}
		}
		if target == "" {
			t.Fatalf("找不到目标 %s：%s", want.name, hint)
		}
		w.QuestWarp(id, target)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok {
			t.Fatalf("传送到 %s 应换地图：%v", want.name, warpChats(msgs))
		}
		if ef.Floor != want.floor {
			t.Fatalf("%s 应传到 %d，实际 %d %s", want.name, want.floor, ef.Floor, ef.Name)
		}
	}
}

// 梦德洞窟：只交一块守护石（ENDEV=11）不算完成；两石都交还后找柯尔克村姑拿黄色大首饰（ENDEV=9）才算完成。
func TestMondeCaveQuestLogState(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "mondestate", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	find8 := func() (state, hint string, ok bool) {
		w.QuestReq(id)
		q, found := find[*proto.QuestLog](cl.take())
		if !found {
			return "", "", false
		}
		for _, e := range q.Quests {
			if e.ID == 8 {
				return e.State, e.Hint, true
			}
		}
		return "", "", false
	}

	w.Do(func() {
		e := w.players[id]
		e.setEventNow(9)
		e.setEventNow(10)
		e.setEventNow(11)
	})
	st, _, ok := find8()
	if !ok || !strings.Contains(st, "进行") {
		t.Fatalf("接任后应进行中：%q ok=%v", st, ok)
	}

	// 只交卡坦那块（ENDEV=11）：仍应进行中
	w.Do(func() {
		e := w.players[id]
		e.setEventDone(11)
		e.clearEventNow(11)
	})
	st, _, ok = find8()
	if !ok || strings.Contains(st, "完成") {
		t.Fatalf("只交一块石不应完成：%q ok=%v", st, ok)
	}

	// 两石都交还（ENDEV=10/11/12），还没领首饰：仍进行中，提示应能传到柯尔克村姑
	w.Do(func() {
		e := w.players[id]
		e.setEventDone(10)
		e.setEventDone(12)
		e.clearEventNow(9)
		e.clearEventNow(10)
	})
	st, hint, ok := find8()
	if !ok || strings.Contains(st, "完成") {
		t.Fatalf("两石交完未领首饰不应完成：%q ok=%v", st, ok)
	}
	if !strings.Contains(hint, "村姑") {
		t.Fatalf("领首饰前提示应有村姑：%s", hint)
	}

	// 柯尔克村姑给黄色大首饰：ENDEV=9
	w.Do(func() {
		e := w.players[id]
		e.setEventDone(9)
	})
	st, _, ok = find8()
	if !ok || !strings.Contains(st, "完成") {
		t.Fatalf("拿到黄色大首饰后应完成：%q ok=%v", st, ok)
	}
}

// 老人萨顿的请求（事件 13）：详情里应有三个盗贼 NPC，双击均可传到对应楼层。
func TestQuestWarpSuttonThieves(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "suttonwarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.setEventNow(13)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 9 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("老人萨顿的请求进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	want := []struct {
		name  string
		floor int
	}{
		{"怪力的小阵", 10701},
		{"铁壁的小守", 10703},
		{"疾风的咪雅", 10705},
	}
	for _, tc := range want {
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.Contains(s, tc.name) {
				target = s
				break
			}
		}
		if target == "" {
			t.Fatalf("提示缺少 %s：%s", tc.name, hint)
		}
		w.QuestWarp(id, target)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok {
			t.Fatalf("传送到 %s 应换地图：%v", tc.name, warpChats(msgs))
		}
		if ef.Floor != tc.floor {
			t.Fatalf("%s 应传到 %d，实际 %d %s", tc.name, tc.floor, ef.Floor, ef.Name)
		}
	}
}

// 伐木任务（日志 13，事件 18/19）：详情里应有看守用水的科巴尔特，双击可传到 20507。
func TestQuestWarpLumberWaterKeeper(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "lumberwarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.setEventNow(19)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 13 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("伐木任务进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.Contains(s, "看守用水的科巴尔特") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("提示缺少看守用水的科巴尔特：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok {
		t.Fatalf("传送到看守用水的科巴尔特应换地图：%v", warpChats(msgs))
	}
	if ef.Floor != 20507 {
		t.Fatalf("应传到 20507，实际 %d %s", ef.Floor, ef.Name)
	}
}

// 伐木任务（日志 13，事件 18/19）：各阶段（NOWEV=18、NOWEV=19、ENDEV=19、ENDEV=18）始终显示造斧专家哈恩，双击可传到 20508。
func TestQuestWarpLumberHahn(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "lumberhahn", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	check := func(stage string) {
		t.Helper()
		w.QuestReq(id)
		q, ok := find[*proto.QuestLog](cl.take())
		if !ok {
			t.Fatalf("%s：应收到任务日志", stage)
		}
		hint := ""
		for _, e := range q.Quests {
			if e.ID == 13 && e.Hint != "" {
				hint = e.Hint
				break
			}
		}
		if hint == "" {
			t.Fatalf("%s：伐木任务应有提示", stage)
		}
		who, _, _ := strings.Cut(hint, "　还差：")
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.Contains(s, "造斧专家哈恩") {
				target = s
				break
			}
		}
		if target == "" {
			t.Fatalf("%s：提示缺少造斧专家哈恩：%s", stage, hint)
		}
		w.QuestWarp(id, target)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok {
			t.Fatalf("%s：传送到造斧专家哈恩应换地图：%v", stage, warpChats(msgs))
		}
		if ef.Floor != 20508 {
			t.Fatalf("%s：应传到 20508，实际 %d %s", stage, ef.Floor, ef.Name)
		}
	}

	w.Do(func() { w.players[id].setEventNow(18) })
	check("NOWEV=18")

	w.Do(func() { w.players[id].setEventNow(19) })
	check("NOWEV=19")

	w.Do(func() {
		e := w.players[id]
		e.clearEventNow(19)
		e.setEventDone(19)
	})
	check("ENDEV=19")

	w.Do(func() {
		e := w.players[id]
		e.clearEventNow(18)
		e.setEventDone(18)
	})
	check("ENDEV=18")
}

// 四宝玉之谜（日志 26，事件 45）：详情里应有四种宝珠怪的遇敌区域，双击各传到区域里（每种一个楼层）。
func TestQuestWarpFourGems(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "gemwarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.setEventNow(45)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 26 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("四宝玉之谜进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	want := []struct {
		name  string
		floor int
	}{
		{"宝珠地", 100},
		{"宝珠水", 200},
		{"宝珠火", 300},
		{"宝珠风", 400},
	}
	for _, tc := range want {
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.HasPrefix(s, tc.name+"（") {
				target = s
				break
			}
		}
		if target == "" {
			t.Fatalf("提示缺少 %s：%s", tc.name, hint)
		}
		w.QuestWarp(id, target)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok {
			t.Fatalf("传送到 %s 应换地图：%v", tc.name, warpChats(msgs))
		}
		if ef.Floor != tc.floor {
			t.Fatalf("%s 应传到 %d，实际 %d %s", tc.name, tc.floor, ef.Floor, ef.Name)
		}
		w.Do(func() {
			e := w.players[id]
			if e.floor != ef.Floor || e.x != ef.X || e.y != ef.Y {
				t.Fatalf("人应在 EnterFloor 的位置")
			}
			in := false
			for _, z := range w.encounterZones(tc.name) {
				if z.Floor == tc.floor && e.x >= z.X1 && e.x <= z.X2 && e.y >= z.Y1 && e.y <= z.Y2 {
					in = true
				}
			}
			if !in {
				t.Errorf("%s 应站在遇敌区域里，实际 (%d,%d)", tc.name, e.x, e.y)
			}
		})
	}
}

// 金飞任务（日志 32，事件 81）：详情里应有布兰恩002，双击传到波拉山谷（同名楼层取较小的 5580）。
func TestQuestWarpBrann002(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "brannwarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		w.players[id].setEventNow(81)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 32 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("金飞任务进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.Contains(s, "布兰恩002") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("提示缺少布兰恩002：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok {
		t.Fatalf("传送到布兰恩002应换地图：%v", warpChats(msgs))
	}
	if ef.Floor != 5580 {
		t.Fatalf("布兰恩002应传到 5580，实际 %d %s", ef.Floor, ef.Name)
	}
}

// 黄金羚羊之谜（日志 18，事件 30/54/29）：详情里应有达那的长老、福尔德的长老，双击可传送。
func TestQuestWarpAntelopeElders(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "antelopewarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		w.players[id].setEventNow(54)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 18 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("黄金羚羊之谜进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	want := []struct {
		name  string
		floor int
	}{
		{"达那的长老", 5106},
		{"福尔德的长老", 5005},
	}
	for _, tc := range want {
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.Contains(s, tc.name) {
				target = s
				break
			}
		}
		if target == "" {
			t.Fatalf("提示缺少 %s：%s", tc.name, hint)
		}
		w.QuestWarp(id, target)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok {
			t.Fatalf("传送到 %s 应换地图：%v", tc.name, warpChats(msgs))
		}
		if ef.Floor != tc.floor {
			t.Fatalf("%s 应传到 %d，实际 %d %s", tc.name, tc.floor, ef.Floor, ef.Name)
		}
	}
}


// 神秘老人任务（日志 34，事件 84）：详情应有找宠物的小孩、奇特的石头、１层石柱，双击传到固定坐标。
func TestQuestWarpMysteriousOldMan(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "savekingwarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.setEventNow(84)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 34 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("神秘老人任务进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	want := []struct {
		name  string
		floor int
	}{
		{"找宠物的小孩", 7000},
		{"奇特的石头", 60016},
		{"石柱", 60011},
		{"神秘老人", 7000},
	}
	for _, tc := range want {
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.Contains(s, tc.name) {
				target = s
				break
			}
		}
		if target == "" {
			t.Fatalf("提示缺少 %s：%s", tc.name, hint)
		}
		w.QuestWarp(id, target)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok {
			t.Fatalf("传送到 %s 应换地图：%v", tc.name, warpChats(msgs))
		}
		if ef.Floor != tc.floor {
			t.Fatalf("%s 应传到 %d，实际 %d %s", tc.name, tc.floor, ef.Floor, ef.Name)
		}
	}
}

// 水怪任务（日志 37，事件 88/89）：详情应有副园长巴克，双击可传到伊甸动物园 7001。
func TestQuestWarpKrakenBuck(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "krakenbuck", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.setEventDone(81)
		e.setEventNow(88)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 37 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("水怪任务进行中应有提示")
	}
	if !strings.Contains(hint, "副园长巴克") {
		t.Fatalf("提示应有副园长巴克：%s", hint)
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.Contains(s, "副园长巴克") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("找不到巴克传送项：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok {
		t.Fatalf("应传到副园长巴克：%v", warpChats(msgs))
	}
	if ef.Floor != 7001 {
		t.Fatalf("应传到 7001，实际 %d %s", ef.Floor, ef.Name)
	}
}

// 小小战士大大志向（日志 39）：详情应有伊吉欧，双击可传到伊甸园 7000。
func TestQuestWarpFightEigior(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "fighteigior", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 110
		e.setEventDone(81)
		e.setEventNow(99)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 39 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("小小战士任务进行中应有提示")
	}
	if !strings.Contains(hint, "伊吉欧") {
		t.Fatalf("提示应有伊吉欧：%s", hint)
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.Contains(s, "伊吉欧") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("找不到伊吉欧传送项：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok {
		t.Fatalf("应传到伊吉欧：%v", warpChats(msgs))
	}
	if ef.Floor != 7000 {
		t.Fatalf("应传到 7000，实际 %d %s", ef.Floor, ef.Name)
	}
}

// 席思：add80/eden2/sin 需有 NPCEnemy 模板，NOWEV=101 时应弹出要不要打。
func TestFightXisiEnemyTemplate(t *testing.T) {
	w, db, _ := setup(t)
	n := findNPC(t, w, "NPCEnemy", "add80/eden2/sin.arg")
	if n == nil {
		t.Fatal("应能加载席思 NPCEnemy（缺少 sin.template？）")
	}
	if n.floor != 7135 {
		t.Fatalf("席思应在 7135，实际 %d", n.floor)
	}
	c, cl := besideNPC(t, w, db, "xisitalk", n)
	id := int(c.ID)
	exChar(w, id, func(e *entity) {
		e.char.Level = 100
		e.setEventNow(101)
	})
	w.Talk(id, n.id)
	win, ok := find[*proto.NpcWindow](cl.take())
	if !ok {
		t.Fatal("对话应问要不要打席思")
	}
	if !strings.Contains(win.Text, "英嘉") && !strings.Contains(win.Text, "通过") {
		t.Fatalf("askbattlemsg 不对：%q", win.Text)
	}
}

// 伊吉欧：有尼斯特产 + 100 级古瓜 + ENDEV/NOWEV=100 时应弹出第二场对决（开 NOWEV=101）。
func TestFightEigiorAdvance101(t *testing.T) {
	w, db, g := setup(t)
	if g.Items[20167] == nil {
		t.Skip("没有尼斯特产 20167")
	}
	n := findNPC(t, w, "ExChangeMan", "add80/eden2/fight/fight-eigior")
	grown := enemyOfTemp(t, g, 914)
	c, cl := besideNPC(t, w, db, "eigior101", n)
	id := int(c.ID)
	givePet(t, w, id, grown, 1)
	giveItem(w, id, 20167)
	exChar(w, id, func(e *entity) {
		e.char.Level = 100 // 原 LV>100 会卡 100 级，已改为 LV>90
		e.setEventDone(100)
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.TempNo == 914 {
				pet.EventPet = true
			}
		}
	})
	win, _ := exTalk(w, cl, id, n)
	if win == nil {
		t.Fatal("应弹出伊吉欧第二场对决")
	}
	if strings.Contains(win.Text, "回去多练练") {
		t.Fatalf("有特产时不应被「回去多练练」抢走：%q", win.Text)
	}
	finishEx(w, cl, id, n, win, 12)
	exChar(w, id, func(e *entity) {
		if !e.eventNow(101) {
			t.Fatalf("对决后应 NOWEV=101：%s", savekingFlags(w, id))
		}
	})
}

// 席巴恩：有 NOWEV=101 与任务宠古瓜（EVPET 914）时应问要不要见英嘉（传去席思）。
func TestFightSeibanWarp(t *testing.T) {
	w, db, g := setup(t)
	n := findNPC(t, w, "WarpMan", "add80/eden2/fight/fight-seiban")
	if n == nil || n.floor != 7134 {
		t.Fatalf("席巴恩应在 7134：%+v", n)
	}
	grown := enemyOfTemp(t, g, 914)
	c, cl := besideNPC(t, w, db, "seiban", n)
	id := int(c.ID)
	givePet(t, w, id, grown, 1)
	exChar(w, id, func(e *entity) {
		e.char.Level = 110
		e.setEventNow(101)
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.TempNo == 914 {
				pet.EventPet = true // 姆罗伊 REQUEST 给的是任务宠
			}
		}
	})
	w.Talk(id, n.id)
	win, ok := find[*proto.NpcWindow](cl.take())
	if !ok || win.Buttons != BtnYesNo {
		t.Fatalf("有 NOWEV=101 与任务宠时应弹出进见英嘉确认：%+v", win)
	}
	if !strings.Contains(win.Text, "英嘉") {
		t.Fatalf("对话不对：%q", win.Text)
	}
}

// 雅修：玛丽娜丝便利商店 2009 (18,44) 卖尼斯特产 20167（十万石币）。
func TestFightYaxiuNPC(t *testing.T) {
	w, db, g := setup(t)
	if g.Items[20167] == nil {
		t.Skip("没有尼斯特产 20167")
	}
	n := findNPC(t, w, "ExChangeMan", "add80/eden2/fight/fight-yaxiu")
	if n == nil || n.floor != 2009 {
		t.Fatalf("雅修应在 2009：%+v", n)
	}
	grown := enemyOfTemp(t, g, 914)
	c, cl := besideNPC(t, w, db, "yaxiutalk", n)
	id := int(c.ID)
	givePet(t, w, id, grown, 1)
	exChar(w, id, func(e *entity) {
		e.char.Level = 110
		e.char.Gold = 200000
		e.setEventDone(100)
		// givePet 不是任务宠，条件也认 PET>0-914
	})
	win, _ := exTalk(w, cl, id, n)
	if win == nil {
		t.Fatal("应弹出雅修卖特产对话")
	}
	finishEx(w, cl, id, n, win, 8)
	exChar(w, id, func(e *entity) {
		if !w.hasItem(e, 20167) {
			t.Fatal("应买到尼斯特产 20167")
		}
		if e.char.Gold > 100000 {
			t.Fatalf("应扣十万石币，剩余 %d", e.char.Gold)
		}
	})
}

// 欧司马：师傅的房间 3008 应有 ExChangeMan，带 NOWEV=99 与古瓜时可交宠训练。
func TestFightOsmaNPC(t *testing.T) {
	w, db, g := setup(t)
	n := findNPC(t, w, "ExChangeMan", "add80/eden2/fight/fight-osma")
	if n == nil || n.floor != 3008 {
		t.Fatalf("欧司马应在 3008：%+v", n)
	}
	if n.x != 24 || n.y != 14 {
		t.Fatalf("欧司马坐标应为 (24,14)，实际 (%d,%d)", n.x, n.y)
	}
	baby := enemyOfTemp(t, g, 913)
	c, cl := besideNPC(t, w, db, "osmatalk", n)
	id := int(c.ID)
	givePet(t, w, id, baby, 1)
	exChar(w, id, func(e *entity) {
		e.char.Level = 110
		e.setEventDone(81)
		e.setEventNow(99)
	})
	win, _ := exTalk(w, cl, id, n)
	if win == nil {
		t.Fatal("应弹出欧司马对话")
	}
	finishEx(w, cl, id, n, win, 12)
	exChar(w, id, func(e *entity) {
		if !e.eventDone(99) {
			t.Fatalf("交古瓜后应 ENDEV=99：%s", savekingFlags(w, id))
		}
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.TempNo == 913 {
				t.Fatal("古瓜应交交出")
			}
		}
	})
}

// 小小战士大大志向（日志 39）：详情应有欧司马，双击可传到加加师傅的房间 3008 (24,14)。
func TestQuestWarpFightOsma(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "fightosma", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 110
		e.setEventDone(81)
		e.setEventNow(99)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 39 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("小小战士任务进行中应有提示")
	}
	if !strings.Contains(hint, "欧司马") {
		t.Fatalf("提示应有欧司马：%s", hint)
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.Contains(s, "欧司马") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("找不到欧司马传送项：%s", hint)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok {
		t.Fatalf("应传到欧司马：%v", warpChats(msgs))
	}
	if ef.Floor != 3008 {
		t.Fatalf("应传到 3008，实际 %d %s", ef.Floor, ef.Name)
	}
}

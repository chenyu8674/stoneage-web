package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 火神祭（日志 40，事件 110）：详情应有祭司拉法特与四种火山肉遇敌区，双击可传送。
func TestQuestWarpFireFestival(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "firewarp", h.Floor, h.X, h.Y)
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
		e.setEventNow(110)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 40 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("火神祭进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	if !strings.Contains(who, "祭司拉法特") {
		t.Fatalf("提示应含祭司拉法特：%s", hint)
	}

	// 先传祭司拉法特
	target := ""
	for _, seg := range strings.Split(who, "、") {
		s := strings.TrimSpace(seg)
		if strings.HasPrefix(s, "祭司拉法特") {
			target = s
			break
		}
	}
	if target == "" {
		t.Fatalf("找不到祭司拉法特目标：%s", who)
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok || ef.Floor != 7302 {
		t.Fatalf("祭司拉法特应传到 7302：%+v %v", ef, warpChats(msgs))
	}
	w.Do(func() {
		e := w.players[id]
		if abs(e.x-22) > 2 || abs(e.y-21) > 2 {
			t.Fatalf("应站在拉法特附近，实际 (%d,%d)", e.x, e.y)
		}
	})

	want := []struct {
		name  string
		floor int
	}{
		{"火山拉斯基", 60338},
		{"火山瑞德宝", 60339},
		{"火山耶普鲁", 60340},
		{"火山贝洛波波", 60341},
	}
	for _, tc := range want {
		target = ""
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
		msgs = cl.take()
		ef, ok = find[*proto.EnterFloor](msgs)
		if !ok {
			t.Fatalf("传送到 %s 应换地图：%v", tc.name, warpChats(msgs))
		}
		if ef.Floor != tc.floor {
			t.Fatalf("%s 应传到 %d，实际 %d %s", tc.name, tc.floor, ef.Floor, ef.Name)
		}
		w.Do(func() {
			e := w.players[id]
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

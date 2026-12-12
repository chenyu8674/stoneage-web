package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 火城黑虎（日志 42，事件 112）：详情应有四种咒语片段遇敌区，双击可传送。
func TestQuestWarpBlackTigerFragments(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "tigerwarp", h.Floor, h.X, h.Y)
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
		e.setEventNow(112)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 42 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("火城黑虎进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")

	want := []struct {
		name  string
		floor int
	}{
		{"神圣毛宝", 60308},
		{"神圣戈登尔顿", 60309},
		{"神圣加耶布斯", 60310},
		{"神圣斑尼迪克", 60311},
	}
	for _, tc := range want {
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.HasPrefix(s, tc.name+"（") || s == tc.name {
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

package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 贪婪的林务局长（日志 45，事件 115）：详情应有布鲁斯壮、柯比罗尔，双击传到战斗地图。
func TestQuestWarpLumberjackBoss(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "ljwarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 100
		for _, ev := range []int{4, 81, 112, 113, 114} {
			e.setEventDone(ev)
		}
		e.setEventNow(115)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 45 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("贪婪的林务局长进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")

	want := []struct {
		name  string
		floor int
		x, y  int
	}{
		{"布鲁斯壮", 7454, 10, 8},
		{"柯比罗尔", 7024, 16, 3},
	}
	for _, tc := range want {
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.HasPrefix(s, tc.name) {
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
		if !ok || ef.Floor != tc.floor {
			t.Fatalf("%s 应传到 %d：%+v %v", tc.name, tc.floor, ef, warpChats(msgs))
		}
		w.Do(func() {
			e := w.players[id]
			if e.floor != tc.floor {
				t.Fatalf("%s 实际楼层应为 %d，得到 %d", tc.name, tc.floor, e.floor)
			}
			if abs(e.x-tc.x) > 2 || abs(e.y-tc.y) > 2 {
				t.Fatalf("%s 应站在附近，实际 (%d,%d)", tc.name, e.x, e.y)
			}
		})
	}
}

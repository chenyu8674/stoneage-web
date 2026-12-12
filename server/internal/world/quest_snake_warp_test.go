package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 三墀蛇王（日志 76，事件 165）：提示顺序为蛇王、邦恩达鲁、帖尼姆、采石所管理人、族长帕鲁；双击可传送。
func TestQuestWarpSnakeAgreements(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "snakewarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 100
		e.setEventDone(4)
		e.setEventNow(165)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 76 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("三墀蛇王进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	parts := strings.Split(who, "、")
	if len(parts) < 2 || !strings.HasPrefix(strings.TrimSpace(parts[1]), "族长邦恩达鲁") {
		t.Fatalf("邦恩达鲁应排第二：%s", hint)
	}

	want := []struct {
		name  string
		floor int
		x, y  int
	}{
		{"族长邦恩达鲁", 31003, 13, 5},
		{"帖尼姆", 31805, 19, 21},
		{"采石所管理人", 31902, 9, 7},
		{"族长帕鲁", 31103, 18, 10},
	}
	for _, tc := range want {
		target := ""
		for _, seg := range parts {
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

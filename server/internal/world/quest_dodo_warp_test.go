package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 拯救布洛多多（日志 47，事件 125）：详情应有布洛乌乌等，双击可传送。
func TestQuestWarpDodoWuWu(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "dodowarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 130
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventNow(125)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 47 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("拯救布洛多多进行中应有提示")
	}
	who, _, _ := strings.Cut(hint, "　还差：")

	wantNPC := []struct {
		match string
		floor int
		x, y  int
	}{
		{"布洛乌乌", 60072, 69, 72},
		{"布洛沙达", 60072, 44, 48},
		{"地城老人", 7107, 12, 17},
		{"阿谷拔（萨伊洛山洞第四层）", 60066, 52, 49},
		{"阿谷拔（萨伊洛山顶）", 60068, 14, 21},
	}
	for _, tc := range wantNPC {
		target := ""
		for _, seg := range strings.Split(who, "、") {
			s := strings.TrimSpace(seg)
			if strings.HasPrefix(s, tc.match) || s == tc.match {
				target = s
				break
			}
		}
		if target == "" {
			t.Fatalf("提示应含 %s：%s", tc.match, hint)
		}
		w.QuestWarp(id, target)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok || ef.Floor != tc.floor {
			t.Fatalf("%s 应传到 %d：%+v %v", tc.match, tc.floor, ef, warpChats(msgs))
		}
		w.Do(func() {
			e := w.players[id]
			if abs(e.x-tc.x) > 2 || abs(e.y-tc.y) > 2 {
				t.Fatalf("%s 应站在 (%d,%d) 附近，实际 (%d,%d)", tc.match, tc.x, tc.y, e.x, e.y)
			}
		})
	}
}

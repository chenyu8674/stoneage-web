package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 三墀蛇王：接取后应出现在「我的任务」进行中（日志 76）。
func TestQuestSnakeAcceptShowsInLog(t *testing.T) {
	w, db, _ := setup(t)
	n := findNPC(t, w, "ExChangeMan", "add80/sa70/snake/snake_1")
	if n == nil {
		t.Fatal("应能加载三墀蛇王")
	}
	c, cl := besideNPC(t, w, db, "snakeaccept", n)
	id := int(c.ID)
	exChar(w, id, func(e *entity) {
		e.char.Level = 100
		e.setEventDone(4)
	})

	win, _ := exTalk(w, cl, id, n)
	if win == nil {
		t.Fatal("应弹出接取窗口")
	}
	finishEx(w, cl, id, n, win, 8)

	var now, done bool
	exChar(w, id, func(e *entity) {
		now = e.eventNow(165)
		done = e.eventDone(165)
	})
	if !now {
		t.Fatal("接取后应 NOWEV=165")
	}
	if done {
		t.Fatal("接取后不应立刻 ENDEV=165")
	}

	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("接取后应收到任务日志")
	}
	found := false
	for _, e := range q.Quests {
		if e.ID == 76 {
			found = true
			if !strings.Contains(e.State, "进行") {
				t.Fatalf("应显示进行中，实际 %q", e.State)
			}
			if e.Hint == "" {
				t.Fatal("进行中应有传送提示")
			}
			break
		}
	}
	if !found {
		names := make([]string, 0, len(q.Quests))
		for _, e := range q.Quests {
			names = append(names, e.Name+"/"+e.State)
		}
		t.Fatalf("接取后任务列表应有日志 76，实际：%v", names)
	}
}

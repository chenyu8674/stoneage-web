package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 任务日志（jobdaily.txt）：上线时送；旗标改了（GM /event、任务交换）就重送；条件照 NOWEV / ENDEV 与 "!=" 判断；
// 带相关 NPC 的提示。
func TestQuestLog(t *testing.T) {
	w, db, g := setup(t)
	if len(g.Quests) < 100 {
		t.Fatalf("jobdaily.txt 应有上百行，读到 %d", len(g.Quests))
	}
	w.GMs = map[string]bool{"quester": true}
	c := newChar(t, db, "quester", 1000, 47, 82)
	cl := &gmClient{account: "quester"}
	w.Enter(c, cl)
	w.Do(func() {})
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("上线应收到任务日志")
	}
	if len(q.Quests) != 0 {
		t.Fatalf("新角色不该有任务：%v", q.Quests)
	}
	has := func(list []proto.QuestEntry, id int, state string) *proto.QuestEntry {
		for i := range list {
			if list[i].ID == id && list[i].State == state {
				return &list[i]
			}
		}
		return nil
	}
	// 事件 7 进行中（哥亚山小猪传情任务(二)：NOWEV=7&ENDEV!=8 …）
	w.GmCommand(int(c.ID), "/event 7 now")
	q, ok = find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("旗标改了应重送任务日志")
	}
	e := has(q.Quests, 7, "进行中")
	if e == nil {
		t.Fatalf("事件 7 进行中应列出来：%v", q.Quests)
	}
	if e.Hint == "" {
		t.Errorf("任务 7 应有相关 NPC 的提示")
	}
	// 事件 8 做完 → 7 变成已完成（ENDEV=8），进行中的那行不再成立（ENDEV!=8）
	w.GmCommand(int(c.ID), "/event 8 done")
	q, ok = find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("旗标改了应重送任务日志")
	}
	if has(q.Quests, 7, "进行中") != nil || has(q.Quests, 7, "已完成") == nil {
		t.Fatalf("事件 8 做完后任务 7 应是已完成：%v", q.Quests)
	}
	// 没改旗标的指令不重送；客户端要（QuestReq）就送
	w.GmCommand(int(c.ID), "/where")
	if _, ok := find[*proto.QuestLog](cl.take()); ok {
		t.Error("旗标没改不该重送任务日志")
	}
	w.QuestReq(int(c.ID))
	if _, ok := find[*proto.QuestLog](cl.take()); !ok {
		t.Error("QuestReq 应回任务日志")
	}
	// JOT（9001/9002）已从任务面板隐藏：拿到检查证明石也不会改日志签名，不必重送
	w.GmCommand(int(c.ID), "/item 2552")
	if _, ok := find[*proto.QuestLog](cl.take()); ok {
		t.Fatal("仅 JOT 道具变动不该重送任务日志")
	}
	w.QuestReq(int(c.ID))
	q, ok = find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("QuestReq 应回任务日志")
	}
	if has(q.Quests, 9001, "进行中") != nil || has(q.Quests, 9002, "进行中") != nil {
		t.Fatalf("JOT 不应出现在任务日志：%+v", q.Quests)
	}
	for _, a := range q.Available {
		if a.ID == 9001 || a.ID == 9002 {
			t.Fatalf("JOT 不应出现在可接列表：%+v", a)
		}
	}
	// 进行中在前、已完成在后；各大类内编号从小到大
	prevDone, prevID := false, -1
	for _, item := range q.Quests {
		done := !questInProgress(item.State)
		if done != prevDone {
			prevID = -1
		}
		if !done && prevDone {
			t.Fatalf("进行中应排在已完成前面：%+v", q.Quests)
		}
		if item.ID < prevID {
			t.Fatalf("同一状态应按编号：%+v", q.Quests)
		}
		prevDone, prevID = done, item.ID
	}
}

// 可接与我的任务都用 jobdaily 日志编号：五兄弟是 17（事件 31），精灵王是 31（事件 69）。
// 接了事件 69 之后「我的任务」仍显示日志 31，提示必须按旗标 69 找愿藏的祖父 / 新藏，
// 不能落到旗标 31 的奇洛斯、利诺恩、吉诺。可接里的 31（精灵王）会消失；五兄弟的 17 不该跟着消失。
func TestQuestDiaryIDDoesNotStealEventHint(t *testing.T) {
	w, db, _ := setup(t)
	w.GMs = map[string]bool{"qhint": true}
	c := newChar(t, db, "qhint", 1000, 47, 82)
	cl := &gmClient{account: "qhint"}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()

	avail := func() map[int]proto.QuestEntry {
		m := map[int]proto.QuestEntry{}
		w.Do(func() {
			for _, q := range w.availableQuests(w.players[int(c.ID)]) {
				m[q.ID] = q
			}
		})
		return m
	}
	before := avail()
	if q := before[17]; !strings.Contains(q.Name, "五兄弟") {
		t.Fatalf("可接日志 17 应是五兄弟：%+v", q)
	}
	if q := before[31]; !strings.Contains(q.Name, "精灵王") {
		t.Fatalf("可接日志 31 应是精灵王：%+v", q)
	}
	if q := before[32]; !strings.Contains(q.Name, "金飞") {
		t.Fatalf("可接日志 32 应是金飞任务：%+v", q)
	}

	w.GmCommand(int(c.ID), "/event 69 now")
	qlog, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("接下精灵王应重送任务日志")
	}
	var got *proto.QuestEntry
	for i := range qlog.Quests {
		if qlog.Quests[i].State == "进行中" && strings.Contains(qlog.Quests[i].Name, "精灵王") {
			got = &qlog.Quests[i]
			break
		}
	}
	if got == nil || got.ID != 31 {
		t.Fatalf("精灵王进行中应仍用日志编号 31：%v", qlog.Quests)
	}
	for _, name := range []string{"奇洛斯", "利诺恩", "吉诺"} {
		if strings.Contains(got.Hint, name) {
			t.Fatalf("精灵王的提示不该是五兄弟的 %s：%s", name, got.Hint)
		}
	}
	if !strings.Contains(got.Hint, "愿藏的祖父") || !strings.Contains(got.Hint, "新藏") {
		t.Fatalf("精灵王的提示应指向愿藏的祖父和新藏：%s", got.Hint)
	}

	after := avail()
	if _, ok := after[31]; ok {
		t.Fatalf("精灵王（日志 31）已进行中，不该再出现在可接：%+v", after[31])
	}
	if q := after[17]; !strings.Contains(q.Name, "五兄弟") {
		t.Fatalf("接了精灵王不该让五兄弟的日志 17 从可接消失：%+v", q)
	}
}

package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 玛蕾菲雅全新宠物力量之谜（日志 62）：提示按老学者→…→四色水晶顺序（已去掉雪蒟花）；双击可传送。
func TestQuestWarpMarefiaPower(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "marefiawarp", h.Floor, h.X, h.Y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {})
	cl.take()
	id := int(c.ID)

	w.Do(func() {
		e := w.players[id]
		e.char.Level = 100
		e.setEventDone(4)
		e.setEventDone(72)
		e.setEventNow(177)
	})
	w.QuestReq(id)
	q, ok := find[*proto.QuestLog](cl.take())
	if !ok {
		t.Fatal("应收到任务日志")
	}
	hint := ""
	for _, e := range q.Quests {
		if e.ID == 62 && e.Hint != "" {
			hint = e.Hint
			break
		}
	}
	if hint == "" {
		t.Fatal("玛蕾菲雅力量进行中应有提示")
	}
	if strings.Contains(hint, "雪蒟花") {
		t.Fatalf("提示不应再含雪蒟花：%s", hint)
	}
	who, _, _ := strings.Cut(hint, "　还差：")
	parts := strings.Split(who, "、")
	wantOrder := []string{"老学者", "吉萨拉奇", "逃走呼拔拔的骨", "乌鲁力的药剂师", "矿工沃夫伊", "伊拉", "火山落石", "火的使者", "女神蒂亚特", "绿水晶矿", "蓝水晶矿", "红水晶矿", "黄水晶矿"}
	if len(parts) < len(wantOrder) {
		t.Fatalf("提示项数不足：%s", hint)
	}
	for i, name := range wantOrder {
		if !strings.HasPrefix(strings.TrimSpace(parts[i]), name) {
			t.Fatalf("第 %d 项应为 %s：%s", i+1, name, hint)
		}
	}

	wantFloor := map[string]int{
		"老学者":     31201,
		"吉萨拉奇":    3200,
		"逃走呼拔拔的骨": 200,
		"乌鲁力的药剂师": 3305,
		"矿工沃夫伊":   5100,
		"伊拉":      30016,
		"火山落石":    30017,
		"火的使者":    30026,
		"女神蒂亚特":   21015,
		"绿水晶矿":    30022,
		"蓝水晶矿":    30023,
		"红水晶矿":    30024,
		"黄水晶矿":    30025,
	}
	for _, name := range wantOrder {
		target := ""
		for _, seg := range parts {
			s := strings.TrimSpace(seg)
			if strings.HasPrefix(s, name) {
				target = s
				break
			}
		}
		if target == "" {
			t.Fatalf("提示缺少 %s", name)
		}
		w.QuestWarp(id, target)
		msgs := cl.take()
		ef, ok := find[*proto.EnterFloor](msgs)
		if !ok || ef.Floor != wantFloor[name] {
			t.Fatalf("%s 应传到 %d：%+v %v", name, wantFloor[name], ef, warpChats(msgs))
		}
	}
}

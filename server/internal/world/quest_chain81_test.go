package world

import (
	"testing"

	"sa/server/internal/proto"
)

// 金飞任务（任务 32 / 事件 81）整条链：霍特直接给 19697（不需要 19696）→ 交飞龙（宠物 271）接下栅栏（进行中）
// → PC 团老大给 19698 → 霍特收到 19698 给 19699（只一次，任务仍进行中）→ 总教练收报告给石币（完成，不再给 20228）。
// 还没拿到报告时找总教练，不该完成。
func TestQuestChain81(t *testing.T) {
	w, db, g := setup(t)
	hot := findNPC(t, w, "ExChangeMan", "add80/eden1/init/eden81_2")
	pc := findNPC(t, w, "ExChangeMan", "add80/eden1/init/eden81_4")
	coach := findNPC(t, w, "ExChangeMan", "add80/eden1/init/eden81_10")
	ene := petEnemy(t, g, 271)

	c, cl := besideNPC(t, w, db, "chain81", hot)
	id := int(c.ID)

	// 同一个角色走完整条链：每次先站到目标 NPC 旁边
	stand := func(n *entity) {
		t.Helper()
		w.Do(func() { w.placeOnFloor(w.players[id], n.floor, n.x+1, n.y, 2) })
		cl.take()
	}
	// 说话并把窗口点到底（是 / 下一页 / 确定）
	talk := func(n *entity) {
		t.Helper()
		win, _ := exTalk(w, cl, id, n)
		for i := 0; win != nil && i < 40; i++ {
			button := BtnOK
			switch {
			case win.Buttons&BtnNext != 0:
				button = BtnNext
			case win.Buttons&(BtnYes|BtnYesNo) != 0:
				button = BtnYes
			}
			win, _ = exReply(w, cl, id, n, win, button)
		}
		if win != nil {
			t.Fatalf("窗口点不完：%+v", win)
		}
	}
	state := func() string {
		t.Helper()
		w.QuestReq(id)
		q, ok := find[*proto.QuestLog](cl.take())
		if !ok {
			t.Fatal("应收到任务日志")
		}
		for _, e := range q.Quests {
			if e.ID == 32 {
				return e.State
			}
		}
		return ""
	}
	eventNow := func(n int) (ok bool) {
		w.Do(func() { ok = w.players[id].eventNow(n) })
		return
	}
	eventDone := func(n int) (ok bool) {
		w.Do(func() { ok = w.players[id].eventDone(n) })
		return
	}
	gold := func() (n int) {
		w.Do(func() { n = int(w.players[id].char.Gold) })
		return
	}
	petCount := func() (n int) {
		w.Do(func() {
			for _, pet := range w.players[id].pets.Pets {
				if pet != nil {
					n++
				}
			}
		})
		return
	}

	// 1. 霍特雷敦不要推荐函，直接给 19697（只一次）
	talk(hot)
	if exCount(w, id, 19697) != 1 {
		t.Fatalf("霍特应直接给一个 19697：%d", exCount(w, id, 19697))
	}
	if exCount(w, id, 19696) != 0 {
		t.Fatalf("不应需要 19696：%d", exCount(w, id, 19696))
	}
	if !eventDone(108) {
		t.Fatal("给过证明书后应设 EndSetFlg 108")
	}
	talk(hot)
	if exCount(w, id, 19697) != 1 {
		t.Fatalf("证明书只能拿一份：%d", exCount(w, id, 19697))
	}

	// 2. 带飞龙（宠物 271）交给霍特，接下栅栏任务：NOW81、进行中；19697 和宠物交出
	givePet(t, w, id, ene, 5)
	talk(hot)
	if !eventNow(81) {
		t.Fatal("接下栅栏任务后应设进行中（NOW81）")
	}
	if st := state(); st != "进行中" {
		t.Fatalf("接下栅栏任务后应进行中：%q", st)
	}
	if exCount(w, id, 19697) != 0 || petCount() != 0 {
		t.Fatalf("应交出 19697 与宠物：19697=%d 宠物=%d", exCount(w, id, 19697), petCount())
	}

	// 3. PC 团老大（5580）给 19698（进行中才给）
	stand(pc)
	talk(pc)
	if exCount(w, id, 19698) != 1 {
		t.Fatalf("进行中时 PC 团老大应给 19698：%d", exCount(w, id, 19698))
	}

	// 4. 还没拿到报告就找总教练：不该完成
	stand(coach)
	before := gold()
	talk(coach)
	if gold() != before || eventDone(81) {
		t.Fatalf("没有报告时总教练不该给奖赏或完成：石币差=%d 做完=%v", gold()-before, eventDone(81))
	}
	if st := state(); st != "进行中" {
		t.Fatalf("没有报告时任务应仍进行中：%q", st)
	}

	// 5. 霍特收 19698、给 19699；19698 留着、任务仍进行中（不在霍特这里完成）
	stand(hot)
	talk(hot)
	if exCount(w, id, 19699) != 1 || exCount(w, id, 19698) != 1 {
		t.Fatalf("霍特应给一个 19699、留下 19698：19699=%d 19698=%d", exCount(w, id, 19699), exCount(w, id, 19698))
	}
	if eventDone(81) || !eventNow(81) {
		t.Fatal("交给霍特后不该完成，应仍进行中")
	}
	if st := state(); st != "进行中" {
		t.Fatalf("交给霍特后应仍进行中：%q", st)
	}
	talk(hot)
	if exCount(w, id, 19699) != 1 {
		t.Fatalf("报告只能拿一份：%d", exCount(w, id, 19699))
	}

	// 6. 总教练收报告：只给石币，完成（NOW81 清掉）；不再给亚伊欧骑乘证明 20228
	stand(coach)
	before = gold()
	talk(coach)
	if exCount(w, id, 19699) != 0 || exCount(w, id, 19698) != 0 {
		t.Fatalf("报告和悔过书应交给总教练：19699=%d 19698=%d", exCount(w, id, 19699), exCount(w, id, 19698))
	}
	if exCount(w, id, 20228) != 0 {
		t.Fatalf("不应再给亚伊欧骑乘证明 20228：%d", exCount(w, id, 20228))
	}
	if gold()-before != 200000 {
		t.Fatalf("应拿到 200000 石币：差 %d", gold()-before)
	}
	if !eventDone(81) || eventNow(81) {
		t.Fatal("总教练收报告后应完成并清掉进行中")
	}
	if st := state(); st != "已完成" {
		t.Fatalf("总教练收报告后应已完成：%q", st)
	}

	// 7. 再找总教练：不再给奖赏
	talk(coach)
	if gold()-before != 200000 {
		t.Fatalf("完成后不该再给石币：差 %d", gold()-before)
	}
	if exCount(w, id, 20228) != 0 {
		t.Fatalf("完成后也不该给 20228：%d", exCount(w, id, 20228))
	}
}

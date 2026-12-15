package world

import (
	"strings"
	"testing"
)

// 四圣石泰坦部队完整流程：
// 1. 泰坦队长（team01）REQUEST 66 → NOWEV 66
// 2. 小队长（mary04）ACCEPT EventNo:55 EndSetFlg:66 GetPet:1483 → 清 NOWEV 66、设 ENDEV 66、设 NOWEV 55，并给普通宠鲁乌
// 3. 鲁乌练到 30 级（不要求采石鉴定书 2474）
// 4. 回报泰坦队长 ACCEPT 55 → 交出鲁乌，拿到通行证（18554/18555）与岩之圣石（18556），设 ENDEV 55
func TestPoruTrainedPetCheck(t *testing.T) {
	w, db, _ := setup(t)
	captain := findNPC(t, w, "ExChangeMan", "poru/team01")
	sub := findNPC(t, w, "ExChangeMan", "poru/mary04")
	c, cl := besideNPC(t, w, db, "poru_trainee", captain)
	id := int(c.ID)

	w.Do(func() {
		p := w.players[id]
		p.setEventNow(64)
		p.setEventDone(65)
	})

	// 1. 接泰坦队长任务（EventNo:66 REQUEST）
	win, _ := exTalk(w, cl, id, captain)
	if win == nil || !strings.Contains(win.Text, "泰坦") {
		t.Fatalf("应触发泰坦队长 REQUEST：%+v", win)
	}
	exFinish(w, cl, id, captain, win)
	w.Do(func() {
		if !w.players[id].eventNow(66) {
			t.Fatal("接下泰坦队长任务后应有 NOWEV 66")
		}
	})

	// 2. 找小队长领鲁乌（EventNo:55 ACCEPT, EndSetFlg:66）
	w.Do(func() {
		p := w.players[id]
		p.floor, p.x, p.y = sub.floor, sub.x+1, sub.y
	})
	win, _ = exTalk(w, cl, id, sub)
	if win == nil || !strings.Contains(win.Text, "小队长") {
		t.Fatalf("应触发小队长 ACCEPT：%+v", win)
	}
	exFinish(w, cl, id, sub, win)

	w.Do(func() {
		p := w.players[id]
		if !p.eventDone(66) || p.eventNow(66) {
			t.Fatalf("小队长交接后应 ENDEV 66 且清掉 NOWEV 66")
		}
		if !p.eventNow(55) {
			t.Fatalf("小队长交接后应设 NOWEV 55")
		}
		got := false
		for _, pet := range p.pets.Pets {
			if pet != nil && pet.TempNo == 720 {
				if pet.EventPet {
					t.Fatalf("TYPE:ACCEPT 给的鲁乌不应是 EventPet")
				}
				pet.Level = 30
				got = true
			}
		}
		if !got {
			t.Fatal("小队长应给鲁乌（模板 720）")
		}
	})

	// 3. 不带鉴定书也能回报泰坦队长
	w.Do(func() {
		p := w.players[id]
		p.floor, p.x, p.y = captain.floor, captain.x+1, captain.y
	})
	win, _ = exTalk(w, cl, id, captain)
	if win == nil || !strings.Contains(win.Text, "挖矿技术") {
		t.Fatalf("回报泰坦队长应触发 ACCEPT 55：%+v", win)
	}
	exFinish(w, cl, id, captain, win)

	w.Do(func() {
		p := w.players[id]
		if !p.eventDone(55) || p.eventNow(55) {
			t.Fatalf("回报泰坦队长后应 ENDEV 55 且清掉 NOWEV 55")
		}
		for _, itemID := range []int{18554, 18555, 18556} {
			if w.countItem(p, itemID) < 1 {
				t.Fatalf("应获得道具 %d", itemID)
			}
		}
	})
}

func TestFourStonesHint(t *testing.T) {
	w, _, _ := setup(t)
	var hint string
	w.Do(func() {
		hint = w.questAllHints(30, w.questHints())
	})
	parts := strings.Split(hint, "、")
	wantNames := []string{"玛丽娜丝", "泰坦队队员", "萨姆吉尔", "泰坦队长", "考古家", "爱丽儿队长", "米兰达队长"}
	if len(parts) != len(wantNames) {
		t.Fatalf("四圣石传送数量应为 %d，实际 %d：%s", len(wantNames), len(parts), hint)
	}
	w.Do(func() {
		for i, want := range wantNames {
			if !strings.HasPrefix(parts[i], want) {
				t.Fatalf("第 %d 项应为 %s，实际 %s", i+1, want, parts[i])
			}
			fl, _, _, _, _, ok := w.questWarpDest(nil, parts[i])
			if !ok || fl == 0 {
				t.Fatalf("传送点 %s 无法解析目标", parts[i])
			}
		}
	})
}

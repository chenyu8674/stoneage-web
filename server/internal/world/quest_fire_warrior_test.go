package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 火灵勇士：拿到忠诚之心仍进行中；沙拉曼达发火魔法戒指3（20177）才 ENDEV=111。
func TestFireWarriorCompleteOnRing(t *testing.T) {
	w, db, g := setup(t)
	if g.Items[20176] == nil || g.Items[20177] == nil {
		t.Skip("缺少忠诚之心 / 火魔法戒指3")
	}
	king := findNPC(t, w, "ExChangeMan", "eden3/warrior/hokenhow")
	sara := findNPC(t, w, "ExChangeMan", "eden3/warrior/saramanda")
	c, cl := besideNPC(t, w, db, "firewar", king)
	id := int(c.ID)

	questState := func() string {
		var state string
		w.Do(func() {
			for _, q := range w.questLog(w.players[id]) {
				if q.ID == 41 {
					state = q.State
				}
			}
		})
		return state
	}

	exChar(w, id, func(e *entity) {
		e.char.Level = 120
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventDone(110)
		e.setEventNow(111)
	})

	// 国王给忠诚之心：不关 111，任务仍进行中
	win, _ := exTalk(w, cl, id, king)
	if win == nil || !strings.Contains(win.Text, "弗烈顿") {
		t.Fatalf("应出现国王承认勇士对白：%+v", win)
	}
	finishEx(w, cl, id, king, win, 8)

	var done111, now111, hasHeart bool
	exChar(w, id, func(e *entity) {
		done111 = e.eventDone(111)
		now111 = e.eventNow(111)
		for _, it := range e.inv {
			if it != nil && it.ID == 20176 {
				hasHeart = true
			}
		}
	})
	if !hasHeart {
		t.Fatal("应得到忠诚之心 20176")
	}
	if done111 {
		t.Fatal("拿忠诚之心后不应 ENDEV=111")
	}
	if !now111 {
		t.Fatal("拿忠诚之心后应仍有 NOWEV=111")
	}
	if s := questState(); !strings.Contains(s, "进行") {
		t.Fatalf("拿忠诚之心后应进行中，实际 %q", s)
	}

	// 沙拉曼达发戒指：关 111，任务已完成
	cl.take()
	w.Do(func() { w.placeOnFloor(w.players[id], sara.floor, sara.x+1, sara.y, 2) })
	cl.take()
	win, _ = exTalk(w, cl, id, sara)
	if win == nil || (!strings.Contains(win.Text, "火灵") && !strings.Contains(win.Text, "戒指")) {
		t.Fatalf("应出现火魔法戒对白：%+v", win)
	}
	finishEx(w, cl, id, sara, win, 8)

	var hasRing bool
	exChar(w, id, func(e *entity) {
		done111 = e.eventDone(111)
		now111 = e.eventNow(111)
		hasRing = false
		for _, it := range e.inv {
			if it != nil && it.ID == 20177 {
				hasRing = true
			}
		}
	})
	if !hasRing {
		t.Fatal("应得到火魔法戒指3 20177")
	}
	if !done111 {
		t.Fatal("拿戒指后应 ENDEV=111")
	}
	if now111 {
		t.Fatal("拿戒指后应清除 NOWEV=111")
	}
	if s := questState(); !strings.Contains(s, "完成") {
		t.Fatalf("拿戒指后应已完成，实际 %q", s)
	}
}

// 火灵勇士任务日志提示含沙拉曼达；双击传到火精灵火山洞窟 60313 (29,15) 附近。
func TestFireWarriorWarpSalamander(t *testing.T) {
	w, db, _ := setup(t)
	hoken := findNPC(t, w, "ExChangeMan", "eden3/warrior/hokenhow")
	c, cl := besideNPC(t, w, db, "firewarp", hoken)
	id := int(c.ID)
	exChar(w, id, func(e *entity) {
		e.char.Level = 120
		e.setEventDone(4)
		e.setEventDone(81)
		e.setEventDone(110)
		e.setEventNow(111)
	})

	var hint string
	w.Do(func() {
		for _, q := range w.questLog(w.players[id]) {
			if q.ID == 41 {
				hint = q.Hint
			}
		}
	})
	if !strings.Contains(hint, "沙拉曼达") {
		t.Fatalf("进行中提示应含沙拉曼达：%q", hint)
	}

	target := "沙拉曼达"
	for _, part := range strings.Split(hint, "、") {
		if strings.Contains(part, "沙拉曼达") {
			target = strings.TrimSpace(part)
			break
		}
	}
	w.QuestWarp(id, target)
	msgs := cl.take()
	ef, ok := find[*proto.EnterFloor](msgs)
	if !ok || ef.Floor != 60313 {
		t.Fatalf("应传到 60313：%+v", ef)
	}
	w.Do(func() {
		e := w.players[id]
		if e.floor != 60313 {
			t.Fatalf("实际楼层应为 60313，得到 %d", e.floor)
		}
		if abs(e.x-29) > 2 || abs(e.y-15) > 2 {
			t.Fatalf("应站在沙拉曼达附近，实际 (%d,%d)", e.x, e.y)
		}
	})
}

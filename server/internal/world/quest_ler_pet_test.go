package world

import (
        "strings"
        "testing"

        "sa/server/internal/data"
        "sa/server/internal/proto"
)

// 8520 (33,27) 究极雷尔：先显示送宠对话，确认后再给 1 级敌人 20098；EndSetFlg 300 限领一次。
func TestUltimateLerGiftOnce(t *testing.T) {
        w, db, g := setup(t)
        en := g.Battle.Enemies[20098]
        if en == nil || en.LvMin != 1 || en.LvMax != 1 {
                t.Fatalf("enemy 20098 should be lv1..1: %+v", en)
        }
        n := findNPC(t, w, "ExChangeMan", "add80/sa75/ler/lerpet.arg")
        if n.floor != 8520 || n.x != 33 || n.y != 27 {
                t.Fatalf("NPC at 8520(33,27), got %d(%d,%d)", n.floor, n.x, n.y)
        }
        if n.name != "究极雷尔" {
                t.Fatalf("name want 究极雷尔 got %q", n.name)
        }
        if n.sprite != 101815 {
                t.Fatalf("sprite want 101815 got %d", n.sprite)
        }
        if n.dir != data.ServerDirToClient(6) {
                t.Fatalf("face lower-left: dir=%d", n.dir)
        }
        c, cl := besideNPC(t, w, db, "lerpet", n)
        id := int(c.ID)
        finish := func(start *proto.NpcWindow) {
                t.Helper()
                win := start
                for i := 0; win != nil && i < 20; i++ {
                        button := BtnOK
                        switch {
                        case win.Buttons&BtnNext != 0:
                                button = BtnNext
                        case win.Buttons&(BtnYes|BtnYesNo) != 0:
                                button = BtnYes
                        }
                        win, _ = exReply(w, cl, id, n, win, button)
                }
        }
        talk := func() {
                t.Helper()
                win, _ := exTalk(w, cl, id, n)
                finish(win)
        }
        petOf := func() (level int, ok bool) {
                w.Do(func() {
                        for _, pet := range w.players[id].pets.Pets {
                                if pet != nil && pet.EnemyID == 20098 {
                                        level, ok = pet.Level, true
                                        return
                                }
                        }
                })
                return
        }
        win, _ := exTalk(w, cl, id, n)
        if win == nil || !strings.Contains(win.Text, "化身之力") {
                t.Fatalf("should show gift dialogue first: %+v", win)
        }
        if _, got := petOf(); got {
                t.Fatal("should not give pet before confirm")
        }
        finish(win)
        lv, ok := petOf()
        if !ok || lv != 1 {
                t.Fatalf("should get lv1 20098: ok=%v lv=%d", ok, lv)
        }
        var done bool
        w.Do(func() { done = w.players[id].eventDone(300) })
        if !done {
                t.Fatal("should set EndSetFlg 300")
        }
        talk()
        count := 0
        w.Do(func() {
                for _, pet := range w.players[id].pets.Pets {
                        if pet != nil && pet.EnemyID == 20098 {
                                count++
                        }
                }
        })
        if count != 1 {
                t.Fatalf("only once: got %d", count)
        }
}

// 宠物栏满时：先出送宠对话，确认后才弹 PetFullMsg，且不设旗标。
func TestUltimateLerGiftPetFullAfterConfirm(t *testing.T) {
        w, db, g := setup(t)
        ene := petEnemy(t, g, 1)
        n := findNPC(t, w, "ExChangeMan", "add80/sa75/ler/lerpet.arg")
        c, cl := besideNPC(t, w, db, "lerpetfull", n)
        id := int(c.ID)
        for i := 0; i < PetSlots; i++ {
                givePet(t, w, id, ene, 1)
        }
        win, _ := exTalk(w, cl, id, n)
        if win == nil || !strings.Contains(win.Text, "化身之力") {
                t.Fatalf("should show gift dialogue first: %+v", win)
        }
        win2, _ := exReply(w, cl, id, n, win, BtnYes)
        if win2 == nil || !strings.Contains(win2.Text, "宠物栏满了") {
                t.Fatalf("confirm should show PetFullMsg: %+v", win2)
        }
        var done bool
        var hasUlt bool
        w.Do(func() {
                done = w.players[id].eventDone(300)
                for _, pet := range w.players[id].pets.Pets {
                        if pet != nil && pet.EnemyID == 20098 {
                                hasUlt = true
                        }
                }
        })
        if done || hasUlt {
                t.Fatalf("pet full should not give or set flag: done=%v has=%v", done, hasUlt)
        }
}

package world

import (
        "strings"
        "testing"

        "sa/server/internal/data"
        "sa/server/internal/proto"
)

// 水怪任务：动物园仓库中的副园长巴克（ev88_05 / ev88_07）与水怪克拉肯（ev88_02）需有 NPCEnemy 模板，否则对话无反应。
func TestKrakenBuckEnemyTemplates(t *testing.T) {
        w, db, _ := setup(t)
        for _, key := range []string{"ev88_05.arg", "ev88_07.arg", "ev88_02.arg"} {
                n := findNPC(t, w, "NPCEnemy", key)
                if n == nil {
                        t.Fatalf("应能加载 NPCEnemy %s（缺少 .template？）", key)
                }
        }
        // 第二路线：60211 巴克，NOWEV=88 时应弹出 askbattlemsg
        n := findNPC(t, w, "NPCEnemy", "ev88_07.arg")
        if n.floor != 60211 {
                t.Fatalf("ev88_07 应在 60211，实际 %d", n.floor)
        }
        c, cl := besideNPC(t, w, db, "krakenbuck2", n)
        id := int(c.ID)
        w.Do(func() {
                e := w.players[id]
                e.char.Level = 140
                e.setEventDone(81)
                e.setEventNow(88)
        })
        w.Talk(id, n.id)
        msgs := cl.take()
        win, ok := find[*proto.NpcWindow](msgs)
        if !ok || win.Seq != seqNpcEnemyStart {
                t.Fatalf("对话应问要不要打：%+v", msgs)
        }
        if !strings.Contains(win.Text, "追寻") && !strings.Contains(win.Text, "动物") {
                t.Fatalf("askbattlemsg 不对：%q", win.Text)
        }
}

// 水怪任务第二路线：60212 巴克对话确认后应拿到小水怪（莫拉司，enemy 1802 / temp 908）并设 NOWEV=89。
func TestKrakenBuckGivesPet(t *testing.T) {
        w, db, _ := setup(t)
        n := findNPC(t, w, "WarpMan", "add80/eden2/kraken/kraken88_08")
        if n.floor != 60212 {
                t.Fatalf("kraken88_08 应在 60212，实际 %d", n.floor)
        }
        c, cl := besideNPC(t, w, db, "krakenpet", n)
        id := int(c.ID)
        w.Do(func() {
                e := w.players[id]
                e.char.Level = 140
                e.setEventDone(81)
                e.setEventNow(88)
        })
        w.Talk(id, n.id)
        win, ok := find[*proto.NpcWindow](cl.take())
        if !ok || win.Buttons != BtnYesNo {
                t.Fatalf("应弹出给小水怪的确认窗：%+v", win)
        }
        if !strings.Contains(win.Text, "小水怪") && !strings.Contains(win.Text, "抓到") {
                t.Fatalf("对话不对：%q", win.Text)
        }
        w.NpcWindowReply(id, n.id, win.Seq, BtnYes, "")
        cl.take()
        w.Do(func() {
                e := w.players[id]
                if !e.eventNow(89) {
                        t.Fatalf("应设 NOWEV=89：now=%q", e.char.NowEvents)
                }
                got := false
                for _, pet := range e.pets.Pets {
                        if pet != nil && pet.TempNo == 908 {
                                got = true
                                break
                        }
                }
                if !got {
                        t.Fatalf("应拿到 temp 908 小水怪/莫拉司：%+v", e.pets.Pets)
                }
        })
}


// 水怪任务：C 线先见克拉肯（ENDEV=88）再拿绿蛙（ENDEV=89）结案；
// A 线先还小水怪拿绿蛙（仅 ENDEV=89）仍进行中，找近卫长拿双头叉（ENDEV=88）才已完成。
func TestKrakenQuestCompleteOnReward(t *testing.T) {
        w, db, g := setup(t)
        if g.Items[2414] == nil || g.Items[20147] == nil {
                t.Skip("缺不可思议的贝壳或双头叉")
        }
        baby := enemyOfTemp(t, g, 908)
        h := data.Hometowns[0]
        c := newChar(t, db, "krakenend", h.Floor, h.X, h.Y)
        cl := &fakeClient{}
        w.Enter(c, cl)
        w.Do(func() {})
        cl.take()
        id := int(c.ID)

        questState := func() string {
                w.QuestReq(id)
                q, ok := find[*proto.QuestLog](cl.take())
                if !ok {
                        t.Fatal("应收到任务日志")
                }
                for _, e := range q.Quests {
                        if e.ID == 37 {
                                return e.State
                        }
                }
                return ""
        }

        // A 线：只拿了绿蛙（ENDEV=89）尚未拿双头叉
        exChar(w, id, func(e *entity) {
                e.char.Level = 140
                e.setEventDone(81)
                e.setEventNow(88)
                e.setEventDone(89)
        })
        if s := questState(); s != "进行中" {
                t.Fatalf("A 线拿绿蛙未拿叉应进行中，实际 %q", s)
        }

        // 找近卫长领双头叉
        guard := findNPC(t, w, "ExChangeMan", "add80/eden2/kraken/kraken88_01")
        w.Do(func() {
                e := w.players[id]
                w.placeOnFloor(e, guard.floor, guard.x+1, guard.y, 2)
        })
        cl.take()
        win, _ := exTalk(w, cl, id, guard)
        if win == nil {
                t.Fatal("应弹出近卫长给双头叉对话")
        }
        finishEx(w, cl, id, guard, win, 12)
        exChar(w, id, func(e *entity) {
                if !e.eventDone(88) {
                        t.Fatalf("领叉后应 ENDEV=88：%s", savekingFlags(w, id))
                }
                if !w.hasItem(e, 20147) {
                        t.Fatal("应拿到双头叉 20147")
                }
        })
        if s := questState(); s != "已完成" {
                t.Fatalf("拿双头叉后应已完成，实际 %q", s)
        }

        // C 线：先 ENDEV=88（见过克拉肯），还小水怪换绿蛙后结案
        c2 := newChar(t, db, "krakenfrog", h.Floor, h.X, h.Y)
        cl2 := &fakeClient{}
        w.Enter(c2, cl2)
        w.Do(func() {})
        cl2.take()
        id2 := int(c2.ID)
        givePet(t, w, id2, baby, 1)
        giveItem(w, id2, 2414)
        exChar(w, id2, func(e *entity) {
                e.char.Level = 140
                e.setEventDone(81)
                e.setEventDone(88)
                e.setEventNow(89)
        })
        questState2 := func() string {
                w.QuestReq(id2)
                q, ok := find[*proto.QuestLog](cl2.take())
                if !ok {
                        t.Fatal("应收到任务日志")
                }
                for _, e := range q.Quests {
                        if e.ID == 37 {
                                return e.State
                        }
                }
                return ""
        }
        if s := questState2(); s != "进行中" {
                t.Fatalf("C 线还孩前应进行中，实际 %q", s)
        }
        kraken := findNPC(t, w, "ExChangeMan", "add80/eden2/kraken/kraken88_03")
        w.Do(func() {
                e := w.players[id2]
                w.placeOnFloor(e, kraken.floor, kraken.x+1, kraken.y, 2)
        })
        cl2.take()
        win2, _ := exTalk(w, cl2, id2, kraken)
        if win2 == nil {
                t.Fatal("应弹出克拉肯换绿蛙对话")
        }
        finishEx(w, cl2, id2, kraken, win2, 12)
        exChar(w, id2, func(e *entity) {
                if !e.eventDone(89) {
                        t.Fatalf("换绿蛙后应 ENDEV=89：%s", savekingFlags(w, id2))
                }
                gotFrog := false
                for _, pet := range e.pets.Pets {
                        if pet == nil {
                                continue
                        }
                        if pet.EnemyID == 1621 || pet.TempNo != 908 {
                                gotFrog = true
                                break
                        }
                }
                if !gotFrog {
                        t.Fatalf("应拿到绿蛙：%+v", e.pets.Pets)
                }
        })
        if s := questState2(); s != "已完成" {
                t.Fatalf("C 线拿绿蛙后应已完成，实际 %q", s)
        }
}

// finishEx 与 exFinish 相同，但允许更多页（近卫长 AcceptMsg1-3 + ThanksMsg1-3）。
func finishEx(w *World, cl *fakeClient, id int, n *entity, win *proto.NpcWindow, max int) []proto.Message {
        var all []proto.Message
        for i := 0; i < max && win != nil; i++ {
                btn := BtnOK
                switch {
                case win.Buttons&BtnYes != 0:
                        btn = BtnYes
                case win.Buttons&BtnNext != 0:
                        btn = BtnNext
                }
                var msgs []proto.Message
                win, msgs = exReply(w, cl, id, n, win, btn)
                all = append(all, msgs...)
        }
        return all
}

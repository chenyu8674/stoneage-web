package world

import (
        "strings"
        "testing"

        "sa/server/internal/data"
        "sa/server/internal/proto"
)

func TestPetTransPill(t *testing.T) {
        w, db, g := setup(t)
        if g.Items[data.PetTransPill1ID] == nil || g.Items[data.PetTransPill2ID] == nil {
                t.Fatal("should register pet trans pills")
        }
        n := findNPC(t, w, "ItemShop", "ss_2000_70_67")
        c, cl := besideNPC(t, w, db, "pilluser", n)
        id := int(c.ID)
        target := enemyPet(t, w, petEnemy(t, g, 2).ID, 100, c.ID)
        target.Alloc = [4]int{22, 23, 11, 23}
        var petSlot, pillSlot int
        w.Do(func() {
                p := w.players[id]
                petSlot = w.addPet(p, target)
                pillSlot = w.addItem(p.inv, w.newItem(g.Items[data.PetTransPill1ID]))
        })
        cl.take()

        w.Do(func() { w.players[id].pets.Pets[petSlot].Level = 79 })
        w.ItemUse(id, pillSlot, petSlot+1)
        if msg, ok := find[*proto.ChatMsg](cl.take()); !ok || !strings.Contains(msg.Text, "80") {
                t.Fatalf("want level tip: %+v", msg)
        }
        w.Do(func() {
                if w.players[id].inv[pillSlot] == nil {
                        t.Fatal("should not consume on fail")
                }
                w.players[id].pets.Pets[petSlot].Level = 100
        })

        before := target.Alloc
        w.ItemUse(id, pillSlot, petSlot+1)
        cl.take()
        w.Do(func() {
                p := w.players[id]
                pet := p.pets.Pets[petSlot]
                if pet == nil || pet.Level != 1 || pet.Trans != 1 {
                        t.Fatalf("want lv1 trans1: %+v", pet)
                }
                if pet.Alloc == before {
                        t.Fatalf("alloc should change: %v", pet.Alloc)
                }
                if p.inv[pillSlot] != nil {
                        t.Fatal("pill should be consumed")
                }
        })

        w.Do(func() {
                p := w.players[id]
                p.pets.Pets[petSlot].Level = 100
                pillSlot = w.addItem(p.inv, w.newItem(g.Items[data.PetTransPill1ID]))
        })
        w.ItemUse(id, pillSlot, petSlot+1)
        if msg, ok := find[*proto.ChatMsg](cl.take()); !ok || !strings.Contains(msg.Text, "二转") {
                t.Fatalf("want second-pill tip: %+v", msg)
        }

        w.Do(func() {
                p := w.players[id]
                pillSlot = w.addItem(p.inv, w.newItem(g.Items[data.PetTransPill2ID]))
        })
        w.ItemUse(id, pillSlot, petSlot+1)
        cl.take()
        w.Do(func() {
                pet := w.players[id].pets.Pets[petSlot]
                if pet == nil || pet.Level != 1 || pet.Trans != 2 {
                        t.Fatalf("want lv1 trans2: %+v", pet)
                }
        })
}

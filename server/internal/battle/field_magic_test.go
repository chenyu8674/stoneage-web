package battle

import (
        "testing"

        "sa/server/internal/data"
)

func TestJifengFieldMagic(t *testing.T) {
        b := New(rnd(42))
        p := player(0)
        p.MP, p.MaxMP = 100, 100
        p.Attr = [4]int{0, 0, 0, 100}
        b.Add(p)
        e := enemy(EnemySlot(0), "")
        e.Attr = [4]int{100, 0, 0, 0}
        b.Add(e)
        m := &data.Magic{Name: "疾风的精灵 Lv5", Func: "MAGIC_FieldAttChange", Option: "风 100  turn 5", Target: 4}
        ev := b.Resolve(map[int]Command{0: {Kind: Magic, Magic: m, MP: 10, Target: 22}})
        has := false
        for _, x := range ev {
                if x.Kind == FieldAttr && x.Actor == 0 {
                        has = true
                        if x.Status != 4 {
                                t.Fatalf("Status want 4 wind, got %d", x.Status)
                        }
                }
        }
        if !has {
                t.Fatalf("no FieldAttr event: %+v", ev)
        }
        if b.fieldAttr != 4 || b.fieldPow != 100 {
                t.Fatalf("field state attr=%d pow=%d turns=%d", b.fieldAttr, b.fieldPow, b.fieldTurns)
        }
        if b.fieldTurns != 4 {
                t.Fatalf("turns after cast turn want 4, got %d", b.fieldTurns)
        }
        d0 := b.damage(p, e)
        b.fieldAttr = 0
        d1 := b.damage(p, e)
        if d0 <= d1 {
                t.Fatalf("wind field should boost wind attacker vs earth: with=%d without=%d", d0, d1)
        }
}

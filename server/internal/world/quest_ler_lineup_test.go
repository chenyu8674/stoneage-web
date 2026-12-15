package world

import (
        "testing"

        "sa/server/internal/battle"
)

// 雷尔终战：雷尔 + 两门守卫 6005 + 两骷髅龙 6010 + 魔界之门与后排小怪。
// 雷尔与两门守卫 140，骷髅龙 200，后排 120。
func TestLerFinalEnemyLineup(t *testing.T) {
        w, _, _ := setup(t)
        n := findNPC(t, w, "NPCEnemy", "sa75/ler/lerpk5.arg")
        want := []struct {
                id, lv int
        }{
                {2535, 150},
                {6005, 140},
                {6005, 140},
                {6010, 200},
                {6010, 200},
                {1924, 120},
                {1895, 120},
                {1896, 120},
                {1894, 120},
                {1897, 120},
        }
        var fs []*battle.Fighter
        w.Do(func() { fs = w.npcEnemies(n.npc.Arg) })
        if len(fs) != len(want) {
                t.Fatalf("want %d enemies, got %d", len(want), len(fs))
        }
        for i, f := range fs {
                if f.Seed == nil || f.Seed.EnemyID != want[i].id || f.Level != want[i].lv {
                        t.Fatalf("[%d] want id=%d lv=%d, got id=%v lv=%d", i, want[i].id, want[i].lv, f.Seed, f.Level)
                }
        }
}

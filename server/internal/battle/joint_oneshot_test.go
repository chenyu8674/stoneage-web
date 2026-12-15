package battle

import (
	"testing"
)

// 先手合击一刀打死时，后面的人仍应留在合击里（Joint 事件），不能降成单人攻击。
func TestJointOneShotKeepsJoint(t *testing.T) {
	hits, tries := 0, 0
	for seed := uint64(1); seed <= 200; seed++ {
		b := New(rnd(seed))
		p := &Fighter{Slot: 0, Player: true, HP: 200, MaxHP: 200, charge: -1,
			FixAtk: 40, Atk: 40, FixDef: 20, Def: 20, FixQuick: 40, Quick: 40, Level: 30}
		pet := &Fighter{Slot: 5, Pet: true, HP: 150, MaxHP: 150, charge: -1, Loyalty: 100,
			FixAtk: 200, Atk: 200, FixDef: 20, Def: 20, FixQuick: 90, Quick: 90, Level: 30}
		en := &Fighter{Slot: 10, HP: 1, MaxHP: 1, charge: -1, Tactics: "gu:1",
			FixAtk: 5, Atk: 5, FixDef: 0, Def: 0, FixQuick: 5, Quick: 5, Level: 1}
		b.F[0], b.F[5], b.F[10] = p, pet, en
		ev := b.Resolve(map[int]Command{
			0: {Kind: Attack, Target: 10},
			5: {Kind: Attack, Target: 10},
		})
		var joint []Event
		actors := map[int]bool{}
		for _, e := range ev {
			if e.Joint {
				joint = append(joint, e)
				actors[e.Actor] = true
			}
		}
		tries++
		if len(joint) >= 2 && actors[0] && actors[5] {
			hits++
			continue
		}
		t.Fatalf("seed=%d 先手秒杀仍应两人合击：joint=%d actors=%v ev=%+v", seed, len(joint), actors, ev)
	}
	if hits < tries {
		t.Fatalf("合击保留率 %d/%d", hits, tries)
	}
}

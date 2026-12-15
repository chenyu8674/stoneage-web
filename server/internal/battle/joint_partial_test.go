package battle

import (
	"testing"
)

// 宠先合击打死目标后，人物不能被吞掉行动，应还能打场上其他敌人。
func TestJointMidKillOtherStillActs(t *testing.T) {
	swallowed := 0
	samples := 0
	for seed := uint64(1); seed <= 400; seed++ {
		b := New(rnd(seed))
		p := &Fighter{Slot: 0, Player: true, HP: 200, MaxHP: 200, charge: -1,
			FixAtk: 40, Atk: 40, FixDef: 20, Def: 20, FixQuick: 40, Quick: 40, Level: 30}
		pet := &Fighter{Slot: 5, Pet: true, HP: 150, MaxHP: 150, charge: -1, Loyalty: 100,
			FixAtk: 80, Atk: 80, FixDef: 20, Def: 20, FixQuick: 90, Quick: 90, Level: 30}
		e1 := &Fighter{Slot: 10, HP: 1, MaxHP: 1, charge: -1, Tactics: "gu:1",
			FixAtk: 5, Atk: 5, FixDef: 0, Def: 0, FixQuick: 5, Quick: 5, Level: 1}
		e2 := &Fighter{Slot: 11, HP: 500, MaxHP: 500, charge: -1, Tactics: "gu:1",
			FixAtk: 5, Atk: 5, FixDef: 0, Def: 0, FixQuick: 5, Quick: 5, Level: 1}
		b.F[0], b.F[5], b.F[10], b.F[11] = p, pet, e1, e2
		ev := b.Resolve(map[int]Command{
			0: {Kind: Attack, Target: 10},
			5: {Kind: Attack, Target: 10},
		})
		petAtk, playerAtk := false, false
		for _, e := range ev {
			if e.Kind != Attack && e.Kind != Counter {
				continue
			}
			if e.Actor == 5 {
				petAtk = true
			}
			if e.Actor == 0 {
				playerAtk = true
			}
		}
		if !petAtk {
			continue
		}
		samples++
		if !playerAtk {
			swallowed++
			if swallowed == 1 {
				t.Logf("example seed=%d events=%+v", seed, ev)
			}
		}
	}
	if samples < 50 {
		t.Fatalf("样本不足：%d", samples)
	}
	if swallowed > 0 {
		t.Fatalf("合击中途打死吞掉人物行动：%d/%d", swallowed, samples)
	}
}

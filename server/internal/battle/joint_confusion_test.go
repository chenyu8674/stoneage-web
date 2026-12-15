package battle

import "testing"

// 混乱宠若先乱打、再被人合击拉去打第二次，会一回合两动。
func TestConfusedPetNotDoubleActWithJoint(t *testing.T) {
	hits := 0
	doubles := 0
	for seed := uint64(1); seed <= 400; seed++ {
		b := New(rnd(seed))
		// 宠更快，先出手；人物稍慢
		p := &Fighter{Slot: 0, Player: true, HP: 100, MaxHP: 100,
			FixAtk: 80, Atk: 80, FixDef: 20, Def: 20, FixQuick: 5, Quick: 5, Level: 20}
		pet := &Fighter{Slot: 5, Pet: true, HP: 80, MaxHP: 80, Loyalty: 100,
			FixAtk: 70, Atk: 70, FixDef: 20, Def: 20, FixQuick: 100, Quick: 100, Level: 20}
		pet.status[StConfusion] = 5
		en := &Fighter{Slot: 10, HP: 2000, MaxHP: 2000,
			FixAtk: 30, Atk: 30, FixDef: 10, Def: 10, FixQuick: 1, Quick: 1, Level: 30}
		en2 := &Fighter{Slot: 11, HP: 2000, MaxHP: 2000,
			FixAtk: 30, Atk: 30, FixDef: 10, Def: 10, FixQuick: 1, Quick: 1, Level: 30}
		b.F[0], b.F[5], b.F[10], b.F[11] = p, pet, en, en2

		ev := b.Resolve(map[int]Command{
			0:  {Kind: Attack, Target: 10},
			5:  {Kind: Attack, Target: 10},
			10: {Kind: Guard},
			11: {Kind: Guard},
		})
		n := 0
		for _, e := range ev {
			if e.Actor == 5 && e.Kind == Attack {
				n++
			}
		}
		if n == 0 {
			continue
		}
		hits++
		if n > 1 {
			doubles++
			t.Fatalf("seed=%d 混乱宠攻击了 %d 次（事件=%+v）", seed, n, ev)
		}
	}
	if hits == 0 {
		t.Fatal("应至少观察到混乱宠出手")
	}
	if doubles > 0 {
		t.Fatalf("混乱宠双动 %d/%d", doubles, hits)
	}
}

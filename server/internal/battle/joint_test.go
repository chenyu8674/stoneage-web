package battle

import (
	"testing"

	"sa/server/internal/data"
)

func TestMarkJointAndAttack(t *testing.T) {
	var hit bool
	for seed := uint64(1); seed < 800 && !hit; seed++ {
		b := New(rnd(seed))
		p := &Fighter{Slot: 0, Player: true, HP: 100, MaxHP: 100,
			FixAtk: 80, Atk: 80, FixDef: 20, Def: 20, FixQuick: 10, Quick: 10, Level: 20}
		pet := &Fighter{Slot: 5, Pet: true, HP: 80, MaxHP: 80,
			FixAtk: 70, Atk: 70, FixDef: 20, Def: 20, FixQuick: 10, Quick: 10, Level: 20, Loyalty: 100}
		en := &Fighter{Slot: 10, HP: 800, MaxHP: 800,
			FixAtk: 30, Atk: 30, FixDef: 10, Def: 10, FixQuick: 200, Quick: 200, Level: 30}
		b.F[0], b.F[5], b.F[10] = p, pet, en

		ev := b.Resolve(map[int]Command{
			0:  {Kind: Attack, Target: 10},
			5:  {Kind: Attack, Target: 10},
			10: {Kind: Guard},
		})
		var joint []Event
		for _, e := range ev {
			if e.Joint {
				joint = append(joint, e)
			}
		}
		if len(joint) < 2 {
			continue
		}
		hit = true
		for i, e := range joint {
			if e.Target != 10 {
				t.Fatalf("合击目标应为 10：%+v", e)
			}
			if e.Guardian != -1 {
				t.Fatalf("合击不应有守护：%+v", e)
			}
			if e.Result == Dodge {
				t.Fatalf("合击不应闪避：%+v", e)
			}
			if i < len(joint)-1 && !e.Combo {
				t.Fatalf("合击非最后一下应 Combo：%+v", e)
			}
			if i == len(joint)-1 && e.Combo {
				t.Fatalf("合击最后一下不应 Combo：%+v", e)
			}
		}
	}
	if !hit {
		t.Fatal("800 个种子仍未触发合击")
	}
}

func TestJointNoThrowWeapon(t *testing.T) {
	for seed := uint64(1); seed < 200; seed++ {
		b := New(rnd(seed))
		p := &Fighter{Slot: 0, Player: true, HP: 100, MaxHP: 100, Weapon: data.ItemBow,
			FixAtk: 80, Atk: 80, FixDef: 20, Def: 20, FixQuick: 10, Quick: 10, Level: 20}
		pet := &Fighter{Slot: 5, Pet: true, HP: 80, MaxHP: 80,
			FixAtk: 70, Atk: 70, FixDef: 20, Def: 20, FixQuick: 10, Quick: 10, Level: 20, Loyalty: 100}
		en := &Fighter{Slot: 10, HP: 800, MaxHP: 800,
			FixAtk: 30, Atk: 30, FixDef: 10, Def: 10, FixQuick: 200, Quick: 200, Level: 30}
		b.F[0], b.F[5], b.F[10] = p, pet, en
		ev := b.Resolve(map[int]Command{
			0:  {Kind: Attack, Target: 10},
			5:  {Kind: Attack, Target: 10},
			10: {Kind: Guard},
		})
		for _, e := range ev {
			if e.Joint {
				t.Fatalf("投掷武器不应合击 seed=%d：%+v", seed, ev)
			}
		}
	}
}

func TestJointAttackDirect(t *testing.T) {
	b := New(rnd(1))
	p := &Fighter{Slot: 0, Player: true, HP: 100, MaxHP: 100, Atk: 80, Def: 20, Quick: 10, Level: 20}
	pet := &Fighter{Slot: 5, Pet: true, HP: 80, MaxHP: 80, Atk: 70, Def: 20, Quick: 10, Level: 20}
	en := &Fighter{Slot: 10, HP: 500, MaxHP: 500, Atk: 30, Def: 10, Quick: 10, Level: 30}
	b.F[0], b.F[5], b.F[10] = p, pet, en
	var ev []Event
	b.jointAttack([]int{0, 5}, 10, &ev)
	if len(ev) != 2 || !ev[0].Joint || !ev[1].Joint {
		t.Fatalf("应两下合击：%+v", ev)
	}
	if !ev[0].Combo || ev[1].Combo {
		t.Fatalf("Combo 标记不对：%+v", ev)
	}
	if en.HP >= 500 {
		t.Fatalf("应扣血，HP=%d", en.HP)
	}
}

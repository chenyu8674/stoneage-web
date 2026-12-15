package battle

import (
	"testing"

	"sa/server/internal/data"
)

func TestJointIgnoresEnemyGuardBetween(t *testing.T) {
	na := &data.Skill{ID: 1, Name: "攻击", Func: "PETSKILL_NormalAttack", Field: 1, Target: 6}
	b := New(rnd(1))
	p := &Fighter{Slot: 0, Player: true, HP: 100, MaxHP: 100, Weapon: -1}
	pet := &Fighter{Slot: 5, Pet: true, HP: 80, MaxHP: 80, Weapon: -1, Loyalty: 100}
	pet.Skills[0] = na
	en := &Fighter{Slot: 10, HP: 100, MaxHP: 100, Weapon: -1}
	b.F[0], b.F[5], b.F[10] = p, pet, en

	slots := []int{0, 10, 5}
	cmds := map[int]Command{
		0:  {Kind: Attack, Target: 10},
		5:  {Kind: Attack, Target: 10, Skill: na},
		10: {Kind: Guard},
	}
	for i, c := range cmds {
		cmds[i] = b.setup(b.F[i], c)
	}
	j := b.markJoint(slots, cmds)
	if j[0] == 0 || j[5] == 0 || j[0] != j[5] {
		t.Fatalf("敌方防御插队应仍合击：%v", j)
	}
}

func TestJointBrokenByEnemyContinuationAttack(t *testing.T) {
	na := &data.Skill{ID: 1, Name: "攻击", Func: "PETSKILL_NormalAttack", Field: 1, Target: 6}
	cont := &data.Skill{ID: 13, Name: "五段攻击", Func: "PETSKILL_ContinuationAttack", Field: 1, Target: 6, Option: "5"}
	b := New(rnd(2))
	p := &Fighter{Slot: 0, Player: true, HP: 100, MaxHP: 100, Weapon: -1}
	pet := &Fighter{Slot: 5, Pet: true, HP: 80, MaxHP: 80, Weapon: -1, Loyalty: 100}
	pet.Skills[0] = na
	en := &Fighter{Slot: 10, HP: 100, MaxHP: 100, Weapon: -1}
	b.F[0], b.F[5], b.F[10] = p, pet, en

	slots := []int{0, 10, 5}
	cmds := map[int]Command{
		0:  {Kind: Attack, Target: 10},
		5:  {Kind: Attack, Target: 10, Skill: na},
		10: {Kind: Attack, Target: 0, Skill: cont},
	}
	for i, c := range cmds {
		cmds[i] = b.setup(b.F[i], c)
	}
	j := b.markJoint(slots, cmds)
	if j[0] != 0 && j[5] != 0 && j[0] == j[5] {
		t.Fatalf("敌方五段攻击插队应拆合击：%v cmds=%+v", j, cmds)
	}
}

func TestJointPetNormalAttackSkill(t *testing.T) {
	na := &data.Skill{ID: 1, Name: "攻击", Func: "PETSKILL_NormalAttack", Field: 1, Target: 6}
	hits := 0
	for seed := uint64(1); seed <= 50; seed++ {
		b := New(rnd(seed))
		p := &Fighter{Slot: 0, Player: true, HP: 100, MaxHP: 100,
			FixAtk: 80, Atk: 80, FixDef: 20, Def: 20, FixQuick: 50, Quick: 50, Level: 50, Weapon: -1}
		pet := &Fighter{Slot: 5, Pet: true, HP: 80, MaxHP: 80,
			FixAtk: 70, Atk: 70, FixDef: 20, Def: 20, FixQuick: 50, Quick: 50, Level: 50, Loyalty: 100, Weapon: -1}
		pet.Skills[0] = na
		en := &Fighter{Slot: 10, HP: 5000, MaxHP: 5000,
			FixAtk: 10, Atk: 10, FixDef: 10, Def: 10, FixQuick: 1, Quick: 1, Level: 1}
		b.F[0], b.F[5], b.F[10] = p, pet, en
		ev := b.Resolve(map[int]Command{
			0:  {Kind: Attack, Target: 10},
			5:  {Kind: Attack, Target: 10, Skill: na},
			10: {Kind: Guard},
		})
		n := 0
		for _, e := range ev {
			if e.Joint {
				n++
			}
		}
		if n >= 2 {
			hits++
		}
	}
	if hits != 50 {
		t.Fatalf("人宠同目标普攻应每局合击，实际 %d/50", hits)
	}
}

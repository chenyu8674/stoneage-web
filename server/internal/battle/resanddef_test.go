package battle

import (
	"testing"

	"sa/server/internal/data"
)

func TestMagicResAndDefSetsAbsorb(t *testing.T) {
	b := New(rnd(1))
	p := player(0)
	pet := &Fighter{Slot: 5, Name: "pet", Level: 1, HP: 0, MaxHP: 100, Atk: 1, Def: 1, Quick: 1, Pet: true, Attr: [4]int{50, 0, 0, 0}}
	b.Add(p)
	b.Add(pet)
	e := foe(EnemySlot(0))
	b.Add(e)

	m := &data.Magic{Name: "复活光精灵 Lv1", Func: "MAGIC_ResAndDef", Option: "100 吸 turn 1"}
	var ev []Event
	b.castMagic(p, Command{Kind: Magic, Magic: m, Target: 5, MP: 1}, &ev)

	if pet.HP <= 0 {
		t.Fatalf("应复活：hp=%d events=%+v", pet.HP, ev)
	}
	if pet.Absorb != 1 {
		t.Fatalf("应有光之精灵吸收 1 次：Absorb=%d Reflect=%d Vanish=%d events=%+v", pet.Absorb, pet.Reflect, pet.Vanish, ev)
	}
	hit := false
	for _, x := range ev {
		if x.Result == MagicHit && x.Barrier && x.Absorb == 1 {
			hit = true
		}
	}
	if !hit {
		t.Fatalf("应有光镜守 MagicHit 事件：%+v", ev)
	}
}

func TestItemResAndDefSetsAbsorb(t *testing.T) {
	b := New(rnd(2))
	p := player(0)
	pet := &Fighter{Slot: 5, Name: "pet", Level: 1, HP: 0, MaxHP: 100, Atk: 1, Def: 1, Quick: 1, Pet: true}
	b.Add(p)
	b.Add(pet)

	var ev []Event
	b.useItem(p, Command{Kind: UseItem, ItemFunc: "ITEM_ResAndDef", ItemArg: "100 吸 turn 1", ItemName: "真诚的眼泪", Target: 5}, &ev)

	if pet.HP <= 0 {
		t.Fatalf("应复活：hp=%d events=%+v", pet.HP, ev)
	}
	if pet.Absorb != 1 {
		t.Fatalf("道具复活光应有吸收 1 次：Absorb=%d events=%+v", pet.Absorb, ev)
	}
}

// 复活光精灵后，下一击物理攻击应被吸收并回血。
func TestResAndDefAbsorbOnHit(t *testing.T) {
	b := New(rnd(9))
	p := player(0)
	p.Quick = 1000
	pet := &Fighter{Slot: 5, Name: "pet", Level: 1, HP: 0, MaxHP: 500, Atk: 1, Def: 1, Quick: 1, Pet: true, Loyalty: 100}
	b.Add(p)
	b.Add(pet)
	e := &Fighter{Slot: EnemySlot(0), Name: "e", Level: 10, HP: 5000, MaxHP: 5000, Atk: 80, Def: 1, Quick: 1,
		Tactics: "at:1;1;1", Base: [4]float64{2000, 1500, 100, 100}}
	b.Add(e)

	m := &data.Magic{Name: "复活光精灵 Lv1", Func: "MAGIC_ResAndDef", Option: "100 吸 turn 1"}
	ev := b.Resolve(map[int]Command{
		0: {Kind: Magic, Magic: m, Target: 5, MP: 1},
	})
	if pet.HP <= 0 || pet.Absorb != 1 {
		t.Fatalf("复活后应有吸收：hp=%d absorb=%d ev=%+v", pet.HP, pet.Absorb, ev)
	}

	before := pet.HP
	hit, _ := b.attackOnce(e, pet, attackOpts{}, false)
	if hit.Result != Absorbed {
		t.Fatalf("应吸收物理攻击：got=%q absorb=%d hp %d->%d hit=%+v", hit.Result, pet.Absorb, before, pet.HP, hit)
	}
	if pet.HP < before {
		t.Fatalf("吸收应回血：%d -> %d", before, pet.HP)
	}
	if pet.Absorb != 0 {
		t.Fatalf("吸收次数应用完：%d", pet.Absorb)
	}
}

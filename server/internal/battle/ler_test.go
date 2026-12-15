package battle

import (
	"os"
	"testing"

	"sa/server/internal/data"
)

func loadBattleData(t *testing.T) *data.BattleData {
	t.Helper()
	const dir = "../../../gamedata"
	if _, err := os.Stat(dir); err != nil {
		t.Skip("没有原版数据")
	}
	bd, err := data.LoadBattle(dir)
	if err != nil {
		t.Fatal(err)
	}
	return bd
}

func TestLerBossMorphHalfHP(t *testing.T) {
	bd := loadBattleData(t)
	for _, id := range []int{2535, 2534, 2510} {
		if bd.Enemies[id] == nil {
			t.Fatalf("missing enemy %d", id)
		}
	}
	b := New(rnd(1))
	b.MakeEnemy = func(enemyID, level, slot int) *Fighter {
		en := bd.Enemies[enemyID]
		tp := bd.Temps[en.TempNo]
		return NewEnemy(EnemySpec{Enemy: en, Temp: tp, Level: level}, slot, bd.Skills, b.Rnd)
	}
	slot := EnemySlot(0)
	ler := b.MakeEnemy(2535, 150, slot)
	b.Add(player(0))
	b.Add(ler)

	ler.HP = ler.MaxHP / 2
	var ev []Event
	b.tryLerBossMorph(ler, &ev)
	if len(ev) != 1 || ev[0].Kind != Morph {
		t.Fatalf("2535 half HP should morph: %+v", ev)
	}
	n := b.F[slot]
	if n.Seed == nil || n.Seed.EnemyID != 2534 || n.Level != 200 {
		t.Fatalf("expect 2534 lv200, got id=%v lv=%d", n.Seed, n.Level)
	}
	if n.Sprite != 101814 {
		t.Fatalf("sprite want 101814 got %d", n.Sprite)
	}
	if n.HP != n.MaxHP || n.HP <= 0 {
		t.Fatalf("morphed form should be full HP: %d/%d", n.HP, n.MaxHP)
	}
	if ev[0].Skill == "" || ev[0].Att == "" {
		t.Fatalf("morph should have skill banner and shout: skill=%q att=%q", ev[0].Skill, ev[0].Att)
	}
	if ev[0].Skill != "魔化变身" {
		t.Fatalf("first morph skill want 魔化变身 got %q", ev[0].Skill)
	}

	n.HP = n.MaxHP / 2
	ev = nil
	b.tryLerBossMorph(n, &ev)
	if len(ev) != 1 || ev[0].Kind != Morph {
		t.Fatalf("2534 half HP should morph: %+v", ev)
	}
	n2 := b.F[slot]
	if n2.Seed == nil || n2.Seed.EnemyID != 2510 || n2.Level != 250 {
		t.Fatalf("expect 2510 lv250, got id=%v lv=%d", n2.Seed, n2.Level)
	}
	if n2.Sprite != 101815 {
		t.Fatalf("sprite want 101815 got %d", n2.Sprite)
	}
	if ev[0].Skill != "究极变身" || ev[0].Att == "" {
		t.Fatalf("second morph skill/shout: skill=%q att=%q", ev[0].Skill, ev[0].Att)
	}

	n2.HP = n2.MaxHP / 2
	ev = nil
	b.tryLerBossMorph(n2, &ev)
	if len(ev) != 0 {
		t.Fatalf("2510 should not morph further: %+v", ev)
	}
}

func TestLerBossMorphFromLethal(t *testing.T) {
	bd := loadBattleData(t)
	b := New(rnd(3))
	b.MakeEnemy = func(enemyID, level, slot int) *Fighter {
		en := bd.Enemies[enemyID]
		tp := bd.Temps[en.TempNo]
		return NewEnemy(EnemySpec{Enemy: en, Temp: tp, Level: level}, slot, bd.Skills, b.Rnd)
	}
	slot := EnemySlot(0)
	ler := b.MakeEnemy(2535, 100, slot)
	atk := player(0)
	atk.Atk, atk.Level, atk.Quick = 1_000_000, 200, 999
	ler.Def = 0
	b.Add(atk)
	b.Add(ler)

	// Simulate a lethal hit that would end the fight without morph.
	ler.HP = 0
	var ev []Event
	ev = append(ev, Event{Actor: atk.Slot, Kind: Attack, Target: slot, Dead: true, HP: 0, Guardian: -1})
	b.tryLerBossMorph(ler, &ev)
	if over, _ := b.Over(); over {
		t.Fatal("battle should not end after first-form lethal morph")
	}
	n := b.F[slot]
	if n == nil || !n.Alive() || n.Seed.EnemyID != 2534 {
		t.Fatalf("should be alive 2534 after morph, got id=%v alive=%v", n.Seed, n != nil && n.Alive())
	}
	if len(ev) < 2 || ev[len(ev)-1].Kind != Morph {
		t.Fatalf("expect morph event after lethal hit: %+v", ev)
	}
}

func TestLerBossNoMorphAboveHalf(t *testing.T) {
	b := New(rnd(4))
	called := false
	b.MakeEnemy = func(enemyID, level, slot int) *Fighter {
		called = true
		return nil
	}
	f := &Fighter{Slot: EnemySlot(0), HP: 60, MaxHP: 100, Seed: &PetSeed{EnemyID: 2535}}
	b.Add(f)
	var ev []Event
	b.tryLerBossMorph(f, &ev)
	if called || len(ev) != 0 {
		t.Fatalf("above half should not morph")
	}
}

func TestLerBossMorphKeepsCharge(t *testing.T) {
	bd := loadBattleData(t)
	b := New(rnd(9))
	b.MakeEnemy = func(enemyID, level, slot int) *Fighter {
		en := bd.Enemies[enemyID]
		tp := bd.Temps[en.TempNo]
		return NewEnemy(EnemySpec{Enemy: en, Temp: tp, Level: level}, slot, bd.Skills, b.Rnd)
	}
	slot := EnemySlot(0)
	ler := b.MakeEnemy(2535, 150, slot)
	ler.HP = ler.MaxHP / 2
	b.Add(player(0))
	b.Add(ler)
	ler.charge, ler.chargeP = 0, 90 // after Add (Add clears charge to -1)
	var ev []Event
	b.tryLerBossMorph(ler, &ev)
	n := b.F[slot]
	if n == nil || n.Seed == nil || n.Seed.EnemyID != 2534 {
		t.Fatalf("expect morph to 2534: %+v", n)
	}
	if n.charge != 0 || n.chargeP != 90 {
		t.Fatalf("morph should keep charge for 突击 release: charge=%d p=%d", n.charge, n.chargeP)
	}
}

func TestLerBossMorphViaResolve(t *testing.T) {
	bd := loadBattleData(t)
	b := New(rnd(7))
	b.MakeEnemy = func(enemyID, level, slot int) *Fighter {
		en := bd.Enemies[enemyID]
		tp := bd.Temps[en.TempNo]
		return NewEnemy(EnemySpec{Enemy: en, Temp: tp, Level: level}, slot, bd.Skills, b.Rnd)
	}
	slot := EnemySlot(0)
	ler := b.MakeEnemy(2535, 150, slot)
	atk := player(0)
	atk.Atk, atk.Level, atk.Quick = 50_000, 200, 999
	ler.Def, ler.Quick, ler.Tactics = 0, 1, "gu:1"
	// Already at half: any Resolve act should scan and morph even if the hit misses.
	ler.HP = ler.MaxHP / 2
	b.Add(atk)
	b.Add(ler)

	ev := b.Resolve(map[int]Command{atk.Slot: {Kind: Attack, Target: slot}})
	got := false
	for _, e := range ev {
		if e.Kind == Morph {
			got = true
			break
		}
	}
	if !got {
		t.Fatalf("Resolve with Ler at half HP should emit morph: %+v", ev)
	}
	n := b.F[slot]
	if n == nil || n.Seed == nil || n.Seed.EnemyID != 2534 {
		t.Fatalf("expect 2534 after Resolve morph, got %+v", n)
	}
}

package battle

// Ler final-battle half-HP morph: 2535 -> 2534 -> 2510
// Levels: LV150 -> LV200 -> LV250 (enemy 2510 = 魔化雷尔, temp 1160 / sprite 101815).

const Morph Kind = "morph" // Name/Sprite/Level/HP/MaxHP; Skill=banner, Att=shout

type lerBossPhase struct {
	NextID int
	Level  int    // absolute level of the next form
	Skill  string // showSkill banner
	Say    string // chat shout (Event.Att)
}

var lerBossMorph = map[int]lerBossPhase{
	2535: {
		NextID: 2534, Level: 200,
		Skill: "魔化变身",
		Say: "哈哈哈……有意思，我要认真起来了！",
	},
	2534: {
		NextID: 2510, Level: 250,
		Skill: "究极变身",
		Say: "可恶！让你见识一下真正的我！艾巴登大人，赐予我魔界的力量吧！",
	},
}

func (b *Battle) scanLerBossMorph(ev *[]Event) {
	if b.MakeEnemy == nil {
		return
	}
	for _, f := range b.F {
		b.tryLerBossMorph(f, ev)
	}
}

func (b *Battle) tryLerBossMorph(d *Fighter, ev *[]Event) {
	if d == nil || !d.Enemy() || d.Seed == nil || b.MakeEnemy == nil {
		return
	}
	phase, ok := lerBossMorph[d.Seed.EnemyID]
	if !ok {
		return
	}
	if d.MaxHP <= 0 || d.HP*2 > d.MaxHP {
		return
	}
	nf := b.MakeEnemy(phase.NextID, phase.Level, d.Slot)
	if nf == nil {
		return
	}
	// Keep charge / earth-round mid-skill so a half-HP morph does not cancel 突击 release.
	nf.charge, nf.chargeP = d.charge, d.chargeP
	nf.hidden, nf.earthT, nf.earthN, nf.earthP = d.hidden, d.earthT, d.earthN, d.earthP
	nf.com = d.com // 保留本回合行动类型，否则变身后 com 空值会影响反击判定
	nf.Flown, nf.Escaped, nf.KilledBy, nf.KilledRide = false, false, -1, false
	nf.ultimate = 0
	b.F[d.Slot] = nf
	*ev = append(*ev, Event{
		Actor: d.Slot, Kind: Morph, Target: -1, Guardian: -1,
		Skill: phase.Skill, Att: phase.Say, Name: nf.Name, Sprite: nf.Sprite, Level: nf.Level,
		HP: nf.HP, MaxHP: nf.MaxHP, Status: nf.Status(),
	})
}

package battle

// 官服多人合击（battle.c ComboCheck / BATTLE_Combo）：
// 出手序上同边、普攻同一目标、非投掷时合成合击；合击不闪避、不当守护挡。
// 敌方插队：仅「回合姿态 / 不能动」不拆链（防御、待机、不防守战法、麻痹睡眠等）；
// 敌人普攻或五段等出手仍会打断。

// markJoint 在出手序上扫描，回传 slot → 合击组号（0 表示不合击）。
// 组号从 1 起；只有至少两人成组时才会写入。
func (b *Battle) markJoint(slots []int, cmds map[int]Command) map[int]int {
	out := map[int]int{}
	start := -1
	oldEnemy, oldSide := -3, -3
	comboID := 0
	for i, slot := range slots {
		f := b.F[slot]
		c := cmds[slot]
		enemy := b.jointTarget(f, c)
		side := f.Side()
		move := f.Alive() && f.canMove()
		isAtk := jointNormal(c) && !f.throwing() && enemy >= 0 && f.status[StConfusion] <= 0 && move
		per := 100 // 玩家/宠：合击引线 100%（测试/体验）；敌人 20%
		if !f.Player && !f.Pet {
			per = 20
		}
		if start != -1 {
			if !isAtk {
				// 敌方姿态/不能动：跳过；敌方出手（五段等）或我方插队：拆链
				if side != oldSide && jointPassThrough(f, c) {
					continue
				}
				start = -1
				oldSide = side
			} else if enemy != oldEnemy || side != oldSide {
				start = -1
				oldSide = side
			} else {
				out[slots[start]] = comboID
				out[slot] = comboID
			}
		}
		if start == -1 {
			if isAtk && b.randi(1, 100) <= per {
				start = i
				oldEnemy, oldSide = enemy, side
				comboID++
			}
		}
	}
	return out
}

// jointPassThrough：插在合击链中间可忽略的行动——回合开始就定下的姿态，或根本动不了。
// 同类还有：蓄力等待中（charge>0，本回合只亮「蓄力中」）、已钻地（hidden）。
// 不含：普攻、五段/技能攻击、咒术、道具、逃跑、地球一周钻出等主动出手。
func jointPassThrough(f *Fighter, c Command) bool {
	if f == nil || !f.Alive() || !f.canMove() || f.hidden || f.charge > 0 {
		return true
	}
	switch c.Kind {
	case Guard, None, NoGuard:
		return true
	default:
		return false
	}
}

// jointNormal：人物普攻（无 Skill）或宠物「攻击」技能（PETSKILL_NormalAttack）。
func jointNormal(c Command) bool {
	if c.Kind != Attack {
		return false
	}
	if c.Skill == nil {
		return true
	}
	return c.Skill.Func == "PETSKILL_NormalAttack"
}

// jointTarget 解析普攻目标（与出手时一致）；无效时 -1。
func (b *Battle) jointTarget(f *Fighter, c Command) int {
	if !jointNormal(c) {
		return -1
	}
	// 指定格位时直接用，避免重复 pickTarget 造成抖动
	if c.Target >= 0 && c.Target < Slots {
		t := b.F[c.Target]
		if t != nil && t.Alive() && !t.hidden && c.Target != f.Slot {
			return c.Target
		}
	}
	t := b.pickTarget(f, c.Target)
	if t == nil {
		return -1
	}
	return t.Slot
}

// jointAttack 是 BATTLE_Combo：slots 按出手序，打同一 defNo。
// 回传参与合击的格位。先手打死目标时，后面的人仍发 0 伤合击事件（一起跑、挨个播），避免合击被拆成单人攻击。
func (b *Battle) jointAttack(slots []int, defNo int, ev *[]Event) []int {
	first := len(*ev)
	var hit []int
	for _, slot := range slots {
		a := b.F[slot]
		if !a.Alive() || !a.canMove() {
			continue
		}
		d := b.F[defNo]
		if d == nil || d.hidden {
			break
		}
		if !d.Alive() {
			*ev = append(*ev, Event{
				Actor: a.Slot, Kind: Attack, Target: defNo,
				Result: Normal, Damage: 0, HP: 0, Dead: true,
				Joint: true, Guardian: -1, Skill: "合击", ActorHP: a.HP,
			})
			a.com = Attack
			hit = append(hit, slot)
			continue
		}
		e, _ := b.attackOnce(a, d, attackOpts{joint: true, noCounter: true, hits: 1}, false)
		e.Joint = true
		e.Guardian = -1
		e.Skill = "合击"
		*ev = append(*ev, e)
		a.com = Attack
		hit = append(hit, slot)
	}
	n := len(hit)
	if n == 1 {
		(*ev)[first].Joint = false
		(*ev)[first].Skill = ""
	} else if n >= 2 {
		for i := first; i < len(*ev)-1; i++ {
			(*ev)[i].Combo = true
		}
	}
	return hit
}

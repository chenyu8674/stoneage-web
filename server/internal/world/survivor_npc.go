package world

// 幸存者层内简易 NPC：准备区↔战斗区传送、开战前放弃（对话）。

import (
	"sa/server/internal/data"
	"sa/server/internal/proto"
)

const (
	survNPCFightGate = "surv_to_fight"
	survNPCPrepGate  = "surv_to_prep"
	survNPCAbandon   = "surv_abandon"
	survNPCReward    = "surv_reward" // S3 预留
)

// spawnSurvivorLayerNPCs 按当前局阶段刷本层互动点（先清同层旧幸存者 NPC）。
func (w *World) spawnSurvivorLayerNPCs(e *entity) {
	if e == nil || !e.char.Survivor {
		return
	}
	w.clearSurvivorNPCs()
	run, ok := w.sruns.Get(e.char.AccountID)
	phase := RunPhasePrep
	if ok {
		phase = run.Phase
	}
	switch phase {
	case RunPhasePrep:
		// 右下出生 → 左上推进：准备区出口在左上；战斗区入口在右下、主敌在左上
		w.addSurvivorNPC(SurvivorPrepFloor, survivorGateX, survivorGateY, "通往战斗区", survNPCFightGate, 100000)
		w.addSurvivorNPC(SurvivorFightFloor, survivorSpawnX-2, survivorSpawnY, "返回准备区", survNPCPrepGate, 100000)
		w.addSurvivorNPC(SurvivorFightFloor, survivorSpawnX, survivorSpawnY-2, "放弃并退局", survNPCAbandon, 100020)
		w.addSurvivorNPC(SurvivorFightFloor, survivorBossX, survivorBossY, "本层挑战（即将开放）", "surv_boss_stub", 100040)
	case RunPhasePostWin:
		// 胜后奖励员出现在左上前线
		w.addSurvivorNPC(e.floor, survivorBossX, survivorBossY, "奖励员", survNPCReward, 100060)
	default:
		// fight 中不刷放弃/商人
	}
}

func (w *World) clearSurvivorNPCs() {
	for _, fl := range []int{SurvivorPrepFloor, SurvivorFightFloor} {
		m := w.floors[fl]
		if m == nil {
			continue
		}
		for id, o := range m {
			if o != nil && o.kind == "npc" && o.npc != nil && isSurvivorNPC(o.npc) {
				delete(m, id)
				delete(w.players, id) // 安全：NPC 不在 players
				for _, p := range w.players {
					if p.visible[id] {
						delete(p.visible, id)
						p.client.Send(&proto.ObjDisappear{IDs: []int{id}})
					}
				}
			}
		}
	}
}

func isSurvivorNPC(n *data.NPC) bool {
	if n == nil {
		return false
	}
	switch n.Function {
	case survNPCFightGate, survNPCPrepGate, survNPCAbandon, survNPCReward, "surv_boss_stub":
		return true
	default:
		return false
	}
}

func (w *World) addSurvivorNPC(floor, x, y int, name, fn string, sprite int) {
	ensureSurvivorFloors(w.game)
	id := w.nextSurvivorNPCID()
	n := &data.NPC{Name: name, Sprite: sprite, Floor: floor, Dir: 0, Function: fn}
	e := &entity{id: id, kind: "npc", name: name, sprite: sprite, floor: floor, x: x, y: y, dir: 0, npc: n}
	if w.floors[floor] == nil {
		w.floors[floor] = map[int]*entity{}
	}
	w.floors[floor][id] = e
}

func (w *World) nextSurvivorNPCID() int {
	// 避开原版 npcIDBase 段：用更高段
	const base = 2_000_000
	id := base
	for {
		used := false
		for _, m := range w.floors {
			if m[id] != nil {
				used = true
				break
			}
		}
		if !used {
			return id
		}
		id++
	}
}

// survivorNPCTalk 处理幸存者专用地图 NPC 对话。
func (w *World) survivorNPCTalk(p, n *entity) bool {
	if p == nil || n == nil || n.npc == nil || !isSurvivorNPC(n.npc) {
		return false
	}
	if !p.char.Survivor {
		w.sysMsg(p, "只有幸存者角色可以使用。", colorYellow)
		return true
	}
	switch n.npc.Function {
	case survNPCFightGate:
		fl, x, y := FightSpawn()
		w.placeOnFloor(p, fl, x, y, p.dir)
		w.sysMsg(p, "已进入战斗区。开战前可找「放弃并退局」。", colorWhite)
	case survNPCPrepGate:
		fl, x, y := SurvivorSpawn()
		w.placeOnFloor(p, fl, x, y, p.dir)
		w.sysMsg(p, "已返回准备区。", colorWhite)
	case survNPCAbandon:
		if w.sruns == nil {
			return true
		}
		if err := w.sruns.Abandon(p.char.AccountID); err != nil {
			w.sysMsg(p, "现在不能放弃："+err.Error(), colorYellow)
			return true
		}
		// 退局后仍留在幸存者地图区，立刻开下一局空白
		if _, err := w.sruns.Start(p.char.AccountID); err != nil {
			w.sysMsg(p, "重新开局失败："+err.Error(), colorYellow)
			return true
		}
		p.char.Level = SurvivorStartLevel
		p.char.Gold, p.char.Items, p.char.Pets = 0, "", ""
		p.inv = parseInventory("")
		p.pets = parsePets("")
		fl, x, y := SurvivorSpawn()
		w.placeOnFloor(p, fl, x, y, p.dir)
		w.spawnSurvivorLayerNPCs(p)
		w.sendInventory(p)
		w.sendPets(p)
		w.sysMsg(p, "已放弃本局（未补发徽章）。新的一局已开始。", colorWhite)
	case survNPCReward:
		w.sysMsg(p, "奖励员领奖将在后续版本开放。", colorYellow)
	case "surv_boss_stub":
		w.sysMsg(p, "本层战斗即将开放，请稍候。", colorYellow)
	}
	return true
}

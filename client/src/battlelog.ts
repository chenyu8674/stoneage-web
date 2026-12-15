// 战斗记录：把一组 BattleEvent 压成一行，随动画推进写入「战斗记录」页
// 配色：
//   灰  — 未命中 / 闪避 / 失败 / 防御住 / 守之精灵抵消 / 吸收 等实际无伤害或未生效
//   金  — 我方对敌方的成功行为（伤害、击倒、敌方减益等）
//   红  — 敌方对我方的成功行为
//   青  — 治疗 / 复活 / 变身 / 战场属性等（统一 FONT.AQUA）
//   黑  — 喊话（变身台词等，与其它记录区分）
//   其它保持原色（见各 case 的 fallback）

import type { BattleEvent } from "./proto.gen.ts"
import { FONT, SYS } from "./ui.ts"

const STATUS_NAME = ["", "中毒", "麻痹", "睡眠", "石化", "酒醉", "混乱", "虚弱", "剧毒", "魔障", "沉默"]
const FIELD_NAME = ["", "地属性", "水属性", "火属性", "风属性"]
const STAT_NAME: Record<number, string> = { 37: "回避", 38: "攻击", 39: "防御", 40: "敏捷" }

/** 金色：我方成功（沿用战斗黄） */
const GOLD = FONT.YELLOW
/** 青色：治疗与其它青色用途统一 */
const CYAN = FONT.AQUA
/** 黑色：喊话 */
export const SHOUT_COLOR = SYS.BLACK

export type BattleLogLine = { text: string; color: string }
export type SideFn = (slot: number) => boolean // true = 我方（含己方宠物）

function who(nameOf: (slot: number) => string, slot: number): string {
    if (slot < 0) return "？"
    return nameOf(slot) || `单位${slot}`
}

function skillOf(e: BattleEvent, fallback = "攻击"): string {
    return (e.skill && e.skill.trim()) || fallback
}

function allyOf(mine: SideFn | undefined, slot: number): boolean {
    if (!mine) return slot >= 0 && slot < 10
    return mine(slot)
}

/** 单次命中：灰 / 治疗 / 成功（再按施放者阵营上色） / 保持 */
type Tone = "gray" | "heal" | "ok" | "keep"

/** 仅造成 ≤1 点（含骑宠 ≤1）且未击倒/击飞、也未成功上状态：当无效。
 *  e.ok：服务端在本下成功附加异常时置真（不能靠 e.status，那是目标当前快照）。 */
function isScratchHit(e: BattleEvent): boolean {
    if (e.dead || e.fly > 0 || e.ok) return false
    if (e.damage < 0) return false
    const dmg = Math.max(0, e.damage | 0)
    const pet = Math.max(0, e.petDamage | 0)
    return dmg <= 1 && pet <= 1
}

function hitTone(e: BattleEvent): Tone {
    switch (e.result) {
        case "heal":
        case "revive":
            return "heal"
        case "dodge":
        case "miss":
        case "fail":
        case "guard":
        case "vanish":
        case "absorb":
            return "gray"
        case "reflect":
            // 反弹伤到施放者：算对方成功，走 ok（由 actor 阵营取反在 pickColor 处理）
            return "ok"
        case "hit":
            // 加减益 / 光镜守：result=hit 且 barrier 才是本下施加的守护
            if (e.damage < 0 || (e.petDamage > 0 && e.damage <= 0 && !e.barrier)) return "heal"
            if (e.barrier || e.ok) return "ok"
            if (e.damage > 0 || e.petDamage > 0) return isScratchHit(e) ? "gray" : "ok"
            // 纯加减益成功（无伤害文案）保持
            return "keep"
        case "critical":
        case "normal":
            if (e.ok) return "ok"
            return isScratchHit(e) ? "gray" : "ok"
        default:
            if (e.damage < 0) return "heal"
            if (e.dead || e.fly > 0 || e.ok) return "ok"
            if (e.damage > 0 || e.petDamage > 0) return isScratchHit(e) ? "gray" : "ok"
            if (e.mpDamage > 0 && e.damage <= 0) return "ok"
            // 0 伤害攻击（撕裂伤口打满血等）→ 灰
            if (e.kind === "attack" || e.kind === "counter" || e.joint
                || e.kind === "magic" || e.kind === "item") return "gray"
            return "keep"
    }
}

/** 一组事件定一行颜色；fallback 为「其它保持现状」的原色 */
function pickColor(group: BattleEvent[], mine: SideFn | undefined, fallback: string): string {
    const e0 = group[0]
    if (!e0) return fallback

    // 专类治疗
    if (e0.kind === "heal" || e0.kind === "revive") return CYAN

    const tones = group.map(hitTone)
    const hasHeal = tones.includes("heal") || group.some((x) => x.kind === "heal" || x.kind === "revive" || x.damage < 0)
    const hasOk = tones.includes("ok")
    const hasGray = tones.includes("gray")
    // 多段 / 合击：全部是未生效或仅 1 点伤害 → 整行灰色
    const onlyGray = tones.length > 0 && tones.every((t) => t === "gray")
    const onlyHealOrKeep = tones.every((t) => t === "heal" || t === "keep") && hasHeal

    if (onlyGray) return FONT.GRAY
    if (onlyHealOrKeep || (hasHeal && !hasOk && !hasGray)) return CYAN
    if (hasHeal && !hasOk) return CYAN

    // 捕捉 / 逃跑 / 偷 / 带走：失败灰，成功按阵营
    if (e0.kind === "capture" || e0.kind === "escape" || e0.kind === "steal" || e0.kind === "abduct") {
        if (!e0.ok) return FONT.GRAY
        // 成功色留给各自 fallback（紫/青/黄），除非是对敌伤害类——这里保持 fallback
        return fallback
    }

    const offensive = e0.kind === "attack" || e0.kind === "counter" || e0.joint
        || e0.kind === "magic" || e0.kind === "item"
    if (hasOk || (offensive && !onlyGray)) {
        // 全员无效 / 全 1 点 / 0 伤已在 onlyGray 或下方处理；有真正成功则按施放者阵营
        const allReflect = group.every((x) => x.result === "reflect")
        const actorMine = allyOf(mine, e0.actor)
        if (allReflect) return actorMine ? FONT.RED : GOLD
        if (hasOk) return actorMine ? GOLD : FONT.RED
        // 进攻类但无有效伤害（撕裂满血、未命中等）→ 灰，不要用金色 fallback
        if (!hasOk) return FONT.GRAY
    }

    return fallback
}

/** 单次命中结果压成片段（不含施放者前缀） */
function hitBits(e: BattleEvent, actor: string, target: string): string[] {
    const bits: string[] = []
    switch (e.result) {
        case "heal":
        case "revive":
            if (e.damage > 0) bits.push(`对 [${target}] 回复 ${e.damage}`)
            if (e.petDamage > 0) bits.push(`骑宠回复 ${e.petDamage}`)
            if (e.mpDamage > 0) bits.push(`气力 +${e.mpDamage}`)
            if (e.result === "revive") bits.push(`[${target}] 复活了`)
            return bits
        case "hit":
            if (e.barrier) {
                if (e.absorb > 0) bits.push(`[${target}] 获得光之精灵×${e.absorb}`)
                else if (e.reflect > 0) bits.push(`[${target}] 获得镜之精灵×${e.reflect}`)
                else if (e.vanish > 0) bits.push(`[${target}] 获得守之精灵×${e.vanish}`)
                else bits.push(`[${target}] 获得守护`)
            } else if (e.status > 0) {
                bits.push(`[${target}] 陷入 ${STATUS_NAME[e.status] || "异常"}`)
            }
            if (e.damage > 0) bits.push(`对 [${target}] 造成 ${e.damage} 点伤害`)
            else if (e.damage < 0) bits.push(`[${target}] 回复 ${-e.damage}`)
            if (e.petDamage > 0 && e.damage < 0) bits.push(`骑宠回复 ${e.petDamage}`)
            if (e.mpDamage > 0) bits.push(`气力 +${e.mpDamage}`)
            return bits
        case "dodge":
            bits.push(`[${target}] 闪避`)
            break
        case "miss":
            bits.push(`未命中 [${target}]`)
            break
        case "guard":
            bits.push(`[${target}] 防御住了`)
            break
        case "vanish":
            bits.push(`[${target}] 守之精灵抵消`)
            break
        case "absorb":
            bits.push(`[${target}] 吸收 ${e.damage} 点`)
            break
        case "reflect":
            bits.push(`镜之精灵反弹，[${actor}] 受到 ${e.damage} 点伤害`)
            break
        case "fail":
            bits.push(`对 [${target}] 失败`)
            break
        case "critical": {
            let s = `对 [${target}] 造成 ${e.damage} 点伤害（会心）`
            if (e.mpDamage > 0) s += `，气力 -${e.mpDamage}`
            bits.push(s)
            break
        }
        default:
            if (e.damage > 0) {
                bits.push(`对 [${target}] 造成 ${e.damage} 点伤害${e.guarded ? "（防御）" : ""}`)
            } else if (e.damage < 0) {
                bits.push(`[${target}] 回复 ${-e.damage}`)
            }
            if (e.mpDamage > 0) bits.push(`气力 -${e.mpDamage}`)
            break
    }
    if (e.petDamage > 0) bits.push(`骑宠 ${e.petDamage}`)
    // 本下成功附加异常（e.ok，由服务端在 statusCheck 成功时置位）
    if (e.ok && e.status > 0) bits.push(`[${target}] 陷入 ${STATUS_NAME[e.status] || "异常"}`)
    if (e.fly > 0) bits.push(`[${target}] 被击飞了`)
    else if (e.dead) bits.push(`[${target}] 倒下了`)
    if (e.fall) bits.push(`[${target}] 骑宠坠落`)
    return bits
}

function joinBits(bits: string[]): string {
    return bits.filter(Boolean).join("，")
}

function line(text: string, color: string): BattleLogLine | null {
    const t = text.trim()
    return t ? { text: t, color } : null
}

/** 把同一次行动（可能含连击/多目标）压成一行 */
export function formatBattleAction(
    group: BattleEvent[],
    nameOf: (slot: number) => string,
    mine?: SideFn,
): BattleLogLine | null {
    if (!group.length) return null
    const e = group[0]
    if (e.actor < 0) {
        if (e.kind === "field") return line("战场属性消散了。", FONT.AQUA)
        return null
    }
    const a = who(nameOf, e.actor)
    // 进攻类默认色按阵营：我方金、敌方红（不再一律黄）
    const atkFb = allyOf(mine, e.actor) ? GOLD : FONT.RED
    const color = (fb: string) => pickColor(group, mine, fb)

    if (e.joint) {
        const names = [...new Set(group.map((x) => who(nameOf, x.actor)))]
        const t = who(nameOf, e.target)
        let dmg = 0
        const extras: string[] = []
        for (const x of group) {
            dmg += Math.max(0, x.damage) + Math.max(0, x.petDamage)
            const tn = who(nameOf, x.target)
            if (x.fly > 0) extras.push(`[${tn}] 被击飞了`)
            else if (x.dead) extras.push(`[${tn}] 倒下了`)
        }
        let s = `[${names.join("、")}] 合击 → [${t}]`
        if (dmg > 0) s += ` 造成 ${dmg} 点伤害`
        if (extras.length) s += `，${extras.join("，")}`
        // 合击每人每下都是 1 点且未击倒 → 灰色（总伤可能 >1）
        const allScratch = group.every((x) => isScratchHit(x) || ["dodge", "miss", "fail", "guard", "vanish", "absorb"].includes(x.result))
        return line(s, allScratch || (!dmg && !extras.length) ? FONT.GRAY : color(atkFb))
    }

    if (e.kind === "attack" || e.kind === "counter") {
        const sk = skillOf(e, e.kind === "counter" ? "反击" : "攻击")
        const bits = group.flatMap((x) => hitBits(x, a, who(nameOf, x.target)))
        const body = joinBits(bits)
        return line(body ? `[${a}] 使用 ${sk} → ${body}` : `[${a}] 使用 ${sk}`, color(atkFb))
    }

    if (e.kind === "magic" || e.kind === "item") {
        const sk = skillOf(e, e.kind === "item" ? "道具" : "咒术")
        const bits: string[] = []
        const hitTargets: string[] = []
        for (const x of group) {
            if (x.target < 0) {
                if (x.result === "fail") bits.push("失败")
                continue
            }
            const t = who(nameOf, x.target)
            const part = hitBits(x, a, t)
            bits.push(...part)
            if (x.result === "hit" && part.length === 0) hitTargets.push(`[${t}]`)
        }
        const body = joinBits(bits)
        // 纯加减益列表：保持青色
        if (body) return line(`[${a}] 使用 ${sk} → ${body}`, color(FONT.AQUA))
        if (hitTargets.length) return line(`[${a}] 使用 ${sk} → ${hitTargets.join("、")}`, FONT.AQUA)
        return line(`[${a}] 使用 ${sk}`, FONT.AQUA)
    }

    switch (e.kind) {
        case "guard":
            return line(`[${a}] ${skillOf(e, "防御")}`, FONT.WHITE)
        case "none":
            return line(`[${a}] ${skillOf(e, "待机")}`, FONT.WHITE)
        case "heal":
        case "revive": {
            const t = who(nameOf, e.target)
            const sk = skillOf(e, e.kind === "revive" ? "复活" : "回复")
            const bits: string[] = []
            if (e.damage > 0) bits.push(`回复 ${e.damage}`)
            if (e.kind === "revive") bits.push(`[${t}] 复活了`)
            const body = joinBits(bits)
            return line(body ? `[${a}] 使用 ${sk} → [${t}] ${body}` : `[${a}] 使用 ${sk} → [${t}]`, CYAN)
        }
        case "regen": {
            const bits: string[] = []
            if (e.damage > 0) bits.push(`恢复 ${e.damage} 点耐久`)
            else if (e.damage < 0) bits.push(`失去 ${-e.damage} 点耐久`)
            if (e.mpDamage > 0) bits.push(`恢复 ${e.mpDamage} 点气力`)
            else if (e.mpDamage < 0) bits.push(`失去 ${-e.mpDamage} 点气力`)
            const body = joinBits(bits)
            if (!body) return null
            // 正向回复用青；扣血扣蓝保持红
            const c = e.damage > 0 || e.mpDamage > 0 ? CYAN : (e.damage < 0 || e.mpDamage < 0 ? FONT.RED : FONT.GREEN)
            return line(`[${a}] ${body}`, c)
        }
        case "stat": {
            const ev = e as BattleEvent & { stat?: number; statVal?: number }
            const t = who(nameOf, e.target >= 0 ? e.target : e.actor)
            const sn = STAT_NAME[ev.stat ?? 0] ?? "能力"
            if (!Number.isFinite(ev.statVal) || (ev.statVal ?? 0) === 0) return null
            return line(`[${t}] ${sn}${(ev.statVal ?? 0) > 0 ? "上升" : "下降"}${Math.abs(ev.statVal ?? 0)}％`, FONT.GREEN)
        }
        case "poison":
        case "stun": {
            let s = `[${a}] 陷入 ${STATUS_NAME[e.status] || "异常"}`
            if (e.damage > 0) s += `，受到 ${e.damage} 点伤害`
            return line(s, FONT.RED)
        }
        case "cure":
            if (e.status > 0) return line(`[${a}] 陷入 ${STATUS_NAME[e.status] || "异常"}`, FONT.RED)
            return line(`[${a}] 状态恢复了`, FONT.GREEN)
        case "charge":
        case "noguard":
            return line(`[${a}] ${skillOf(e, e.kind === "charge" ? "蓄力" : "破防")}`, FONT.YELLOW)
        case "hide":
            return line(`[${a}] 使用 ${skillOf(e, "地球一周")}`, FONT.AQUA)
        case "capture":
            return line(
                `[${a}] 尝试捕捉 [${who(nameOf, e.target)}]${e.ok ? " — 成功！" : " — 失败"}`,
                e.ok ? FONT.PURPLE : FONT.GRAY,
            )
        case "escape":
            return line(e.ok ? `[${a}] 逃离了战斗` : `[${a}] 逃跑失败`, e.ok ? FONT.AQUA : FONT.GRAY)
        case "leave":
        case "flee":
            return line(`[${a}] 离开了战场`, FONT.AQUA)
        case "abduct":
        case "steal":
            return line(
                `[${a}] ${skillOf(e, e.kind === "steal" ? "偷窃" : "带走")} → [${who(nameOf, e.target)}]${e.ok ? " 成功" : " 失败"}`,
                e.ok ? FONT.YELLOW : FONT.GRAY,
            )
        case "morph":
            // 喊话另起黑字一行（见 battle 变身演出），此处只记变身本身
            return line(`[${a}] ${skillOf(e, "变身")}${e.name ? ` → ${e.name}` : ""}`, CYAN)
        case "vary":
            return line(`[${a}] ${skillOf(e, "变身")}`, FONT.AQUA)
        case "petin":
            return line(`[${a}] 收回宠物 [${who(nameOf, e.target)}]`, FONT.WHITE)
        case "petout":
            return line(`[${a}] 放出宠物 [${e.name || who(nameOf, e.target)}]`, FONT.WHITE)
        case "field":
            return line(`[${a}] 将战场转为 ${FIELD_NAME[e.status] || "属性"}`, FONT.AQUA)
        case "disobey":
            return line(`[${a}] 不听话`, FONT.WHITE)
        default:
            if (e.skill) return line(`[${a}] 使用 ${e.skill}`, FONT.WHITE)
            return null
    }
}

/** 整回合批量格式化（调试用；正式播放请用 formatBattleAction 随动画推进） */
export function formatBattleEvents(
    events: BattleEvent[],
    nameOf: (slot: number) => string,
    mine?: SideFn,
): BattleLogLine[] {
    const out: BattleLogLine[] = []
    let i = 0
    while (i < events.length) {
        const e = events[i]
        if (e.actor < 0) {
            const one = formatBattleAction([e], nameOf, mine)
            if (one) out.push(one)
            i++
            continue
        }
        if (e.joint) {
            let j = i
            while (j < events.length - 1 && events[j + 1].joint) j++
            const one = formatBattleAction(events.slice(i, j + 1), nameOf, mine)
            if (one) out.push(one)
            i = j + 1
            continue
        }
        if (e.kind === "attack" || e.kind === "counter") {
            let j = i
            while (j < events.length - 1 && events[j].combo && events[j + 1].actor === e.actor
                && (events[j + 1].kind === "attack" || events[j + 1].kind === "counter")) j++
            const one = formatBattleAction(events.slice(i, j + 1), nameOf, mine)
            if (one) out.push(one)
            i = j + 1
            continue
        }
        if (e.kind === "magic" || e.kind === "item") {
            let j = i
            while (j < events.length - 1 && events[j + 1].actor === e.actor && events[j + 1].kind === e.kind) j++
            const one = formatBattleAction(events.slice(i, j + 1), nameOf, mine)
            if (one) out.push(one)
            i = j + 1
            continue
        }
        const one = formatBattleAction([e], nameOf, mine)
        if (one) out.push(one)
        i++
    }
    return out
}

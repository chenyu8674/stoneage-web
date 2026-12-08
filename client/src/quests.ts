// 任务查询与追踪（画面上方的"任务查询"钮，原版 _JOBDAILY：客户端按钮送 lssproto_JOBDAILY，服务端 CHAR_JobDaily 照
// data/jobdaily.txt 把条件成立的行送回来，窗口每页 10 项列"编号 / 说明 / 状态"）。服务端这里上线就送、任务旗标一变就重送（QuestLog），
// 所以在这之上加了原版没有的追踪：
//   · 打勾的任务显示在地图画面右上角（楼层名下面），附服务端算好的提示（相关的任务交换 NPC 与楼层）；
//   · 新出现"进行中"的任务自动追踪并在聊天栏提示，变成"已完成"的提示后取消追踪；
//   · 追踪的编号按角色存 localStorage sa.quest.track.<角色名>。
//   · 单击一项，右边的详情就固定在这项上；在详情里双击某一个「找」的人，只传到那一个身边。

import type { QuestEntry } from "./proto.gen.ts";
import { FONT, VIEW_W, measure, type Ui } from "./ui.ts";

export interface QuestHost {
  ui: Ui;
  chat(text: string, color: string): void;
  se(no: number): void;     // 界面音效
  refresh(): void;          // 向服务端要一次（QuestReq）
  warp(hint: string): void; // 双击详情里的一个目标（QuestWarp，只传这一个）
}

const W = 8, H = 8;         // 左边列表 512×384
const X = 16, Y = 84;       // 靠左放，右边是详细说明
const DX = X + W * 64 + 8;
const DW = Math.max(4, Math.floor((VIEW_W - 16 - DX) / 64)); // 说明框尽量用满剩下的宽度，高度跟列表一样
const PAGE = 10, ROW = 24;
const HUD_MAX = 4;          // 右上角最多列几项
const SE_ACCEPT = 202, SE_DONE = 211;

const isDone = (q: QuestEntry) => q.state.includes("完成") || q.state.includes("结束");

export class QuestWindow {
  open = false;
  quests: QuestEntry[] = [];
  private tracked = new Set<number>();
  private page = 0;
  private name = "";
  private loaded = false; // 收过第一份清单（之后的差异才提示）
  private lastWarp = { key: "", at: 0 };
  private pinned: { tab: number; key: string } | null = null; // 单击锁定的详情
  private host: QuestHost;

  constructor(host: QuestHost) { this.host = host; }

  /** 进地图画面：读这个角色追踪的编号 */
  load(name: string) {
    this.name = name; this.loaded = false; this.tracked = new Set();
    try {
      const v = JSON.parse(localStorage.getItem(`sa.quest.track.${name}`) ?? "[]");
      if (Array.isArray(v)) for (const n of v) if (typeof n === "number") this.tracked.add(n);
    } catch { /* 没有就算了 */ }
  }

  private save() {
    try { localStorage.setItem(`sa.quest.track.${this.name}`, JSON.stringify([...this.tracked])); } catch { /* */ }
  }

  /** 服务端送来的任务日志：和上一份比，新出现的行提示 */
  set(list: QuestEntry[], available: QuestEntry[] = []) {
    this.available = available;
    const before = new Set(this.quests.map((q) => `${q.id}|${q.state}`));
    if (this.loaded) {
      let changed = false;
      for (const q of list) {
        if (before.has(`${q.id}|${q.state}`)) continue;
        if (isDone(q)) {
          this.host.chat(`任务完成：${q.name}`, FONT.GREEN);
          this.host.se(SE_DONE);
          this.tracked.delete(q.id);
        } else {
          this.host.chat(`接到任务：${q.name}（${q.state}）${q.hint ? "　→ " + q.hint : ""}`, FONT.YELLOW);
          this.host.se(SE_ACCEPT);
          this.tracked.add(q.id);
        }
        changed = true;
      }
      if (changed) this.save();
    }
    this.quests = list; this.loaded = true;
    this.page = Math.min(this.page, Math.max(0, Math.ceil(list.length / PAGE) - 1));
  }

  toggle() { this.open = !this.open; this.pinned = null; if (this.open) { this.page = 0; this.host.refresh(); } }
  available: QuestEntry[] = []; // 可以接的任务（服务端 availableQuests）
  tab = 0;                      // 0 我的任务、1 可接任务

  /** 追踪中、还没完成的任务 */
  tracking(): QuestEntry[] { return this.quests.filter((q) => this.tracked.has(q.id) && !isDone(q)); }

  /** 地图画面右上角（楼层名下面）：追踪中的任务与提示 */
  hud(ui: Ui, top = 88) {
    let y = top;
    for (const q of this.tracking().slice(0, HUD_MAX)) {
      const t = `◆ ${q.name}`;
      ui.text(VIEW_W - 8 - measure(t), y, t, FONT.YELLOW); y += 17;
      if (q.hint) { // 提示只列第一个 NPC（全部在任务窗口里）
        const [first, ...rest] = q.hint.split("、"), h = `→ ${first}${rest.length ? " …" : ""}`;
        ui.text(VIEW_W - 8 - measure(h), y, h, FONT.AQUA); y += 17;
      }
    }
  }

  frame(rects: [number, number, number, number][], esc: boolean) {
    if (!this.open) return;
    if (esc) { this.open = false; this.pinned = null; return; }
    const ui = this.host.ui, x = X, y = Y;
    ui.bottomLine = "单击任务锁定详情，在右边双击要找的人传送";
    ui.window(x, y, W, H, "quest-wnd");
    rects.push([x, y, x + W * 64, y + H * 48]);
    const list = this.tab === 0 ? this.quests : this.available, avail = this.tab === 1;
    let hover = null as QuestEntry | null; // 在 forEach 里设，as 免得 TS 把它收窄成 null
    let locked = null as QuestEntry | null;
    if (this.pinned && this.pinned.tab === this.tab) {
      locked = list.find((q) => this.questKey(q) === this.pinned!.key) ?? null;
      if (!locked) this.pinned = null;
    }
    const pages = Math.max(1, Math.ceil(list.length / PAGE));
    // 分页：我的任务（原版的任务查询）/ 可接任务（额外新功能：现在找 NPC 就能接的委托在前；还差前置的"未满足"排在后面，灰字）
    const canTake = this.available.filter((q) => q.state === "可接").length;
    (["我的任务", `可接任务（${canTake}）`] as const).forEach((t, k) => {
      if (ui.text(x + 28 + k * 110, y + 16, k === this.tab ? `【${t}】` : `　${t}　`, k === this.tab ? FONT.YELLOW : FONT.AQUA, `quest-tab${k}`) && k !== this.tab) { this.tab = k; this.page = 0; this.pinned = null; }
    });
    const sub = `共 ${list.length} 项　第 ${this.page + 1} / ${pages} 页`;
    ui.text(x + W * 64 - 28 - measure(sub), y + 16, sub, FONT.GRAY);
    ui.text(x + 28, y + 44, "追踪", FONT.AQUA); ui.text(x + 84, y + 44, "编号", FONT.AQUA);
    ui.text(x + 136, y + 44, "任务", FONT.AQUA); ui.text(x + W * 64 - 28 - measure("状态"), y + 44, "状态", FONT.AQUA);
    ui.box(x + 24, y + 62, x + W * 64 - 24, y + 63, "rgba(255,255,255,0.25)", true);
    if (list.length === 0) ui.text(x + 28, y + 72, avail ? "现在没有可以接的任务。" : "目前没有任务记录。", FONT.GRAY);
    list.slice(this.page * PAGE, this.page * PAGE + PAGE).forEach((q, i) => {
      const ry = y + 70 + i * ROW, done = isDone(q), on = !avail && this.tracked.has(q.id), unmet = avail && q.state === "未满足";
      const rowId = `quest-r${i}`, held = locked === q;
      if (held) ui.box(x + 24, ry - 3, x + W * 64 - 24, ry + ROW - 5, "rgba(255,220,80,0.16)", true);
      if (ui.hitBox(x + 24, ry - 3, x + W * 64 - 24, ry + ROW - 5, rowId, false)) {
        ui.box(x + 24, ry - 3, x + W * 64 - 24, ry + ROW - 5, "rgba(255,255,255,0.08)", true);
        ui.bottomLine = held ? `${q.name}：详情已锁定，在右边双击要找的人` : `${q.name}：单击锁定详情`;
        hover = q;
      }
      if (ui.clicked(rowId)) this.pinned = { tab: this.tab, key: this.questKey(q) };
      if (done || avail) ui.text(x + 32, ry, "　—", FONT.GRAY);
      else if (ui.text(x + 32, ry, on ? "[√]" : "[　]", on ? FONT.GREEN : FONT.WHITE, `quest-t${i}`)) {
        if (on) this.tracked.delete(q.id); else this.tracked.add(q.id);
        this.save();
      }
      ui.text(x + 84, ry, String(q.id), FONT.WHITE);
      ui.text(x + 136, ry, q.name, done || unmet ? FONT.GRAY : on ? FONT.YELLOW : FONT.WHITE);
      ui.text(x + W * 64 - 28 - measure(q.state), ry, q.state, done ? FONT.GREEN : unmet ? FONT.GRAY : FONT.YELLOW);
    });
    const by = y + H * 48 - 60;
    if (this.page > 0 && ui.text(x + 28, by, "《 上一页", FONT.AQUA, "quest-prev")) this.page--;
    if (this.page < pages - 1 && ui.text(x + W * 64 - 28 - measure("下一页 》"), by, "下一页 》", FONT.AQUA, "quest-next")) this.page++;
    ui.text(x + W * 32 - 120, by, "打勾的任务显示在画面右上角", FONT.GRAY);
    if (ui.text(x + W * 32 - 28, y + H * 48 - 36, "关　闭", FONT.AQUA, "quest-close")) { this.open = false; this.pinned = null; }
    if (this.pinned && this.pinned.tab === this.tab) locked = list.find((q) => this.questKey(q) === this.pinned!.key) ?? null;
    if (locked) this.detail(locked, rects);
    else if (hover) this.detail(hover, rects);
  }

  private questKey(q: QuestEntry) { return `${q.id}\n${q.state}\n${q.name}\n${q.hint}`; }

  /** 双击详情里的一个目标。连续两下必须是同一个目标。 */
  private onTargetClick(target: string) {
    const now = performance.now();
    const dbl = this.lastWarp.key === target && now - this.lastWarp.at < 400;
    this.lastWarp = { key: target, at: now };
    if (!dbl) return;
    this.lastWarp.at = 0;
    this.host.se(217);
    this.host.warp(target);
  }

  /** 右边的说明框。锁定时一直显示那一项；没锁定时显示鼠标停着的那一项。每个「找」的人可以双击传送。 */
  private detail(q: QuestEntry, rects: [number, number, number, number][]) {
    const ui = this.host.ui, inner = DW * 64 - 40;
    const [who, need] = (q.hint ?? "").split("　还差：");
    const lines: { text: string; color: string; target: string }[] = [];
    const add = (text: string, color: string, indent = "", target = "") => {
      let line = "";
      for (const ch of text) {
        if (line && measure(line + ch) > inner) { lines.push({ text: line, color, target }); line = indent; }
        line += ch;
      }
      if (line) lines.push({ text: line, color, target });
    };
    add(q.name, FONT.YELLOW);
    add(`状态：${q.state}`, isDone(q) ? FONT.GREEN : q.state === "未满足" ? FONT.GRAY : FONT.WHITE);
    if (who) {
      lines.push({ text: "找：", color: FONT.AQUA, target: "" });
      for (const n of who.split("、")) {
        const target = n.trim();
        if (target) add(`　${target}`, FONT.WHITE, "　　", target);
      }
    }
    if (need) {
      lines.push({ text: "还差：", color: FONT.AQUA, target: "" });
      for (const n of need.split("；")) add(`・${n}`, FONT.WHITE, "　");
    }
    ui.window(DX, Y, DW, H, "quest-detail");
    rects.push([DX, Y, DX + DW * 64, Y + H * 48]);
    const fit = Math.max(1, Math.floor((H * 48 - 36) / 18));
    lines.slice(0, fit).forEach((line, i) => {
      const id = line.target ? `quest-go${i}` : undefined;
      if (ui.text(DX + 20, Y + 18 + i * 18, line.text, line.color, id) && line.target) this.onTargetClick(line.target);
      if (line.target && ui.hovered(`quest-go${i}`)) ui.bottomLine = `双击传送到 ${line.target}`;
    });
  }
}

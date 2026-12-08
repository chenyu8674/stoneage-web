package world

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 任务日志（gmsv char.c CHAR_JobDaily，_JOBDAILY；资料 data/jobdaily.txt）：
// 每一行 "编号|条件|任务名|状态"，条件的写法与 NPC 的事件条件相同（NOWEV= / ENDEV=，"," 或、"&" 且、"!=" 不等于），
// 成立的行就送给客户端（原版 lssproto_JOBDAILY_send 的 "编号|说明|状态|#" 串，客户端每页 10 项）。
// 原版只在客户端按"任务查询"时送一次；这里上线时送、任务旗标一变就重送（flushQuests），客户端拿它做追踪与提示。
// 另外给每项加一个原版没有的提示（QuestEntry.hint）：参数里带这个事件编号的任务交换 NPC 叫什么、在哪一层，
// 让玩家知道去找谁（原版的 jobdaily.txt 只有任务名）。

// questLog 是 CHAR_JobDaily：挑出条件成立的行。
func (w *World) questLog(e *entity) []proto.QuestEntry {
	out := []proto.QuestEntry{}
	hints := w.questHints()
	for _, j := range w.game.Quests {
		if !w.passCheck(e, j.Rule) {
			continue
		}
		// 提示按条件里当前这段的事件旗标查（NPC 的 EventNo / EndSetFlg）。
		// 不能用日志编号：jobdaily 第一列和旗标不是同一套数，例如日志 31 是精灵王（旗标 69），
		// 旗标 31 却是五兄弟后段，用编号去查会把精灵王的提示指到奇洛斯、利诺恩、吉诺。
		hint := ""
		if ev := w.questStageEvent(e, j.Rule); ev > 0 {
			hint = hints[ev]
		}
		if j.Hint != "" {
			hint = w.questHintText(j.Hint)
		}
		if j.ID == 9102 {
			hint = w.spiritKingHint(e)
		}
		out = append(out, proto.QuestEntry{ID: j.ID, Name: j.Name, State: j.State, Hint: hint})
	}
	// 进行中排在已完成前面；同一类里再按编号。资料本身是按编号排的，不排的话做到一半的任务会沉到后面。
	sort.SliceStable(out, func(i, j int) bool {
		ai, aj := questInProgress(out[i].State), questInProgress(out[j].State)
		if ai != aj {
			return ai
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// questInProgress：状态里没有「完成」「结束」的算还在做（进行中，以及用道具记进度的那几行）。
func questInProgress(state string) bool {
	return !strings.Contains(state, "完成") && !strings.Contains(state, "结束")
}

// sendQuests 把任务日志送给客户端，并清掉"旗标改过"的记号；记下这份清单的签名（refreshQuests 比对用）。
func (w *World) sendQuests(e *entity) {
	e.questDirty = false
	q := w.questLog(e)
	e.questSig = questSig(q)
	if e.client != nil {
		e.client.Send(&proto.QuestLog{Quests: q, Available: w.availableQuests(e)})
	}
}

// availableQuests 是可以接的任务（额外新功能，原版的任务查询只列接了的）：所有任务交换 NPC（ExChangeMan）的 REQUEST 段里，
// 事件还没做完、也还没接、不用说暗语（KeyWord）的。条件（EVENT=）现在就成立的是"可接"；不成立但差的都是做得到的事
// （先做完 / 先接别的任务、带道具或宠物、等级、转生、时段、记录点）的是"未满足"，提示后面接"还差：…"（questMissing）；
// 差的里有做不到的（已经做过的分支、等级太高、没开的系统）就不列。任务名用 jobdaily 里写了这个事件 NOWEV= 的那一行，
// 没有就叫"<NPC名>的委托"；提示是 NPC 名与楼层名；编号是事件编号。同一个事件只列一次（有好几段时取差最少的）。
// 排序：可接的在前（按编号），未满足的按差几样、再按编号。
func (w *World) availableQuests(e *entity) []proto.QuestEntry {
	type cand struct {
		entry proto.QuestEntry
		miss  int // 0 是可接
	}
	best := map[int]cand{}
	for fl, es := range w.floors {
		fname := ""
		if f := w.game.Floors[fl]; f != nil {
			fname = f.Name
		}
		for _, n := range es {
			if n.npc == nil || n.npc.Function != "ExChangeMan" || n.npc.Name == "" {
				continue
			}
			for _, b := range strings.Split(n.npc.Arg, "EventEnd") {
				no, ok := data.ArgField(b, "EventNo")
				ev := data.Atoi(no)
				if !ok || ev <= 0 || e.eventDone(ev) || e.eventNow(ev) {
					continue
				}
				if c, seen := best[ev]; seen && c.miss == 0 {
					continue
				}
				if typ, _ := data.ArgField(b, "TYPE"); !strings.Contains(typ, "REQUEST") {
					continue
				}
				if _, kw := data.ArgField(b, "KeyWord"); kw {
					continue
				}
				name := w.questNameOf(ev)
				if name == "" {
					name = n.npc.Name + "的委托"
				}
				var missing []string
				if w.exEventCheck(e, b, n) < 0 {
					if missing = w.questMissing(e, b, n, name); len(missing) == 0 {
						continue // 做不到
					}
				}
				if c, seen := best[ev]; seen && c.miss <= len(missing) {
					continue
				}
				hint := n.npc.Name
				if fname != "" {
					hint += "（" + fname + "）"
				}
				state := "可接"
				if len(missing) > 0 {
					state = "未满足"
					hint += "　还差：" + strings.Join(missing, "；")
				}
				best[ev] = cand{proto.QuestEntry{ID: ev, Name: name, State: state, Hint: hint}, len(missing)}
			}
		}
	}
	list := make([]cand, 0, len(best))
	for _, c := range best {
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].miss != list[j].miss {
			return list[i].miss < list[j].miss
		}
		return list[i].entry.ID < list[j].entry.ID
	})
	out := make([]proto.QuestEntry, len(list))
	for i, c := range list {
		out[i] = c.entry
	}
	return out
}

// questMissing：REQUEST 段的条件现在不成立时，各组（"," 分开）里取差最少、而且差的都做得到的那组，回传差的是什么；
// 每组都有做不到的就回传 nil。判断单项成不成立用 exBigSmall（与 NPC 本身一样）。
// 同一句只列一次；先完成 / 先接的任务和这个任务同名（同一个任务的前一段）时说"前一段"。
func (w *World) questMissing(e *entity, b string, n *entity, own string) []string {
	ev, _ := data.ArgField(b, "EVENT")
	name, need := exPetName(n, b)
	var best []string
	for _, g := range strings.Split(ev, ",") {
		var miss []string
		ok := true
		for _, c := range strings.Split(g, "&") {
			c = strings.TrimSpace(c)
			if c == "" || w.exBigSmall(e, c, name, need) {
				continue
			}
			m := w.questNeed(e, c, name)
			if m == "" {
				ok = false
				break
			}
			if rest, found := strings.CutPrefix(m, "先完成："); found && rest == own {
				m = "先完成前一段"
			} else if rest, found := strings.CutPrefix(m, "先接："); found && rest == own {
				m = "先接前一段"
			}
			if !slices.Contains(miss, m) {
				miss = append(miss, m)
			}
		}
		if ok && len(miss) > 0 && (best == nil || len(miss) < len(best)) {
			best = miss
		}
	}
	return best
}

// questNeed 把一项不成立的条件说成玩家看得懂的话；做不到的（已经做过的分支、等级 / 转生太高、身上要没有某个旗标、
// 这台服务端没有的系统）回传 ""。
func (w *World) questNeed(e *entity, c, petName string) string {
	if strings.Contains(c, "PET") {
		pc := parseExPet(c)
		pet := petName
		if t := w.game.Battle.Temps[pc.temp]; pet == "" && t != nil {
			pet = t.Name
		}
		if pet == "" {
			pet = "指定的宠物"
		}
		s := "带着宠物：" + pet
		if pc.flg == exGreater && pc.level > 0 {
			s += fmt.Sprintf("（%d 级以上）", pc.level+1)
		}
		if pc.count > 1 {
			s += fmt.Sprintf("×%d", pc.count)
		}
		return s
	}
	op := ""
	for _, o := range []string{"<", ">", "!=", "="} {
		if strings.Contains(c, o) {
			op = o
			break
		}
	}
	if op == "" {
		return ""
	}
	key, val, _ := strings.Cut(c, op)
	if key == "ITEM" && op == "=" && strings.Contains(val, "*") { // NPC_EventReduce
		id, k, _ := strings.Cut(val, "*")
		return fmt.Sprintf("带着：%s×%d", w.itemDefName(data.Atoi(id)), data.Atoi(k))
	}
	n := data.Atoi(val)
	switch key {
	case "ENDEV":
		if op == "!=" || !w.questSettable()[n] {
			return ""
		}
		return "先完成：" + w.questTitle(n)
	case "NOWEV":
		if op == "!=" || e.eventDone(n) || !w.questSettable()[n] {
			return ""
		}
		return "先接：" + w.questTitle(n)
	case "LV":
		switch {
		case op == ">" && e.char.Level <= n && n+1 <= MaxLevel:
			return fmt.Sprintf("等级 %d 以上", n+1)
		case op == "!=" && e.char.Level < n: // 原版 LV!=n 实际是等级正好 n
			return fmt.Sprintf("等级正好 %d", n)
		}
	case "TRANS":
		if op == ">" {
			return fmt.Sprintf("%d 转以上", n+1)
		}
		if op == "=" && e.char.Trans < n {
			return fmt.Sprintf("%d 转", n)
		}
	case "ITEM":
		switch op {
		case "=":
			return "带着：" + w.itemDefName(n)
		case "!=":
			return "身上不能有：" + w.itemDefName(n)
		}
	case "TIME":
		if op == "=" && n >= 0 && n < 4 {
			return "在" + [4]string{"夜里", "早上", "中午", "傍晚"}[n] + "去"
		}
	case "SP":
		if op != "!=" {
			return "先在" + w.savePointName(n) + "登记记录点"
		}
	}
	if strings.Contains(key, "reITEM") && op == ">" {
		return fmt.Sprintf("道具栏空出 %d 格以上", n+1)
	}
	return ""
}

// questTitle：事件编号的任务名（jobdaily 的 NOWEV= / ENDEV= 那一行；转生补的旗标说第几次转生），都没有就用"<NPC名>的委托"或"任务 n"。
func (w *World) questTitle(ev int) string {
	if i := slices.Index(transSetEnd, ev); i >= 0 {
		return fmt.Sprintf("第 %d 次转生", i+1)
	}
	if name := w.questNameOf(ev); name != "" {
		return name
	}
	key := fmt.Sprintf("ENDEV=%d", ev)
	for _, j := range w.game.Quests {
		for _, c := range strings.FieldsFunc(j.Rule, func(r rune) bool { return r == ',' || r == '&' }) {
			if strings.TrimSpace(c) == key {
				return j.Name
			}
		}
	}
	if h := w.questHints()[ev]; h != "" {
		first, _, _ := strings.Cut(h, "、")
		if who, _, ok := strings.Cut(first, "（"); ok {
			first = who
		}
		return first + "的委托"
	}
	return fmt.Sprintf("任务 %d", ev)
}

// questSettable：资料里有办法设起来的事件——任何 NPC 参数里的 EventNo / EndSetFlg / NowSetFlg，加上转生（transmigration.go）
// 与宠物转生（71）补的旗标。前置任务不在里面（例如要私服的任务、这台服务端没有 NPC 的任务）的就当做不到，不列。
func (w *World) questSettable() map[int]bool {
	if w.qsettable != nil {
		return w.qsettable
	}
	set := map[int]bool{71: true}
	for _, ev := range transSetEnd {
		set[ev] = true
	}
	for _, ev := range transSixEvents {
		set[ev] = true
	}
	for _, npcs := range w.game.NPCs {
		for _, n := range npcs {
			for _, seg := range strings.Split(n.Arg, "|") {
				for _, key := range []string{"EventNo", "EndSetFlg", "NowSetFlg"} {
					if v, ok := strings.CutPrefix(strings.TrimSpace(seg), key+":"); ok {
						for _, f := range strings.Split(v, ",") {
							if ev := data.Atoi(f); ev > 0 {
								set[ev] = true
							}
						}
					}
				}
			}
		}
	}
	w.qsettable = set
	return set
}

func (w *World) itemDefName(id int) string {
	if d := w.game.Items[id]; d != nil {
		return d.Name
	}
	return fmt.Sprintf("道具 %d", id)
}

// savePointName：记录点编号（ID）所在的楼层名。
func (w *World) savePointName(id int) string {
	for floor, npcs := range w.game.NPCs {
		for _, n := range npcs {
			if n.Function == "SavePoint" {
				if v, ok := data.ArgField(n.Arg, "ID"); ok && data.Atoi(v) == id {
					if f := w.game.Floors[floor]; f != nil && f.Name != "" {
						return f.Name
					}
				}
			}
		}
	}
	return fmt.Sprintf("第 %d 个村子", id)
}

// questStageEvent：这条已经成立的任务日志，当前对应哪个事件旗标。
// 同一行常常覆盖好几段（精灵王是 69、70、71，做完是 72），取还在进行、还没做完的 NOWEV；
// 没有进行中的，就取条件里已经做完的 ENDEV（已完成那一行）。用道具记进度、条件里没有旗标的回传 0。
func (w *World) questStageEvent(e *entity, rule string) int {
	now, done := 0, 0
	for _, g := range strings.Split(rule, ",") {
		g = strings.TrimSpace(g)
		if g == "" || !w.passCheck(e, g) {
			continue
		}
		for _, c := range strings.Split(g, "&") {
			c = strings.TrimSpace(c)
			if n, ok := strings.CutPrefix(c, "NOWEV="); ok {
				ev := data.Atoi(n)
				if ev > 0 && e.eventNow(ev) && !e.eventDone(ev) && ev > now {
					now = ev
				}
			} else if n, ok := strings.CutPrefix(c, "ENDEV="); ok {
				ev := data.Atoi(n)
				if ev > 0 && e.eventDone(ev) && ev > done {
					done = ev
				}
			}
		}
	}
	if now > 0 {
		return now
	}
	return done
}

// questNameOf：jobdaily 里条件写了 NOWEV=<事件> 的那一行的任务名。
func (w *World) questNameOf(ev int) string {
	key := fmt.Sprintf("NOWEV=%d", ev)
	for _, j := range w.game.Quests {
		for _, c := range strings.FieldsFunc(j.Rule, func(r rune) bool { return r == ',' || r == '&' }) {
			if strings.TrimSpace(c) == key {
				return j.Name
			}
		}
	}
	return ""
}

func questSig(q []proto.QuestEntry) string {
	var b strings.Builder
	for _, e := range q {
		fmt.Fprintf(&b, "%d|%s;", e.ID, e.State)
	}
	return b.String()
}

// refreshQuests：道具栏变了（用道具记进度的任务，如 JOT 的检查证明石）就重算，清单有变才送。sendInventory 调它。
func (w *World) refreshQuests(e *entity) {
	if e.client == nil || e.kind != "player" {
		return
	}
	if questSig(w.questLog(e)) != e.questSig {
		w.sendQuests(e)
	}
}

// flushQuests：这次对话 / 指令里任务旗标改过了（setEventDone 等把 questDirty 记下）就重送任务日志。
// 任务交换 NPC 的入口（exchangeTalk / exchangeReply）与 GM 的 /event 用 defer 调它。
func (w *World) flushQuests(e *entity) {
	if e != nil && e.questDirty {
		w.sendQuests(e)
	}
}

// QuestReq：客户端打开任务窗口时要一次（原版 lssproto_JOBDAILY_recv）。
func (w *World) QuestReq(charID int) {
	w.Do(func() {
		if e := w.players[charID]; e != nil {
			w.sendQuests(e)
		}
	})
}

// spiritKingHint：漆黑洞窟·找精灵王转生。帖拉所伊朵和这一转要带的守护兽都写成「名字（楼层名）」，详情里可以双击传送。
// 1～4 转按顺序要大地、水、火、风各一只，第 5 转四只都要（npc_transmigration.c 的模板 693..696）。
// 这四只要在漆黑的洞窟地下 6 楼抓（转生地/水/火/风），不是四大洞窟里拦路的守护兽。
func (w *World) spiritKingHint(e *entity) string {
	type spot struct {
		floor int
		name  string
	}
	guardians := []spot{
		{32006, "大地的守护兽"},
		{32006, "水的守护兽"},
		{32006, "火的守护兽"},
		{32006, "风的守护兽"},
	}
	where := func(s spot) string {
		name := s.name
		if f := w.game.Floors[s.floor]; f != nil && f.Name != "" {
			name += "（" + f.Name + "）"
		}
		return name
	}
	parts := []string{where(spot{32020, "帖拉所伊朵"})}
	n := e.char.Trans
	switch {
	case n < 4:
		parts = append(parts, where(guardians[n]))
	case n == 4:
		for _, g := range guardians {
			parts = append(parts, where(g))
		}
	}
	return strings.Join(parts, "、") + "　还差：吉鲁岛 (108,225) 的守门人放行、点数加完"
}

// questHintText：jobdaily_h5.txt 第 5 栏的提示："npc:名字" 换成 "名字（楼层名）"（同名的 NPC 都列，最多 3 个），其余原样。
func (w *World) questHintText(h string) string {
	name, ok := strings.CutPrefix(h, "npc:")
	if !ok {
		return h
	}
	var out []string
	for floor, npcs := range w.game.NPCs {
		for _, n := range npcs {
			if n.Name != name || len(out) >= 3 {
				continue
			}
			where := name
			if f := w.game.Floors[floor]; f != nil && f.Name != "" {
				where += "（" + f.Name + "）"
			}
			out = append(out, where)
		}
	}
	if len(out) == 0 {
		return name
	}
	return strings.Join(out, "、")
}

// questHints：事件编号 → "NPC 名（楼层名）" 清单（最多 3 个）。看的是任务交换 NPC（ExChangeMan）参数里各段的 EventNo
// 与 EndSetFlg（这个 NPC 会把哪些事件设成做完）。算一次就记着。
func (w *World) questHints() map[int]string {
	if w.qhints != nil {
		return w.qhints
	}
	lists := map[int][]string{}
	seen := map[int]map[string]bool{}
	add := func(id int, where string) {
		if id <= 0 || where == "" {
			return
		}
		if seen[id] == nil {
			seen[id] = map[string]bool{}
		}
		if seen[id][where] || len(lists[id]) >= 3 {
			return
		}
		seen[id][where] = true
		lists[id] = append(lists[id], where)
	}
	for floor, npcs := range w.game.NPCs {
		fname := ""
		if f := w.game.Floors[floor]; f != nil {
			fname = f.Name
		}
		for _, n := range npcs {
			if n.Function != "ExChangeMan" || n.Name == "" {
				continue
			}
			where := n.Name
			if fname != "" {
				where += "（" + fname + "）"
			}
			for _, b := range strings.Split(n.Arg, "EventEnd") {
				if no, ok := data.ArgField(b, "EventNo"); ok && !strings.Contains(no, "-") {
					add(data.Atoi(no), where)
				}
				if s, ok := data.ArgField(b, "EndSetFlg"); ok {
					for _, f := range strings.Split(s, ",") {
						add(data.Atoi(f), where)
					}
				}
			}
		}
	}
	// 有些人的进度不在 EventNo 上，或任务日志一次只显示编号最大的那一段，这里按名字补进对应的事件。
	addNamed := func(floor int, name string, events ...int) {
		f := w.game.Floors[floor]
		if f == nil {
			return
		}
		for _, n := range w.game.NPCs[floor] {
			if n.Name != name {
				continue
			}
			where := n.Name
			if f.Name != "" {
				where += "（" + f.Name + "）"
			}
			for _, ev := range events {
				add(ev, where)
			}
			break
		}
	}
	addNamed(20309, "不死鸟", 40)    // 深红洞窟：EVENT:NOWEV=40，EventNo 是 -1
	addNamed(100, "姆哈萨", 41)      // 玄黄洞窟：刚接上只显示 41，姆哈萨的 EventNo 是 42
	addNamed(11107, "梦德（族长）", 42) // 玄黄洞窟：接到 42 之后不再显示 41，族长就从提示里消失
	addNamed(8027, "洛林", 136)     // 泪之石：女戒换项链，EVENT:NOWEV=136，EventNo 是 -1
	w.qhints = map[int]string{}
	for id, l := range lists {
		w.qhints[id] = strings.Join(l, "、")
	}
	return w.qhints
}

// QuestWarp：详情里双击一个「找」的目标。hint 必须是这个角色某项任务提示里的单独一个目标
// （可接、未满足、进行中、已完成都行；「名字（楼层名）」，不能把整段用「、」接起来的提示原样送来）。
func (w *World) QuestWarp(charID int, hint string) {
	w.Do(func() {
		e := w.players[charID]
		if e == nil || e.client == nil {
			return
		}
		hint = strings.TrimSpace(hint)
		if hint == "" || len([]rune(hint)) > 500 {
			return
		}
		if e.fight != nil {
			w.sysMsg(e, "战斗中不能传送。", colorYellow)
			return
		}
		if !w.questHintOwned(e, hint) {
			w.sysMsg(e, "这项任务现在不能传送。", colorYellow)
			return
		}
		floor, x, y, dir, label, ok := w.questWarpDest(hint)
		if !ok {
			w.sysMsg(e, "这个任务没有可以传送的地点。", colorYellow)
			return
		}
		w.placeOnFloor(e, floor, x, y, dir)
		w.sysMsg(e, "传送到 "+label+" 身边。", colorYellow)
	})
}

// questHintOwned：这句话是不是某项任务「找：」里的单独一个目标（不接受整段提示，也不接受客户端自己编的地点）。
func (w *World) questHintOwned(e *entity, target string) bool {
	target = strings.TrimSpace(target)
	if target == "" || strings.Contains(target, "、") {
		return false
	}
	match := func(hint string) bool {
		who, _, _ := strings.Cut(hint, "　还差：")
		for _, part := range strings.Split(who, "、") {
			if strings.TrimSpace(part) == target {
				return true
			}
		}
		return false
	}
	for _, q := range w.questLog(e) {
		if match(q.Hint) {
			return true
		}
	}
	for _, q := range w.availableQuests(e) {
		if match(q.Hint) {
			return true
		}
	}
	return false
}

// questWarpDest 把这一个目标的 NPC 找出来，站到能说话的旁边一格（先沿着它面向的方向，再试两格内，再试更远的能走的格子）。
func (w *World) questWarpDest(hint string) (floor, x, y, dir int, label string, ok bool) {
	who, _, _ := strings.Cut(hint, "　还差：")
	floors := map[string]bool{}
	for _, f := range w.game.Floors {
		if f != nil && f.Name != "" {
			floors[f.Name] = true
		}
	}
	parts := strings.Split(who, "、")
	for i := len(parts) - 1; i >= 0; i-- {
		part := strings.TrimSpace(parts[i])
		if part == "" {
			continue
		}
		name, floorName := splitQuestWhere(part, floors)
		fl, nx, ny, nd, found := w.locateQuestNPC(name, floorName)
		if !found {
			if fl, nx, ny, nd, stood := w.guardianCatchDest(name, floorName); stood {
				return fl, nx, ny, nd, part, true
			}
			continue
		}
		sx, sy, sd, stood := w.standNear(fl, nx, ny, nd)
		if !stood {
			continue
		}
		return fl, sx, sy, sd, part, true
	}
	return
}

// guardianCatchDest：漆黑任务点的守护兽要去地下 6 楼抓。楼层名对上时，站到从地下 5 楼进来的落点旁边。
func (w *World) guardianCatchDest(name, floorName string) (floor, x, y, dir int, ok bool) {
	switch name {
	case "大地的守护兽", "水的守护兽", "火的守护兽", "风的守护兽":
	default:
		return
	}
	const catchFloor = 32006
	f := w.game.Floors[catchFloor]
	if f == nil || f.Name == "" || f.Name != floorName {
		return
	}
	x, y, dir, ok = w.standNear(catchFloor, 17, 20, 0)
	return catchFloor, x, y, dir, ok
}

// splitQuestWhere 把「名字（楼层名）」拆开。括号里得是真实的楼层名；名字本身带括号时整段当名字。
func splitQuestWhere(s string, floors map[string]bool) (name, floorName string) {
	if rest, ok := strings.CutSuffix(s, "）"); ok {
		if i := strings.LastIndex(rest, "（"); i >= 0 {
			fl := strings.TrimSpace(rest[i+len("（"):])
			nm := strings.TrimSpace(rest[:i])
			if nm != "" && floors[fl] {
				return nm, fl
			}
		}
	}
	return strings.TrimSpace(s), ""
}

// locateQuestNPC 按名字（以及楼层名，空的表示不限楼层）找 NPC。先用场上的实际位置，没有再看摆放资料。同名时取楼层编号、座标最小的一个。
func (w *World) locateQuestNPC(name, floorName string) (floor, x, y, dir int, ok bool) {
	if name == "" {
		return
	}
	best := int(^uint(0) >> 1)
	consider := func(fl, px, py, pdir int) {
		if floorName != "" {
			f := w.game.Floors[fl]
			if f == nil || f.Name != floorName {
				return
			}
		}
		if !ok || fl < best || (fl == best && (px < x || (px == x && py < y))) {
			floor, x, y, dir, best, ok = fl, px, py, pdir, fl, true
		}
	}
	for fl, es := range w.floors {
		for _, e := range es {
			if e.kind == "npc" && e.name == name {
				consider(fl, e.x, e.y, e.dir)
			}
		}
	}
	if ok {
		return
	}
	for fl, npcs := range w.game.NPCs {
		for i := range npcs {
			n := &npcs[i]
			if n.Name == name {
				consider(fl, n.X, n.Y, n.Dir)
			}
		}
	}
	return
}

// standNear 在 NPC 旁边找一格能走、不是传送点的位置，脸朝 NPC。先试它面前 1～2 格，再往外找到 6 格；实在没有就站到它那一格。
func (w *World) standNear(floor, x, y, face int) (sx, sy, dir int, ok bool) {
	f := w.game.Floors[floor]
	if f == nil {
		return
	}
	if face < 0 || face > 7 {
		face = 0
	}
	open := func(tx, ty int) bool {
		if !f.In(tx, ty) || !w.game.Tiles.Walkable(f, tx, ty) {
			return false
		}
		if _, warp := w.game.WarpAt(floor, tx, ty); warp {
			return false
		}
		return true
	}
	for dist := 1; dist <= 2; dist++ {
		for k := 0; k < 8; k++ {
			d := (face + k) % 8
			tx, ty := x+MOVE[d][0]*dist, y+MOVE[d][1]*dist
			if open(tx, ty) {
				return tx, ty, (d + 4) % 8, true
			}
		}
	}
	for dist := 3; dist <= 6; dist++ {
		for dx := -dist; dx <= dist; dx++ {
			for dy := -dist; dy <= dist; dy++ {
				if max(abs(dx), abs(dy)) != dist || !open(x+dx, y+dy) {
					continue
				}
				sx, sy := sign(-dx), sign(-dy)
				d := 0
				for i, m := range MOVE {
					if m[0] == sx && m[1] == sy {
						d = i
						break
					}
				}
				return x + dx, y + dy, d, true
			}
		}
	}
	if f.In(x, y) {
		return x, y, (face + 4) % 8, true
	}
	return
}

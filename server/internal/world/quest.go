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

// questHidden：不进任务面板的日志编号（JOT 巡回、转生条件提示、以及实际上接不到的活动/废弃任务等）。
func questHidden(id int) bool {
	switch {
	case id == 9001 || id == 9002 || id == 9101:
		return true
	case id == 49: // 海贼王的遗迹
		return true
	case id >= 51 && id <= 59: // 沙漠之鹰～乌力王等接不到的任务
		return true
	case id >= 63 && id <= 75: // 塔蜜缇雅～打海豚等活动/废弃任务
		return true
	}
	return false
}

// questLog 是 CHAR_JobDaily：挑出条件成立的行；同一编号多行时优先「已完成」。
// 9102（一至五转）、9103（六转）始终列出，不跟 jobdaily 条件走。
func (w *World) questLog(e *entity) []proto.QuestEntry {
	hints := w.questHints()
	best := map[int]proto.QuestEntry{}
	prefer := func(q proto.QuestEntry) {
		if cur, ok := best[q.ID]; ok {
			if questInProgress(cur.State) && !questInProgress(q.State) {
				best[q.ID] = q
			}
			return
		}
		best[q.ID] = q
	}
	for _, j := range w.game.Quests {
		if questHidden(j.ID) || j.ID == 9102 || j.ID == 9103 || !w.passCheck(e, j.Rule) {
			continue
		}
		prefer(proto.QuestEntry{
			ID:    j.ID,
			Name:  j.Name,
			State: j.State,
			Hint:  w.questAllHints(j.ID, hints),
		})
	}
	name9102, name9103 := "一至五转", "六转"
	for _, j := range w.game.Quests {
		switch j.ID {
		case 9102:
			name9102 = j.Name
		case 9103:
			name9103 = j.Name
		}
	}
	state9102 := "进行中"
	if e != nil && e.char.Trans >= 5 {
		state9102 = "已完成"
	} else if e == nil || e.char.Level <= 79 || !transCavesDone(e) {
		state9102 = "未满足"
	}
	prefer(proto.QuestEntry{
		ID:    9102,
		Name:  name9102,
		State: state9102,
		Hint:  w.spiritKingHint(e),
	})
	state9103 := "进行中"
	if e != nil && e.char.Trans >= 6 {
		state9103 = "已完成"
	} else if e == nil || e.char.Trans < 5 {
		state9103 = "未满足"
	}
	prefer(proto.QuestEntry{
		ID:    9103,
		Name:  name9103,
		State: state9103,
		Hint:  w.spiritSixHint(e),
	})
	out := make([]proto.QuestEntry, 0, len(best))
	for _, q := range best {
		out = append(out, q)
	}
	// 进行中在前、已完成在后；各大类内再按编号从小到大。资料本身是按编号排的，不排的话做到一半的任务会沉到后面。
	sort.SliceStable(out, func(i, j int) bool {
		ai, aj := questInProgress(out[i].State), questInProgress(out[j].State)
		if ai != aj {
			return ai
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// questAllHints：无视任务阶段，合并该日志编号在 jobdaily.txt 中所有相关事件的传送点提示。
func (w *World) questAllHints(diaryID int, hints map[int]string) string {
	if diaryID == 30 {
		return w.fourStonesHint()
	}
	if diaryID == 17 {
		return w.fiveBrothersHint()
	}
	if diaryID == 62 {
		return w.marefiaPowerHint()
	}
	if diaryID == 61 {
		return w.lerQuestHint()
	}
	seen := map[string]bool{}
	var out []string
	addParts := func(s string) {
		for _, p := range strings.Split(s, "、") {
			p = strings.TrimSpace(p)
			if p != "" && !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	for _, j := range w.game.Quests {
		if j.ID != diaryID {
			continue
		}
		if j.Hint != "" {
			addParts(w.questHintText(j.Hint))
		}
		for _, c := range strings.FieldsFunc(j.Rule, func(r rune) bool { return r == ',' || r == '&' }) {
			c = strings.TrimSpace(c)
			if n, ok := strings.CutPrefix(c, "NOWEV="); ok {
				addParts(hints[data.Atoi(n)])
			} else if n, ok := strings.CutPrefix(c, "ENDEV="); ok {
				addParts(hints[data.Atoi(n)])
			}
		}
	}
	return strings.Join(out, "、")
}

// questInProgress：状态里没有「完成」「结束」的算还在做（进行中、未完成，以及用道具记进度的那几行）。
// 「未完成」也含「完成」二字，仍算进行中。
func questInProgress(state string) bool {
	if strings.Contains(state, "未完成") {
		return true
	}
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
// 没有就叫"<NPC名>的委托"；提示是 NPC 名与楼层名；编号用 jobdaily 日志号（与「我的任务」一致），
// 没有对应日志时才退回事件旗标。同一个日志号只列一次（有好几段时取差最少的）。
// 排序：可接在前、未满足在后；各大类内再按编号从小到大。
func (w *World) availableQuests(e *entity) []proto.QuestEntry {
	type cand struct {
		entry    proto.QuestEntry
		miss     int  // 0 是可接
		selfPrev bool // 缺少同任务前一段（优先展示起始段，避免后续段条件少反而顶掉第一段）
	}
	logged := map[int]bool{}
	for _, q := range w.questLog(e) {
		logged[q.ID] = true
	}
	best := map[int]cand{} // key 是给客户端看的编号（日志号，或没有日志时的事件旗标）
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
				id := w.questDiaryIDOf(ev)
				if id <= 0 {
					id = ev
				} else if logged[id] || w.questDiaryNow(e, id) {
					// 同一日志号已在「进行中」或「已完成」里，整条都不再列可接
					continue
				}
				if questHidden(id) {
					continue
				}
				if c, seen := best[id]; seen && c.miss == 0 {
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
						// 金飞接取段：证明书与飞龙不当「还差」，仍列可接
						if !questJinfeiAccept(b) {
							continue // 做不到
						}
					}
				}
				selfPrev := false
				for _, m := range missing {
					if strings.HasPrefix(m, "先完成："+name) || strings.HasPrefix(m, "先接："+name) {
						selfPrev = true
						break
					}
				}
				if c, seen := best[id]; seen {
					if c.miss == 0 {
						continue
					}
					if len(missing) > 0 {
						if !c.selfPrev && selfPrev {
							continue
						}
						if c.selfPrev == selfPrev && c.miss <= len(missing) {
							continue
						}
					}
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
				best[id] = cand{entry: proto.QuestEntry{ID: id, Name: name, State: state, Hint: hint}, miss: len(missing), selfPrev: selfPrev}
			}
		}
	}
	// 补齐 jobdaily.txt 中其余尚未接取、也未命中 ExChangeMan REQUEST 的任务，确保「全部」始终可见每一条任务
	hints := w.questHints()
	for i := range w.game.Quests {
		j := &w.game.Quests[i]
		if j.ID <= 0 || questHidden(j.ID) || j.ID == 9102 || j.ID == 9103 || logged[j.ID] {
			continue
		}
		if _, seen := best[j.ID]; seen {
			continue
		}
		hint := ""
		ev := 0
		for _, c := range strings.FieldsFunc(j.Rule, func(r rune) bool { return r == ',' || r == '&' }) {
			c = strings.TrimSpace(c)
			if n, ok := strings.CutPrefix(c, "NOWEV="); ok {
				ev = data.Atoi(n)
				break
			}
			if n, ok := strings.CutPrefix(c, "ENDEV="); ok && ev == 0 {
				ev = data.Atoi(n)
			}
		}
		if j.Hint != "" {
			hint = w.questHintText(j.Hint)
		} else if ev > 0 && hints[ev] != "" {
			hint = hints[ev]
		}
		// 从对应事件的 ExChangeMan 段里提取满足条件（如前置任务、道具、等级、暗语等）
		var conds []string
		if ev > 0 {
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
						if !ok || data.Atoi(no) != ev {
							continue
						}
						if hint == "" {
							hint = n.npc.Name
							if fname != "" {
								hint += "（" + fname + "）"
							}
						}
						if kw, hasKw := data.ArgField(b, "KeyWord"); hasKw && strings.TrimSpace(kw) != "" {
							conds = append(conds, fmt.Sprintf("对%s说「%s」", n.npc.Name, strings.TrimSpace(kw)))
						}
						if w.exEventCheck(e, b, n) < 0 {
							if miss := w.questMissing(e, b, n, j.Name); len(miss) > 0 {
								conds = append(conds, miss...)
							}
						}
						if len(conds) > 0 {
							break
						}
					}
					if len(conds) > 0 {
						break
					}
				}
				if len(conds) > 0 {
					break
				}
			}
		}
		if hint == "" {
			hint = w.questAllHints(j.ID, hints)
		}
		if hint == "" {
			hint = j.Name
		}
		if len(conds) > 0 {
			// 去重
			seen := map[string]bool{}
			uniq := make([]string, 0, len(conds))
			for _, s := range conds {
				if !seen[s] {
					seen[s] = true
					uniq = append(uniq, s)
				}
			}
			hint += "　还差：" + strings.Join(uniq, "；")
			best[j.ID] = cand{entry: proto.QuestEntry{ID: j.ID, Name: j.Name, State: "未满足", Hint: hint}, miss: len(uniq)}
		} else {
			best[j.ID] = cand{entry: proto.QuestEntry{ID: j.ID, Name: j.Name, State: "可接", Hint: hint}, miss: 0}
		}
	}
	list := make([]cand, 0, len(best))
	for _, c := range best {
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool {
		ai, aj := list[i].miss == 0, list[j].miss == 0
		if ai != aj {
			return ai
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
// 同一句只列一次；先完成 / 先接的任务和这个任务同名（同一个任务的前一段）时，保留任务名并附上该段 NPC 提示。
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
			// 金飞接取：霍特雷敦直接给证明书，飞龙也到他那里再交，「还差」里都不列
			if questJinfeiAccept(b) && (questItemID(c) == 19697 || strings.Contains(c, "PET")) {
				continue
			}
			// 四圣石：不要求采石鉴定书 / 仙人钓竿 / 采伐许可证
			if id := questItemID(c); fourStonesWaivedItem(id) {
				continue
			}
			m := w.questNeed(e, c, name)
			if m == "" {
				ok = false
				break
			}
			if rest, found := strings.CutPrefix(m, "先完成："); found && rest == own {
				if h := w.questPrevHint(c); h != "" {
					m = fmt.Sprintf("先完成：%s（%s）", own, h)
				}
			} else if rest, found := strings.CutPrefix(m, "先接："); found && rest == own {
				if h := w.questPrevHint(c); h != "" {
					m = fmt.Sprintf("先接：%s（%s）", own, h)
				}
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

// questItemID：ITEM=n / ITEM=n*k 条件里的道具编号；不是道具条件则回 0。
func questItemID(c string) int {
	for _, op := range []string{"!=", "="} {
		if key, val, ok := strings.Cut(c, op); ok && key == "ITEM" {
			id, _, _ := strings.Cut(val, "*")
			return data.Atoi(id)
		}
	}
	return 0
}

// questJinfeiAccept：金飞任务接取段（EventNo 81，要飞龙宠物 + 证明书 19697）。
func questJinfeiAccept(b string) bool {
	no, _ := data.ArgField(b, "EventNo")
	if data.Atoi(no) != 81 {
		return false
	}
	ev, _ := data.ArgField(b, "EVENT")
	return strings.Contains(ev, "PET") && strings.Contains(ev, "19697")
}

// questPrevHint：从 ENDEV=n / NOWEV=n 条件里取出该前置事件对应的第一个 NPC 提示。
func (w *World) questPrevHint(c string) string {
	_, val, ok := strings.Cut(c, "=")
	if !ok {
		return ""
	}
	ev := data.Atoi(strings.TrimSpace(val))
	if ev <= 0 {
		return ""
	}
	h := w.questHints()[ev]
	if h == "" {
		return ""
	}
	first, _, _ := strings.Cut(h, "、")
	return first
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
			name := w.itemDefName(n)
			// 流浪铸造师（事件 85）：奇特的石头来自神秘老人任务
			if n == 19726 {
				return "带着：" + name + "（通过神秘老人任务获取）"
			}
			return "带着：" + name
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
	if j := w.questDiaryOf(ev); j != nil {
		return j.Name
	}
	return ""
}

// questDiaryIDOf：jobdaily 里 NOWEV=<事件> 那一行的日志编号；没有就回 0。
func (w *World) questDiaryIDOf(ev int) int {
	if j := w.questDiaryOf(ev); j != nil {
		return j.ID
	}
	return 0
}

// questDiaryOf：jobdaily 里条件写了 NOWEV=<事件> 的那一行。
func (w *World) questDiaryOf(ev int) *data.JobDaily {
	key := fmt.Sprintf("NOWEV=%d", ev)
	for i := range w.game.Quests {
		j := &w.game.Quests[i]
		for _, c := range strings.FieldsFunc(j.Rule, func(r rune) bool { return r == ',' || r == '&' }) {
			if strings.TrimSpace(c) == key {
				return j
			}
		}
	}
	return nil
}

// questDiaryNow：这个日志编号对应的「进行中」行里，是否已有任一 NOWEV 旗标正在进行。
func (w *World) questDiaryNow(e *entity, diaryID int) bool {
	for _, j := range w.game.Quests {
		if j.ID != diaryID || !strings.Contains(j.State, "进行") {
			continue
		}
		for _, c := range strings.FieldsFunc(j.Rule, func(r rune) bool { return r == ',' || r == '&' }) {
			if n, ok := strings.CutPrefix(strings.TrimSpace(c), "NOWEV="); ok {
				if e.eventNow(data.Atoi(n)) {
					return true
				}
			}
		}
	}
	return false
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

// fiveBrothersHint：五兄弟之谜（ID 17）按顺序：吉诺 → 1～5 楼正确答案 → 奇洛斯。
// 答案 NPC 都叫「表示选择的图像」，提示里改写成答案文字，双击按坐标传送。
func (w *World) fiveBrothersHint() string {
	targets := []struct {
		name  string
		floor int
	}{
		{"吉诺", 31701},
		{"青", 31701},     // 地下1楼：最轻的人龙
		{"424KG", 31702},  // 地下2楼：水火人龙体重
		{"火风", 31703},   // 地下3楼：红人龙属性
		{"地", 31704},     // 地下4楼：绿人龙属性
		{"火", 31705},     // 地下5楼：最弱的属性
		{"奇洛斯", 31705},
	}
	var out []string
	for _, t := range targets {
		if f := w.game.Floors[t.floor]; f != nil && f.Name != "" {
			out = append(out, t.name+"（"+f.Name+"）")
		} else {
			out = append(out, t.name)
		}
	}
	return strings.Join(out, "、")
}

// fiveBrothersAnswerPos：五兄弟各层正确答案选项的坐标（ev28_5 / 8 / 12 / 15 / 19）。
func (w *World) fiveBrothersAnswerPos(name, floorName string) (floor, x, y int, ok bool) {
	type pos struct {
		floor, x, y int
	}
	answers := map[string]pos{
		"青":    {31701, 8, 5},
		"424KG": {31702, 43, 43},
		"火风":  {31703, 27, 43},
		"地":    {31704, 40, 22},
		"火":    {31705, 17, 40},
	}
	p, found := answers[name]
	if !found {
		return
	}
	f := w.game.Floors[p.floor]
	if f == nil || f.Name == "" || (floorName != "" && f.Name != floorName) {
		return
	}
	return p.floor, p.x, p.y, true
}

// marefiaPowerHint：玛蕾菲雅全新宠物力量之谜（ID 62）按任务流程固定顺序。
func (w *World) marefiaPowerHint() string {
	targets := []struct {
		name  string
		floor int // 0 表示不拼楼层名（名称已自带说明，或同名楼层需区分）
	}{
		{"老学者", 31201},
		{"吉萨拉奇", 3200},
		{"逃走呼拔拔的骨", 200}, // 南岛加鲁卡 (668,647) 附近
		{"乌鲁力的药剂师", 3305},
		{"矿工沃夫伊", 5100},
		{"伊拉", 30016},
		{"火山落石", 30017},
		{"火的使者", 30026}, // 水晶洞窟核心（不是深红 9 楼那两位）
		{"女神蒂亚特", 21015}, // 绿珀石也是她给的，不再单列传送
		{"绿水晶矿", 30022}, // 须带绿珀石 3900 才会遇敌，掉绿色水晶石
		{"蓝水晶矿", 30023},
		{"红水晶矿", 30024},
		{"黄水晶矿", 30025},
	}
	var out []string
	for _, t := range targets {
		if t.floor > 0 {
			if f := w.game.Floors[t.floor]; f != nil && f.Name != "" {
				out = append(out, t.name+"（"+f.Name+"）")
				continue
			}
		}
		out = append(out, t.name)
	}
	return strings.Join(out, "、")
}

// lerQuestHint：雷尔任务（日志 61）传送点用四大精灵名（骨头阶段会传到可开战的位置）。
func (w *World) lerQuestHint() string {
	return "弗斯温蒂（玛丽娜丝渔村）、大地精灵、阿葵丽雅、沙拉曼达、雷尔（伊甸乐园主人官邸）"
}

// fourStonesHint：四圣石任务（ID 30）按固定顺序只保留指定的 7 个传送点。
func (w *World) fourStonesHint() string {
	targets := []struct {
		floor int
		name  string
	}{
		{0, "玛丽娜丝"},
		{500, "泰坦队队员"},
		{500, "萨姆吉尔"},
		{0, "泰坦队长"},
		{5541, "考古家"},
		{0, "爱丽儿队长"},
		{0, "米兰达队长"},
	}
	var out []string
	for _, t := range targets {
		fl := t.floor
		if fl == 0 {
			if foundFl, _, _, _, ok := w.locateQuestNPC(t.name, ""); ok {
				fl = foundFl
			}
		}
		if f := w.game.Floors[fl]; f != nil && f.Name != "" {
			out = append(out, t.name+"（"+f.Name+"）")
		} else {
			out = append(out, t.name)
		}
	}
	return strings.Join(out, "、")
}

// transCavesDone：转生前置四大洞窟（事件 39/40/42/46）是否都已完成。
func transCavesDone(e *entity) bool {
	for _, ev := range transNeedEvents {
		if !e.eventDone(ev) {
			return false
		}
	}
	return true
}

// spiritKingHint：一至五转（9102）。「找」只列精灵王传送点；「还差」列等级与四大洞窟完成状况。
func (w *World) spiritKingHint(e *entity) string {
	find := "精灵王"
	if f := w.game.Floors[32021]; f != nil && f.Name != "" {
		find += "（" + f.Name + "）"
	}
	var miss []string
	if e == nil || e.char.Level <= 79 {
		miss = append(miss, "等级达到80：未完成")
	} else {
		miss = append(miss, "等级达到80：已完成")
	}
	caves := []struct {
		ev   int
		name string
	}{
		{39, "琉璃洞窟"},
		{40, "深红洞窟"},
		{42, "玄黄洞窟"},
		{46, "碧青洞窟"},
	}
	for _, c := range caves {
		st := "未完成"
		if e != nil && e.eventDone(c.ev) {
			st = "已完成"
		}
		miss = append(miss, c.name+"："+st)
	}
	return find + "　还差：" + strings.Join(miss, "；")
}

// spiritSixHint：六转（9103）。「找」精灵王；「还差」列四大洞窟与六转条件。
// 二转长老宠、魔界之门的碎片只作提示（不加完成判断）；碎片注明由雷尔任务获得。
func (w *World) spiritSixHint(e *entity) string {
	find := "精灵王"
	if f := w.game.Floors[32021]; f != nil && f.Name != "" {
		find += "（" + f.Name + "）"
	}
	done := func(ev int) bool { return e != nil && e.eventDone(ev) }
	st := func(ok bool) string {
		if ok {
			return "已完成"
		}
		return "未完成"
	}
	miss := []string{
		"琉璃洞窟：" + st(done(39)),
		"深红洞窟：" + st(done(40)),
		"玄黄洞窟：" + st(done(42)),
		"碧青洞窟：" + st(done(46)),
		"萨姆吉尔任务：" + st(done(63)),
		"泪之石任务：" + st(done(136)),
		"雷尔任务：" + st(done(175) && done(176)),
		"二转长老宠（乌力乌力/凯比/克克尔/威伯）",
		"魔界之门的碎片（雷尔任务获得）",
	}
	return find + "　还差：" + strings.Join(miss, "；")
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

// questHints：事件编号 → "NPC 名（楼层名）" 清单（最多 5 个）。看的是任务交换 NPC（ExChangeMan）参数里各段的 EventNo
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
		if seen[id][where] || len(lists[id]) >= 15 {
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
			// 哥亚山小猪传情：乌力米仅有风景对白（EventNo:7），不进传送提示
			if n.Name == "乌力米" {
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
	addNamed(200, "伊布", 39)              // 琉璃洞窟：交日记，EventNo 是 -1；NpcWarp 会换位，传送用固定点
	addNamed(20309, "不死鸟", 40)           // 深红洞窟：EVENT:NOWEV=40，EventNo 是 -1
	addNamed(100, "姆哈萨", 41)             // 玄黄洞窟：刚接上只显示 41，姆哈萨的 EventNo 是 42
	addNamed(11107, "梦德（族长）", 42)        // 玄黄洞窟：接到 42 之后不再显示 41，族长就从提示里消失
	addNamed(1300, "村姑", 9, 11, 12)      // 梦德洞窟：霍特尔村姑（交守护石）
	addNamed(1200, "村姑", 10, 11, 12)     // 梦德洞窟：柯尔克村姑（两石交完领黄色大首饰，EndSetFlg:9）
	addNamed(1400, "卡坦的年轻人", 9, 10)      // 梦德洞窟：9/10 段也能传去卡坦
	addNamed(500, "泰坦队队员", 64)            // 四圣石任务：刚接 64 时即可直接传送去泰坦队队员
	addNamed(500, "萨姆吉尔", 65)             // 四圣石任务：五十年前的波拉岛萨姆吉尔（mary02，领取两份公文 18551/18552）
	addNamed(5501, "萨姆吉尔", 63)            // 萨姆吉尔任务（29）：给药换五颗勾玉（poru/samugiru，固定在 5501 (43,5)）
	addNamed(1013, "老爷爷的孙女", 63)         // 萨姆吉尔任务（29）：用勾玉换萨姆吉尔的首饰（poru/girl）
	addNamed(5541, "水贩", 64)               // 四圣石任务：第四颗圣石相关 NPC（EventNo 为 -1）
	addNamed(5541, "考古家", 64)
	addNamed(5542, "口渴的队员", 64)
	addNamed(5542, "爱丽考古队队长", 64)
	addNamed(5543, "负责人", 64)
	addNamed(100, "盗贼", 9, 10, 11)       // 梦德洞窟：井边暗语传送员，进 11101
	addNamed(11107, "梦德（族长）", 9, 10, 11) // 梦德洞窟：拿两颗守护石，EventNo 是 -1
	addNamed(8027, "洛林", 136)            // 泪之石：女戒换项链，EVENT:NOWEV=136，EventNo 是 -1
	addNamed(20105, "咍罗山的医生", 1)         // 塔姆塔姆村药草：拿哈罗的香草，EventNo 是 -1
	// 盐矿任务（事件 86/87）：去哈罗山顶找医生拿心脏病草药（2401）；交采盐证给盐商比兹才结案（ENDEV=73）
	addNamed(20105, "咍罗山的医生", 86, 87)
	addNamed(7109, "沙尔特", 86, 87)
	addNamed(7019, "盐商比兹", 86, 87)
	// 水怪任务（事件 88/89）：巴克进地下水路；C 线找克拉肯拿绿蛙（ENDEV=88+89）结案，
	// A 线还完小水怪后再找近卫长拿双头叉（EndSetFlg:88）才结案（jobdaily 要两边旗标都齐）
	addNamed(7001, "副园长巴克", 88, 89)
	addNamed(7200, "近卫长邬莉叶", 88, 89)
	addNamed(60213, "水怪克拉肯", 88, 89)
	// 小小战士大大志向（事件 98–105）：伊吉欧→雅修买特产→再找伊吉欧→席巴恩/席思→英嘉；
	// 欧司马交古瓜训练；汉斯/卡尔夫收千年枪铠（102）并发铠/枪（105）；古瓜收回特产换谢礼
	addNamed(7000, "伊吉欧", 98, 99, 100, 101, 102, 103, 104, 105)
	addNamed(3008, "欧司马", 98, 99, 100, 101, 102, 103, 104, 105)
	addNamed(2009, "雅修", 98, 99, 100, 101, 102, 103, 104, 105)
	addNamed(7134, "席巴恩", 98, 99, 100, 101, 102, 103, 104, 105)
	addNamed(7133, "英嘉", 98, 99, 100, 101, 102, 103, 104, 105)
	addNamed(7129, "汉斯", 101, 102, 104, 105)
	addNamed(7129, "卡尔夫", 101, 102, 104, 105)
	addNamed(7130, "古瓜", 98, 102, 103)
	// 拯救布洛多多（事件 125）：帕加已由 EventNo:125 自动入列；
	// 布洛乌乌、布洛沙达、地城东北老人、山洞第四层阿谷拔、山顶阿谷拔
	addNamed(60072, "布洛乌乌", 125)
	addNamed(60072, "布洛沙达", 125)
	if f := w.game.Floors[7107]; f != nil {
		where := "地城老人"
		if f.Name != "" {
			where += "（" + f.Name + "）"
		}
		add(125, where)
	}
	addNamed(60066, "阿谷拔", 125)  // 萨伊洛山洞第四层：签名与骨头
	addNamed(60068, "阿谷拔", 125)  // 萨伊洛山顶：真身发布洛多多
	addNamed(60077, "库沙达", 125) // 交还布洛多多后才 EndSetFlg:125
	// 火神祭（事件 110）：德夫已由 EventNo/EndSetFlg 自动入列；祭司拉法特给火把（EventNo:-1）；
	// 四种火山肉在火山洞窟 1～4 层遇敌
	if f := w.game.Floors[7302]; f != nil {
		where := "祭司拉法特"
		if f.Name != "" {
			where += "（" + f.Name + "）"
		}
		add(110, where)
	}
	// 火灵勇士（事件 111）：辛克莱尔 / 赫肯豪已由 EventNo:111 自动入列；
	// 沙拉曼达发火魔法戒指3 才 EndSetFlg:111，补传送点
	addNamed(60313, "沙拉曼达", 111)
	for _, name := range []string{"火山拉斯基", "火山瑞德宝", "火山耶普鲁", "火山贝洛波波"} {
		for _, z := range w.encounterZones(name) {
			where := name
			if fl := w.game.Floors[z.Floor]; fl != nil && fl.Name != "" {
				where += "（" + fl.Name + "）"
			}
			add(110, where)
		}
	}
	// 火城黑虎（事件 112）：十二年前蒙达村 / 试炼洞窟第一层的葳娜，以及试炼洞窟四层四种咒语片段
	addNamed(7351, "葳娜", 112)  // 十二年前的葳娜（12年前蒙达村）
	addNamed(60308, "葳娜", 112) // 试炼洞窟第一层的葳娜
	for _, name := range []string{"神圣毛宝", "神圣戈登尔顿", "神圣加耶布斯", "神圣斑尼迪克"} {
		for _, z := range w.encounterZones(name) {
			where := name
			if fl := w.game.Floors[z.Floor]; fl != nil && fl.Name != "" {
				where += "（" + fl.Name + "）"
			}
			add(112, where)
		}
	}
	// 风城小猪（事件 113/121）：伊塔是 WarpMan，无 EventNo，需补传送
	addNamed(60343, "伊塔", 113, 121)
	// 贪婪的林务局长（事件 115）：战斗型布鲁斯壮 / 柯比罗尔（EventNo:-1）
	addNamed(7454, "布鲁斯壮", 115)
	addNamed(7024, "柯比罗尔", 115)
	// 水城顽皮公主（事件 116/124）：阿葵丽雅发戒指才 EndSetFlg:117 结案
	addNamed(60215, "阿葵丽雅", 116, 124)
	// 三墀蛇王（事件 165）：蛇王本身由 EventNo:165 自动入列（第一）；
	// 美鲁娜线先找邦恩达鲁拿信，故邦恩达鲁排第二；再帖尼姆 / 采石所管理人 / 族长帕鲁
	addNamed(31003, "族长邦恩达鲁", 165)
	addNamed(31805, "帖尼姆", 165)
	addNamed(31902, "采石所管理人", 165)
	addNamed(31103, "族长帕鲁", 165)
	addNamed(10701, "怪力的小阵", 13)         // 老人萨顿的请求：盗贼的洞窟地下 1 楼，掉萨顿家的衣服
	addNamed(10703, "铁壁的小守", 13)         // 老人萨顿的请求：盗贼的洞窟地下 3 楼，掉萨顿家的斧头
	addNamed(10705, "疾风的咪雅", 13)         // 老人萨顿的请求：盗贼的洞窟地下 5 楼，掉萨顿家的头盔
	addNamed(20507, "看守用水的科巴尔特", 18, 19) // 伐木任务：最下层要水，EventNo 是 -1
	addNamed(20508, "造斧专家哈恩", 18, 19)    // 伐木任务：各阶段始终显示铁匠哈恩的传送
	addNamed(5582, "布兰恩002", 81)         // 金飞：被 PC 团带走的布兰恩002（波拉山谷；同名时传到楼层号较小的 5580）
	addNamed(5106, "达那的长老", 30, 54, 29)  // 黄金羚羊：达那村长老（长老房间）
	addNamed(5005, "福尔德的长老", 30, 54, 29) // 黄金羚羊：福尔德村长老
	// 黄金羚羊之谜：装备心性之镜后，在采石场 6 楼遇敌「精灵的使者」打真实之眼
	for _, z := range w.encounterZones("精灵的使者") {
		where := "精灵的使者"
		if f := w.game.Floors[z.Floor]; f != nil && f.Name != "" {
			where += "（" + f.Name + "）"
		}
		add(30, where)
		add(54, where)
		add(29, where)
	}
	// 四宝玉之谜（事件 45）：宝珠怪不在 NPC 身上，是遇敌区域里的敌人，每个会出现的楼层列一个（双击传到区域里）。
	for _, name := range []string{"宝珠地", "宝珠水", "宝珠风", "宝珠火"} {
		for _, z := range w.encounterZones(name) {
			where := name
			if f := w.game.Floors[z.Floor]; f != nil && f.Name != "" {
				where += "（" + f.Name + "）"
			}
			add(45, where)
		}
	}
	// 动物园任务（事件 83）：园丁（伊甸园 7000 (171,72)）、抓雷尔胖、抓波波顿、凶恶的格尔希洛、不良少年
	addNamed(7000, "园丁", 83)
	add(83, "雷尔胖（伊甸园）")
	add(83, "波波顿（伊甸园）")
	add(83, "凶恶的格尔希洛（伊甸园）")
	add(83, "不良少年（黑色的服）")
	add(83, "不良少年（黑色的旗子）")
	// 神秘老人任务（事件 84）：找宠物的小孩、奇特的石头、１层石柱、回报神秘老人拿 LV2 戒指（NpcWarp 已锁定）
	addNamed(7000, "找宠物的小孩", 84)
	addNamed(60016, "奇特的石头", 84)
	addNamed(60011, "石柱", 84)
	addNamed(7000, "神秘老人", 84)
	// 流浪铸造师（事件 85）：交奇特的石头换加工投掷石
	addNamed(7000, "流浪铸造师", 85)
	// 龙穴之谜（事件 17）：三种龙是遇敌（４／５／６楼，需带龙的魅力之笛）；７楼奖励龙已由 ExChangeMan 提示
	for _, name := range []string{"疾速之龙", "刚气之龙", "钢格之龙"} {
		for _, z := range w.encounterZones(name) {
			where := name
			if f := w.game.Floors[z.Floor]; f != nil && f.Name != "" {
				where += "（" + f.Name + "）"
			}
			add(17, where)
		}
	}
	// 打矿（事件 27）：阿斯马尔原石是遇敌，阿斯玛鲁矿山１～３楼都有
	for _, z := range w.encounterZones("阿斯马尔原石") {
		where := "阿斯马尔原石"
		if f := w.game.Floors[z.Floor]; f != nil && f.Name != "" {
			where += "（" + f.Name + "）"
		}
		add(27, where)
	}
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
		floor, x, y, dir, label, ok := w.questWarpDest(e, hint)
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
func (w *World) questWarpDest(e *entity, hint string) (floor, x, y, dir int, label string, ok bool) {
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
		var fl, nx, ny, nd int
		var found bool
		if name == "萨姆吉尔" && floorName == "五十年前的波拉岛" {
			// 五十年前的波拉岛有多个同名萨姆吉尔，四圣石任务给公文的是 (306, 316) 的 mary02
			fl, nx, ny, nd, found = 500, 306, 316, 6, true
		} else if name == "雷尔" && (floorName == "" || floorName == "伊甸乐园主人官邸") {
			// 同名多层：任务完成后/已结175打雷尔→8519；交力量→8518；否则接任务→7021
			if e != nil && e.eventDone(175) && (e.eventDone(176) || e.eventNow(176)) {
				fl, nx, ny, nd, found = 8519, 29, 25, 6, true
			} else if e != nil && e.eventNow(175) &&
				w.hasItem(e, 20601) && w.hasItem(e, 20602) && w.hasItem(e, 20603) && w.hasItem(e, 20604) {
				fl, nx, ny, nd, found = 8518, 29, 25, 6, true
			} else {
				fl, nx, ny, nd, found = 7021, 29, 25, 6, true
			}
		} else if name == "弗斯温蒂" || name == "风精灵" {
			// 骨头阶段：开战用 (48,71)；否则找弗斯温蒂本人 (46,71)
			if e != nil && e.eventNow(175) && e.eventNow(176) && !w.hasItem(e, 20608) {
				fl, nx, ny, nd, found = 2000, 48, 71, 4, true
			} else {
				fl, nx, ny, nd, found = w.locateQuestNPC("弗斯温蒂", "")
			}
		} else if name == "大地精灵" || name == "地精灵" {
			// 骨头阶段：8514 可开战的地精灵；否则大地精灵本人
			if e != nil && e.eventNow(175) && e.eventNow(176) && !w.hasItem(e, 20605) {
				fl, nx, ny, nd, found = 8514, 47, 32, 6, true
			} else {
				fl, nx, ny, nd, found = w.locateQuestNPC("大地精灵", "")
			}
		} else if name == "阿葵丽雅" || name == "水精灵" {
			if e != nil && e.eventNow(175) && e.eventNow(176) && !w.hasItem(e, 20606) {
				fl, nx, ny, nd, found = 8515, 13, 11, 4, true
			} else {
				fl, nx, ny, nd, found = w.locateQuestNPC("阿葵丽雅", "")
			}
		} else if name == "沙拉曼达" || name == "火精灵" {
			// 骨头阶段：8516 可开战的火精灵；否则火精灵火山洞窟本人（火灵勇士发戒指 60313 (29,15)）
			if e != nil && e.eventNow(175) && e.eventNow(176) && !w.hasItem(e, 20607) {
				fl, nx, ny, nd, found = 8516, 29, 15, 4, true
			} else {
				fl, nx, ny, nd, found = 60313, 29, 15, 4, true
			}
		} else if name == "雷尔胖" && floorName == "伊甸园" {
			// 动物园任务：1 级雷尔胖出没区（伊甸园 7000，(119,57)-(132,82)），取区内可行走格子
			if sx, sy, ok := w.walkableInRect(7000, 119, 57, 132, 82); ok {
				return 7000, sx, sy, 4, part, true
			}
		} else if name == "波波顿" && floorName == "伊甸园" {
			// 动物园任务：可捕捉波波顿出没区（伊甸园 7000，(162,170)-(184,183)），取区内可行走格子
			if sx, sy, ok := w.walkableInRect(7000, 162, 170, 184, 183); ok {
				return 7000, sx, sy, 4, part, true
			}
		} else if name == "凶恶的格尔希洛" && floorName == "伊甸园" {
			// 动物园任务：凶悍的格尔希洛B（掉 19716）出没区（伊甸园 7000，(18,150)-(32,164)）
			if sx, sy, ok := w.walkableInRect(7000, 18, 150, 32, 164); ok {
				return 7000, sx, sy, 4, part, true
			}
		} else if name == "不良少年（黑色的服）" {
			// 动物园任务：不良少年C（掉 19717 黑色的服）出没区（伊甸园 7000，(98,140)-(118,149)）
			if sx, sy, ok := w.walkableInRect(7000, 98, 140, 118, 149); ok {
				return 7000, sx, sy, 4, part, true
			}
		} else if name == "不良少年（黑色的旗子）" {
			// 动物园任务：不良少年A（掉 19718 黑色的旗子）出没区（伊甸地下通道第一层 60041）
			if sx, sy, ok := w.walkableInRect(60041, 1, 1, 50, 40); ok {
				return 60041, sx, sy, 4, part, true
			}
		} else if name == "找宠物的小孩" {
			// 神秘老人任务：固定 7000 (115,157)，已去掉 NpcWarp 换位
			fl, nx, ny, nd, found = 7000, 115, 157, 5, true
		} else if name == "奇特的石头" {
			// 神秘老人任务：固定 60016 (6,6)，已去掉 NpcWarp 换位
			fl, nx, ny, nd, found = 60016, 6, 6, 5, true
		} else if name == "石柱" {
			// 神秘老人任务：幻影之界１层石柱，固定 60011 (7,4)
			fl, nx, ny, nd, found = 60011, 7, 4, 5, true
		} else if name == "神秘老人" {
			// 神秘老人任务：回报拿 LV2 魔法戒指，固定 7000 (105,96)
			fl, nx, ny, nd, found = 7000, 105, 96, 5, true
		} else if name == "咍罗山的医生" || name == "哈罗山顶的医生" || name == "哈罗山的医生" {
			// 盐矿任务：咍罗山的医生；固定 20105 (16,20)
			fl, nx, ny, nd, found = 20105, 16, 20, 6, true
		} else if name == "祭司拉法特" {
			// 火神祭：NPC 名是拉法特，提示用祭司拉法特；火山道场祭坛 7302 (22,21)
			fl, nx, ny, nd, found = 7302, 22, 21, 4, true
		} else if name == "布洛乌乌" {
			// 拯救布洛多多：库沙达洞窟第一层 60072 (69,72)
			fl, nx, ny, nd, found = 60072, 69, 72, 2, true
		} else if name == "布洛沙达" {
			// 拯救布洛多多：库沙达洞窟第一层 60072 (44,48)
			fl, nx, ny, nd, found = 60072, 44, 48, 4, true
		} else if name == "地城老人" {
			// 拯救布洛多多：塔耳塔地城东北区提到阿谷拔的老人（citizen34）7107 (12,17)
			fl, nx, ny, nd, found = 7107, 12, 17, 6, true
		} else if name == "阿谷拔" && floorName == "萨伊洛山顶" {
			// 拯救布洛多多：山顶真身阿谷拔；萨伊洛山顶 60068 (14,21)
			fl, nx, ny, nd, found = 60068, 14, 21, 6, true
		} else if name == "阿谷拔" && (floorName == "" || floorName == "萨伊洛山洞第四层") {
			// 拯救布洛多多：给签名与骨头的阿谷拔；萨伊洛山洞第四层 60066 (52,49)
			fl, nx, ny, nd, found = 60066, 52, 49, 6, true
		} else if name == "库沙达" {
			// 拯救布洛多多：交还布洛多多结案；库沙达洞窟第四层 60077 (40,40)
			fl, nx, ny, nd, found = 60077, 40, 40, 6, true
		} else if name == "欧司马" {
			// 小小战士大大志向：加加百人道场师傅的房间 3008 (24,14) 交古瓜训练
			fl, nx, ny, nd, found = 3008, 24, 14, 6, true
		} else if name == "雅修" {
			// 小小战士大大志向：玛丽娜丝便利商店买尼斯特产
			fl, nx, ny, nd, found = 2009, 18, 44, 6, true
		} else if name == "伊塔" {
			// 风城小猪：三间都叫「伊塔工作室」，真伊塔在 60343 (23,21)
			fl, nx, ny, nd, found = 60343, 23, 21, 4, true
		} else if name == "布鲁斯壮" {
			// 贪婪的林务局长：战斗型工头在 7454（同名对话型在 7453）
			fl, nx, ny, nd, found = 7454, 10, 8, 6, true
		} else if name == "柯比罗尔" {
			// 贪婪的林务局长：战斗型局长在 7024（同名对话型在 7015）
			fl, nx, ny, nd, found = 7024, 16, 3, 4, true
		} else if name == "阿葵丽雅" {
			// 水城顽皮公主：水精灵洞窟 60215 (13,11)
			fl, nx, ny, nd, found = 60215, 13, 11, 4, true
		} else if name == "逃走呼拔拔的骨" {
			// 玛蕾菲雅力量：南岛（加鲁卡）悬崖附近，带竖琴打逃走的呼拔拔
			if sx, sy, ok := w.walkableInRect(200, 658, 637, 678, 657); ok {
				return 200, sx, sy, 4, part, true
			}
			fl, nx, ny, nd, found = 200, 668, 647, 4, true
		} else if name == "火山落石" {
			// 玛蕾菲雅力量：火山裂缝通道 30017 (41,87)
			fl, nx, ny, nd, found = 30017, 41, 87, 4, true
		} else if name == "火的使者" && (floorName == "" || floorName == "水晶洞窟核心") {
			// 玛蕾菲雅力量：水晶洞窟核心 30026；深红 9 楼另有同名 NPC
			fl, nx, ny, nd, found = 30026, 11, 14, 4, true
		} else if name == "绿水晶矿" || name == "绿色水晶石" {
			if sx, sy, ok := w.walkableInRect(30022, 20, 20, 40, 40); ok {
				return 30022, sx, sy, 4, part, true
			}
		} else if name == "蓝水晶矿" || name == "蓝色水晶石" {
			if sx, sy, ok := w.walkableInRect(30023, 20, 20, 40, 40); ok {
				return 30023, sx, sy, 4, part, true
			}
		} else if name == "红水晶矿" || name == "红色水晶石" {
			if sx, sy, ok := w.walkableInRect(30024, 20, 20, 40, 40); ok {
				return 30024, sx, sy, 4, part, true
			}
		} else if name == "黄水晶矿" || name == "黄色水晶石" {
			if sx, sy, ok := w.walkableInRect(30025, 20, 20, 40, 40); ok {
				return 30025, sx, sy, 4, part, true
			}
		} else if name == "精灵王" {
			// 漆黑洞窟转生：地下 20 楼精灵王固定位
			fl, nx, ny, nd, found = 32021, 31, 28, 6, true
		} else if name == "伊布" {
			// 琉璃洞窟：NpcWarp 会换位，传到出生点（也是换位列表之一）
			fl, nx, ny, nd, found = 200, 158, 1005, 6, true
		} else if afl, ax, ay, aok := w.fiveBrothersAnswerPos(name, floorName); aok {
			// 五兄弟之谜：各层正确答案选项（都叫「表示选择的图像」）
			fl, nx, ny, nd, found = afl, ax, ay, 4, true
		} else {
			fl, nx, ny, nd, found = w.locateQuestNPC(name, floorName)
		}
		if !found {
			if fl, nx, ny, nd, stood := w.guardianCatchDest(name, floorName); stood {
				return fl, nx, ny, nd, part, true
			}
			if fl, nx, ny, nd, stood := w.encounterDest(name, floorName); stood {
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

// guardianCatchDest：漆黑任务的「抓守护兽」传到地下 6 楼。楼层名对上时，站到从地下 5 楼进来的落点旁边。
func (w *World) guardianCatchDest(name, floorName string) (floor, x, y, dir int, ok bool) {
	if name != "抓守护兽" {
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

// encounterZone 是一个遇敌区域（encount.txt 的一行）的楼层与矩形（闭区间）。
type encounterZone struct {
	Floor, X1, Y1, X2, Y2 int
}

// encounterZones：会遇到这个名字的敌人的遇敌区域（enemy1 里同名的敌人 → 含它的队伍（group1）→ 用到这些队伍、机率大于 0、
// 优先度不为 0 的区域（encount.txt））。区域按 encount.txt 的顺序回传。
func (w *World) encounterZones(name string) []encounterZone {
	if name == "" {
		return nil
	}
	foes := map[int]bool{}
	for id, en := range w.game.Battle.Enemies {
		if en != nil && en.Name == name {
			foes[id] = true
		}
	}
	teams := map[int]bool{}
	for gid, g := range w.game.Battle.Groups {
		if g == nil {
			continue
		}
		for _, eid := range g.Enemies {
			if foes[eid] {
				teams[gid] = true
				break
			}
		}
	}
	var out []encounterZone
	for _, a := range w.game.Battle.Areas {
		if a.ZOrder == 0 {
			continue
		}
		for i, gid := range a.Groups {
			if teams[gid] && i < len(a.GroupProbs) && a.GroupProbs[i] > 0 {
				out = append(out, encounterZone{a.Floor, a.X1, a.Y1, a.X2, a.Y2})
				break
			}
		}
	}
	return out
}

// walkableInRect 在指定楼层的矩形区域内找离中心最近、可行走且非传送点的格子。
func (w *World) walkableInRect(floor, x1, y1, x2, y2 int) (x, y int, ok bool) {
	f := w.game.Floors[floor]
	if f == nil {
		return 0, 0, false
	}
	cx, cy := (x1+x2)/2, (y1+y2)/2
	best := -1
	for tx := x1; tx <= x2; tx++ {
		for ty := y1; ty <= y2; ty++ {
			if !f.In(tx, ty) || !w.game.Tiles.Walkable(f, tx, ty) {
				continue
			}
			if _, warp := w.game.WarpAt(floor, tx, ty); warp {
				continue
			}
			if d := (tx-cx)*(tx-cx) + (ty-cy)*(ty-cy); best < 0 || d < best {
				best, x, y = d, tx, ty
			}
		}
	}
	return x, y, best >= 0
}

// encounterDest：遇敌区域（宝珠怪这类敌人）传到区域里离中心最近、走得到、不是传送点的一格。楼层名对不上（非空时）就不算。
func (w *World) encounterDest(name, floorName string) (floor, x, y, dir int, ok bool) {
	for _, z := range w.encounterZones(name) {
		f := w.game.Floors[z.Floor]
		if f == nil || (floorName != "" && f.Name != floorName) {
			continue
		}
		cx, cy := (z.X1+z.X2)/2, (z.Y1+z.Y2)/2
		best := -1
		for tx := z.X1; tx <= z.X2; tx++ {
			for ty := z.Y1; ty <= z.Y2; ty++ {
				if !f.In(tx, ty) || !w.game.Tiles.Walkable(f, tx, ty) {
					continue
				}
				if _, warp := w.game.WarpAt(z.Floor, tx, ty); warp {
					continue
				}
				if d := (tx-cx)*(tx-cx) + (ty-cy)*(ty-cy); best < 0 || d < best {
					best, x, y = d, tx, ty
				}
			}
		}
		if best >= 0 {
			return z.Floor, x, y, 0, true
		}
	}
	return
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

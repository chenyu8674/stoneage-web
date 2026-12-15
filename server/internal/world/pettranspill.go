package world

import (
	"sa/server/internal/data"
)

// usePetTransPill 是 ITEM_petTransPill：对宠物使用，模拟满属性玛蕾菲雅（50/50/50/50）的转生效果。
// 参数 "1" / "2" 表示一转丹 / 二转丹；条件不足时提示，不消耗道具。
func (w *World) usePetTransPill(e *entity, slot int, def *data.ItemDef, pet *Pet, petSlot int) {
	want := data.Atoi(def.Argument) // 转生后要达到的转数（1 或 2）
	if want < 1 {
		want = 1
	}
	if pet == nil {
		w.sysMsg(e, "道具 "+def.Name+"仅限宠物使用。", colorYellow)
		return
	}
	switch {
	case e.pets.Ride == petSlot:
		w.sysMsg(e, "骑乘中的宠物不能转生喔！", colorYellow)
		return
	case pet.Level < 80:
		w.sysMsg(e, "接受转生祝福的宠物必需要等级80以上喔！", colorYellow)
		return
	case pet.TempNo == transPetRebel || pet.TempNo == transPetRebl2:
		w.sysMsg(e, "这只宠物不能转生喔！", colorYellow)
		return
	case pet.Trans >= 2:
		w.sysMsg(e, "这只宠物已经接受过祝福了喔！", colorYellow)
		return
	case pet.Trans+1 != want:
		if want == 1 {
			w.sysMsg(e, "这只宠物已经转生过了，请使用二转的宠物转生丹。", colorYellow)
		} else if pet.Trans == 0 {
			w.sysMsg(e, "这只宠物还没一转，请先使用一转的宠物转生丹。", colorYellow)
		} else {
			w.sysMsg(e, "这只宠物已经接受过祝福了喔！", colorYellow)
		}
		return
	}
	temp := w.game.Battle.Temps[pet.TempNo]
	if temp == nil {
		w.sysMsg(e, "这只宠物不能转生喔！", colorYellow)
		return
	}
	if !w.applyFullMarefiaPetTrans(e, pet, temp) {
		w.sysMsg(e, "转生失败了。", colorYellow)
		return
	}
	w.useUp(e, slot)
	w.sysMsg(e, pet.displayName()+" 接受了转生丹的祝福！", colorWhite)
	w.petsChanged(e)
	w.itemsChanged(e)
}

// applyFullMarefiaPetTrans 按满石玛蕾菲雅（50,50,50,50）重算成长并 GetNewPet。
func (w *World) applyFullMarefiaPetTrans(p *entity, pet *Pet, temp *data.EnemyTemp) bool {
	ma := [4]int{50, 50, 50, 50}
	alloc := func(a [4]int) (v [4]int, sum int) {
		for i := range a {
			v[i] = max(1, a[i])
			sum += v[i]
		}
		return
	}
	maN, total1 := alloc(ma)
	total1 = max(0, min(150, total1))
	pa, total2 := alloc(pet.Alloc)
	ans := petTransAns(total1, total2, pet.Level, pet.Rank, pet.Trans)
	total := total1 + total2*4
	if total <= 0 {
		return false
	}
	var work [4]int
	for i := range work {
		work[i] = ans * (maN[i] + pa[i]*4) / total
	}
	w.petReborn(p, pet, temp, work, ma)
	return true
}

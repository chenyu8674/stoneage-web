package data

// 私服追加的道具编号（避开 itemset6 已占用的编号）。
const (
	PetTransPill1ID = 30000 // 宠物转生丹（一转）
	PetTransPill2ID = 30001 // 宠物转生丹（二转）
)

// registerCustomItems 在读完 itemset6 后追加本服道具。
func registerCustomItems(items map[int]*ItemDef) {
	pill := func(id int, name, memo, arg string, cost int) *ItemDef {
		return &ItemDef{
			ID: id, Name: name, SecretName: name, Memo: memo,
			Argument: arg, UseFunc: "ITEM_petTransPill",
			Image: 22372, Cost: cost, Type: ItemOther, Field: 2, Target: 1,
			Level: 0, MaxPile: 10, MagicID: -1,
		}
	}
	items[PetTransPill1ID] = pill(PetTransPill1ID, "宠物转生丹（一转）",
		"对宠物使用：模拟满属性玛蕾菲雅的一转效果（需等级80以上、未转生）", "1", 100000)
	items[PetTransPill2ID] = pill(PetTransPill2ID, "宠物转生丹（二转）",
		"对宠物使用：模拟满属性玛蕾菲雅的二转效果（需等级80以上、已一转）", "2", 200000)
}

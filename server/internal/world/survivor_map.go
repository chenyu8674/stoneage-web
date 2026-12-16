package world

// 幸存者固定地图区：合成楼层，与大地图隔离。
// 推进方向：整体从右下（出生/准备）向左上（战斗终点）推进。

import "sa/server/internal/data"

const (
	SurvivorPrepFloor  = 91001 // 准备区
	SurvivorFightFloor = 91002 // 战斗区
	survivorMapW       = 36
	survivorMapH       = 28
	// 出生在右下角一带
	survivorSpawnX = 30
	survivorSpawnY = 23
	// 通向战斗 / 终点在左上角一带
	survivorGateX = 6
	survivorGateY = 5
	survivorBossX = 5
	survivorBossY = 4
	survivorWalkTile = 5000 // 取自萨伊那斯出生点可走地块
)

// IsSurvivorFloor 是否为幸存者专用地图。
func IsSurvivorFloor(floor int) bool {
	return floor == SurvivorPrepFloor || floor == SurvivorFightFloor
}

// SurvivorSpawn 准备区出生点（右下）。
func SurvivorSpawn() (floor, x, y int) {
	return SurvivorPrepFloor, survivorSpawnX, survivorSpawnY
}

// FightSpawn 战斗区出生点（右下入口）。
func FightSpawn() (floor, x, y int) {
	return SurvivorFightFloor, survivorSpawnX, survivorSpawnY
}

func makeSurvivorFloor(id int, name string) *data.Floor {
	n := survivorMapW * survivorMapH
	tiles := make([]uint16, n)
	objs := make([]uint16, n)
	for i := range tiles {
		tiles[i] = survivorWalkTile
	}
	// 左上偏深、右下偏浅：用物件点标出「向左上推进」的疏密感（纯装饰，全可走）
	for y := 0; y < survivorMapH; y++ {
		for x := 0; x < survivorMapW; x++ {
			// 越靠左上越「前线」：稀疏留白；右下更密实出生区
			distTL := x + y
			if distTL < 10 && (x+y*3)%7 == 0 {
				objs[y*survivorMapW+x] = 0
			}
		}
	}
	return &data.Floor{
		ID: id, Name: name, Palette: 0,
		W: survivorMapW, H: survivorMapH,
		Tiles: tiles, Objs: objs,
	}
}

// ensureSurvivorFloors 把幸存者楼层挂进本线路的 Game.Floors（各线路共享同一 Game 指针时只写一次即可）。
func ensureSurvivorFloors(game *data.Game) {
	if game == nil {
		return
	}
	if game.Floors == nil {
		game.Floors = map[int]*data.Floor{}
	}
	if game.Floors[SurvivorPrepFloor] == nil {
		game.Floors[SurvivorPrepFloor] = makeSurvivorFloor(SurvivorPrepFloor, "幸存者准备区")
	}
	if game.Floors[SurvivorFightFloor] == nil {
		game.Floors[SurvivorFightFloor] = makeSurvivorFloor(SurvivorFightFloor, "幸存者战斗区")
	}
}

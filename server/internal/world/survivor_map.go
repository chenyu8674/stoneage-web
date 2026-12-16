package world

// 幸存者固定地图区：合成楼层，与大地图隔离。

import "sa/server/internal/data"

const (
	SurvivorPrepFloor  = 91001 // 准备区
	SurvivorFightFloor = 91002 // 战斗区
	survivorMapW       = 24
	survivorMapH       = 18
	survivorSpawnX     = 12
	survivorSpawnY     = 9
	survivorWalkTile   = 5000 // 取自萨伊那斯出生点可走地块
)

// IsSurvivorFloor 是否为幸存者专用地图。
func IsSurvivorFloor(floor int) bool {
	return floor == SurvivorPrepFloor || floor == SurvivorFightFloor
}

// SurvivorSpawn 准备区出生点。
func SurvivorSpawn() (floor, x, y int) {
	return SurvivorPrepFloor, survivorSpawnX, survivorSpawnY
}

// FightSpawn 战斗区出生点。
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

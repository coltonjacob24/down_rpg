package game

type FloorEntities struct {
	NPCs    []NPC
	Enemies []Enemy
	Coins   []Coin
	Chests  []Chest
}

func NewFloorEntities() *FloorEntities {
	return &FloorEntities{
		NPCs:    make([]NPC, 0),
		Enemies: make([]Enemy, 0),
		Coins:   make([]Coin, 0),
		Chests:  make([]Chest, 0),
	}
}

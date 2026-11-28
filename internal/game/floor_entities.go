package game

type FloorEntities struct {
	NPCs    []NPC
	Enemies []Enemy
}

func NewFloorEntities() *FloorEntities {
	return &FloorEntities{
		NPCs:    make([]NPC, 0),
		Enemies: make([]Enemy, 0),
	}
}

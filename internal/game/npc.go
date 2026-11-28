package game

import "github.com/coltonjacob24/down_rpg/internal/game/world"

type NPCType int

const (
	NPCShroomie NPCType = iota
	NPCMolekin
)

type NPC struct {
	Type     NPCType
	Name     string
	Position world.Position
}

func (n NPC) Icon() string {
	switch n.Type {
	case NPCShroomie:
		return ShroomieSymbol
	case NPCMolekin:
		return MolekinSymbol
	default:
		return "?"
	}
}

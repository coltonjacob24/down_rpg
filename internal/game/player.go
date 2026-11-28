package game

import (
	"errors"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

// Direction represents one of the four cardinal movement directions.
type Direction int

const (
	North Direction = iota
	South
	East
	West
)

// PlayerStats contains the player's current attributes.
type PlayerStats struct {
	Health     int
	MaxHealth  int
	Thirst     int
	Hunger     int
	Sanity     int
	MaxSanity  int
	PowerLevel int
	Toughness  int
	Speed      float64
	Agility    float64
}

// Player represents the player character in the game world.
type Player struct {
	Position  world.Position
	Icon      string
	Stats     PlayerStats
	Inventory Inventory

	FlashlightOn            bool
	FlashlightBattery       int
	FlashlightDrainProgress int

	SanityDrainProgress int

	MovesSinceThirstLoss int
	MovesSinceHungerLoss int
}

var (
	ErrInvalidFloor    = errors.New("cannot create player: invalid floor")
	ErrInvalidEntrance = errors.New("cannot create player: entrance is not valid")
)

// NewPlayer creates a player at the floor's entrance.
func NewPlayer(floor *world.Floor) (*Player, error) {
	if floor == nil {
		return nil, ErrInvalidFloor
	}

	if floor.TileAt(floor.Entrance) != world.TileEntrance {
		return nil, ErrInvalidEntrance
	}

	return &Player{
		Position: floor.Entrance,
		Icon:     "@",
		Stats: PlayerStats{
			Health:     100,
			MaxHealth:  100,
			Thirst:     100,
			Hunger:     100,
			Sanity:     100,
			MaxSanity:  100,
			PowerLevel: 1,
			Toughness:  0,
			Speed:      1.0,
			Agility:    1.0,
		},
		Inventory:         NewStartingInventory(),
		FlashlightOn:      false,
		FlashlightBattery: 100,
	}, nil
}

// Move attempts to move the player one tile in the specified direction.
func (p *Player) Move(floor *world.Floor, direction Direction) bool {
	if p == nil || floor == nil {
		return false
	}

	destination := p.Position

	switch direction {
	case North:
		destination.Y--
	case South:
		destination.Y++
	case East:
		destination.X++
	case West:
		destination.X--
	default:
		return false
	}

	if !isWalkable(floor.TileAt(destination)) {
		return false
	}

	p.Position = destination
	// Update survival needs after successful movement.
	p.MovesSinceThirstLoss++
	p.MovesSinceHungerLoss++

	if p.MovesSinceThirstLoss >= 10 {
		p.Stats.Thirst = max(0, p.Stats.Thirst-1)
		p.MovesSinceThirstLoss = 0
	}

	if p.MovesSinceHungerLoss >= 20 {
		p.Stats.Hunger = max(0, p.Stats.Hunger-1)
		p.MovesSinceHungerLoss = 0
	}

	return true
}

// AtExit reports whether the player is standing on the floor exit.
func (p *Player) AtExit(floor *world.Floor) bool {
	if p == nil || floor == nil {
		return false
	}

	return p.Position == floor.Exit &&
		floor.TileAt(p.Position) == world.TileExit
}

// isWalkable reports whether a tile can be traversed by the player.
func isWalkable(tile world.Tile) bool {
	switch tile {
	case world.TileFloor,
		world.TileCorridor,
		world.TileDoor,
		world.TileEntrance,
		world.TileExit:
		return true
	default:
		return false
	}
}

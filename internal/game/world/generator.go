package world

import (
	"fmt"
	"math/rand"
)

// GeneratorConfig controls the dimensions and room placement of a floor.
type GeneratorConfig struct {
	Width  int
	Height int

	MinRooms int
	MaxRooms int

	MinRoomWidth  int
	MaxRoomWidth  int
	MinRoomHeight int
	MaxRoomHeight int

	// MaxAttempts limits how many placement attempts are made.
	MaxAttempts int
}

// DefaultGeneratorConfig returns a reasonable starting configuration.
func DefaultGeneratorConfig() GeneratorConfig {
	return GeneratorConfig{
		Width:  80,
		Height: 40,

		MinRooms: 6,
		MaxRooms: 10,

		MinRoomWidth:  5,
		MaxRoomWidth:  12,
		MinRoomHeight: 4,
		MaxRoomHeight: 8,

		MaxAttempts: 500,
	}
}

// Generator creates procedural floors.
type Generator struct {
	config GeneratorConfig
}

// NewGenerator creates a generator using the supplied configuration.
func NewGenerator(config GeneratorConfig) (*Generator, error) {
	if err := validateConfig(config); err != nil {
		return nil, err
	}

	return &Generator{
		config: config,
	}, nil
}

// Generate creates a floor using the supplied random seed.
func (g *Generator) Generate(seed int64) (*Floor, error) {
	rng := rand.New(rand.NewSource(seed))

	floor := NewFloor(g.config.Width, g.config.Height, seed)

	targetRooms := rng.Intn(
		g.config.MaxRooms-g.config.MinRooms+1,
	) + g.config.MinRooms

	attempts := 0

	for len(floor.Rooms) < targetRooms &&
		attempts < g.config.MaxAttempts {
		attempts++

		room := Room{
			ID:     len(floor.Rooms) + 1,
			Width:  randomRange(rng, g.config.MinRoomWidth, g.config.MaxRoomWidth),
			Height: randomRange(rng, g.config.MinRoomHeight, g.config.MaxRoomHeight),
		}

		// Keep the outermost map tiles as walls.
		maxX := g.config.Width - room.Width - 1
		maxY := g.config.Height - room.Height - 1

		if maxX < 1 || maxY < 1 {
			continue
		}

		room.X = rng.Intn(maxX) + 1
		room.Y = rng.Intn(maxY) + 1

		if g.overlapsExistingRoom(floor, room) {
			continue
		}

		floor.Rooms = append(floor.Rooms, room)
		carveRoom(floor, room)
	}

	if len(floor.Rooms) < g.config.MinRooms {
		return nil, fmt.Errorf(
			"could only place %d of at least %d required rooms after %d attempts",
			len(floor.Rooms),
			g.config.MinRooms,
			attempts,
		)
	}

	connectRooms(floor, rng)
	placeEntrancesAndExits(floor)

	return floor, nil
}

// overlapsExistingRoom reports whether a candidate room overlaps an
// existing room or comes too close to it.
//
// The one-tile margin preserves a wall between neighboring rooms.
func (g *Generator) overlapsExistingRoom(floor *Floor, candidate Room) bool {
	for _, existing := range floor.Rooms {
		separated := candidate.X+candidate.Width < existing.X ||
			existing.X+existing.Width < candidate.X ||
			candidate.Y+candidate.Height < existing.Y ||
			existing.Y+existing.Height < candidate.Y

		if !separated {
			return true
		}
	}

	return false
}

// carveRoom changes the tiles inside a room to floor tiles.
func carveRoom(floor *Floor, room Room) {
	for y := room.Y; y < room.Y+room.Height; y++ {
		for x := room.X; x < room.X+room.Width; x++ {
			floor.SetTile(Position{X: x, Y: y}, TileFloor)
		}
	}
}

// randomRange returns a random integer between min and max, inclusive.
func randomRange(rng *rand.Rand, min, max int) int {
	return rng.Intn(max-min+1) + min
}

func validateConfig(config GeneratorConfig) error {
	if config.Width < 5 || config.Height < 5 {
		return fmt.Errorf("floor dimensions must be at least 5x5")
	}

	if config.MinRooms < 1 {
		return fmt.Errorf("minimum room count must be at least 1")
	}

	if config.MaxRooms < config.MinRooms {
		return fmt.Errorf("maximum room count cannot be less than minimum room count")
	}

	if config.MinRoomWidth < 3 || config.MinRoomHeight < 3 {
		return fmt.Errorf("minimum room dimensions must be at least 3x3")
	}

	if config.MaxRoomWidth < config.MinRoomWidth ||
		config.MaxRoomHeight < config.MinRoomHeight {
		return fmt.Errorf("maximum room dimensions cannot be less than minimum dimensions")
	}

	if config.MaxRoomWidth > config.Width-2 ||
		config.MaxRoomHeight > config.Height-2 {
		return fmt.Errorf("maximum room dimensions must fit inside the floor")
	}

	if config.MaxAttempts < config.MinRooms {
		return fmt.Errorf("maximum attempts must be at least the minimum room count")
	}

	return nil
}

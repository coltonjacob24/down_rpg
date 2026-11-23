package world

import (
	"strings"
	"testing"
)

func TestGeneratorCreatesRooms(t *testing.T) {
	config := DefaultGeneratorConfig()

	generator, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("failed to create generator: %v", err)
	}

	floor, err := generator.Generate(12345)
	if err != nil {
		t.Fatalf("failed to generate floor: %v", err)
	}

	if len(floor.Rooms) < config.MinRooms {
		t.Fatalf(
			"expected at least %d rooms, got %d",
			config.MinRooms,
			len(floor.Rooms),
		)
	}

	if len(floor.Rooms) > config.MaxRooms {
		t.Fatalf(
			"expected no more than %d rooms, got %d",
			config.MaxRooms,
			len(floor.Rooms),
		)
	}
}

func TestGeneratorRoomsDoNotOverlap(t *testing.T) {
	generator, err := NewGenerator(DefaultGeneratorConfig())
	if err != nil {
		t.Fatalf("failed to create generator: %v", err)
	}

	floor, err := generator.Generate(12345)
	if err != nil {
		t.Fatalf("failed to generate floor: %v", err)
	}

	for i := 0; i < len(floor.Rooms); i++ {
		for j := i + 1; j < len(floor.Rooms); j++ {
			a := floor.Rooms[i]
			b := floor.Rooms[j]

			overlap := a.X <= b.X+b.Width-1 &&
				a.X+a.Width-1 >= b.X &&
				a.Y <= b.Y+b.Height-1 &&
				a.Y+a.Height-1 >= b.Y

			if overlap {
				t.Errorf("rooms %d and %d overlap", a.ID, b.ID)
			}
		}
	}
}

func TestGeneratorIsDeterministic(t *testing.T) {
	generator, err := NewGenerator(DefaultGeneratorConfig())
	if err != nil {
		t.Fatalf("failed to create generator: %v", err)
	}

	first, err := generator.Generate(98765)
	if err != nil {
		t.Fatalf("first generation failed: %v", err)
	}

	second, err := generator.Generate(98765)
	if err != nil {
		t.Fatalf("second generation failed: %v", err)
	}

	if len(first.Rooms) != len(second.Rooms) {
		t.Fatal("same seed produced different room counts")
	}

	for i := range first.Rooms {
		if first.Rooms[i] != second.Rooms[i] {
			t.Errorf(
				"room %d differs: first=%+v second=%+v",
				i,
				first.Rooms[i],
				second.Rooms[i],
			)
		}
	}
}

func TestGeneratorConnectsAllRooms(t *testing.T) {
	generator, err := NewGenerator(DefaultGeneratorConfig())
	if err != nil {
		t.Fatalf("failed to create generator: %v", err)
	}

	floor, err := generator.Generate(12345)
	if err != nil {
		t.Fatalf("failed to generate floor: %v", err)
	}

	start := floor.Rooms[0].Center()

	visited := make(map[Position]bool)
	queue := []Position{start}
	visited[start] = true

	directions := []Position{
		{X: 0, Y: -1},
		{X: 0, Y: 1},
		{X: -1, Y: 0},
		{X: 1, Y: 0},
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, direction := range directions {
			next := Position{
				X: current.X + direction.X,
				Y: current.Y + direction.Y,
			}

			if visited[next] || !floor.InBounds(next) {
				continue
			}

			tile := floor.TileAt(next)
			if tile != TileFloor &&
				tile != TileCorridor &&
				tile != TileEntrance &&
				tile != TileExit {
				continue
			}

			visited[next] = true
			queue = append(queue, next)
		}
	}

	for _, room := range floor.Rooms {
		center := room.Center()

		if !visited[center] {
			t.Errorf("room %d is not connected to the dungeon", room.ID)
		}
	}
}

func TestFloorRenderDimensions(t *testing.T) {
	floor := NewFloor(20, 10, 12345)

	rendered := floor.Render()
	lines := strings.Split(rendered, "\n")

	if len(lines) != floor.Height {
		t.Fatalf(
			"expected %d rendered rows, got %d",
			floor.Height,
			len(lines),
		)
	}

	for y, line := range lines {
		if len(line) != floor.Width {
			t.Errorf(
				"row %d: expected width %d, got %d",
				y,
				floor.Width,
				len(line),
			)
		}
	}
}

func TestGeneratorPlacesEntranceAndExit(t *testing.T) {
	generator, err := NewGenerator(DefaultGeneratorConfig())
	if err != nil {
		t.Fatalf("failed to create generator: %v", err)
	}

	floor, err := generator.Generate(12345)
	if err != nil {
		t.Fatalf("failed to generate floor: %v", err)
	}

	if !floor.InBounds(floor.Entrance) {
		t.Fatal("entrance is outside floor boundaries")
	}

	if !floor.InBounds(floor.Exit) {
		t.Fatal("exit is outside floor boundaries")
	}

	if floor.TileAt(floor.Entrance) != TileEntrance {
		t.Error("entrance tile was not placed correctly")
	}

	if floor.TileAt(floor.Exit) != TileExit {
		t.Error("exit tile was not placed correctly")
	}

	if floor.Entrance == floor.Exit {
		t.Error("entrance and exit should not share a position")
	}
}

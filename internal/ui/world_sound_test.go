package ui

import (
	"math/rand"
	"testing"

	"github.com/coltonjacob24/down_rpg/internal/game"
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func TestEmitWorldSoundAudible(t *testing.T) {
	floor := world.NewFloor(10, 10, 1)

	// Create an open area.
	for y := 1; y < 9; y++ {
		for x := 1; x < 9; x++ {
			floor.SetTile(world.Position{X: x, Y: y}, world.TileFloor)
		}
	}

	floor.Entrance = world.Position{X: 1, Y: 1}
	floor.SetTile(floor.Entrance, world.TileEntrance)

	player, err := game.NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	model := Model{
		floor:    floor,
		player:   player,
		messages: []string{},
	}

	sound := game.WorldSound{
		Source:   game.WorldSoundEnvironment,
		Message:  "Something scrapes against the stone.",
		Position: player.Position,
		Volume:   5,
	}

	if !model.emitWorldSound(sound) {
		t.Fatal("expected player to hear the sound")
	}

	if len(model.messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(model.messages))
	}

	if model.messages[0] != sound.Message {
		t.Errorf("expected message %q, got %q",
			sound.Message, model.messages[0])
	}
}

func TestEmitWorldSoundOutOfRange(t *testing.T) {
	floor := world.NewFloor(10, 10, 1)

	for y := 1; y < 9; y++ {
		for x := 1; x < 9; x++ {
			floor.SetTile(world.Position{X: x, Y: y}, world.TileFloor)
		}
	}

	floor.Entrance = world.Position{X: 1, Y: 1}
	floor.SetTile(floor.Entrance, world.TileEntrance)

	player, err := game.NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	model := Model{
		floor:    floor,
		player:   player,
		messages: []string{},
	}

	sound := game.WorldSound{
		Source:   game.WorldSoundEnvironment,
		Message:  "Something scrapes against the stone.",
		Position: world.Position{X: 8, Y: 8},
		Volume:   1,
	}

	if model.emitWorldSound(sound) {
		t.Fatal("expected player not to hear the sound")
	}

	if len(model.messages) != 0 {
		t.Fatalf("expected no messages, got %d", len(model.messages))
	}
}

func TestRandomEnvironmentalSoundPositionReturnsValidPosition(t *testing.T) {
	floor := world.NewFloor(10, 10, 1)

	for y := 1; y < 9; y++ {
		for x := 1; x < 9; x++ {
			floor.SetTile(world.Position{X: x, Y: y}, world.TileFloor)
		}
	}

	floor.Entrance = world.Position{X: 1, Y: 1}
	floor.SetTile(floor.Entrance, world.TileEntrance)

	player, err := game.NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	model := Model{
		floor:            floor,
		player:           player,
		environmentalRNG: rand.New(rand.NewSource(42)),
	}

	position, ok := model.randomEnvironmentalSoundPosition(5)
	if !ok {
		t.Fatal("expected a valid environmental sound position")
	}

	if !floor.InBounds(position) {
		t.Fatalf("position %v is outside floor bounds", position)
	}

	if position == player.Position {
		t.Fatal("environmental sound position should not be the player's position")
	}

	if floor.TileAt(position) == world.TileWall {
		t.Fatal("environmental sound position should not be a wall")
	}
}

func TestRandomEnvironmentalSoundPositionNeverSelectsWallOrPlayer(t *testing.T) {
	floor := world.NewFloor(10, 10, 1)

	for y := 1; y < 9; y++ {
		for x := 1; x < 9; x++ {
			floor.SetTile(world.Position{X: x, Y: y}, world.TileFloor)
		}
	}

	floor.Entrance = world.Position{X: 1, Y: 1}
	floor.SetTile(floor.Entrance, world.TileEntrance)

	player, err := game.NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	model := Model{
		floor:            floor,
		player:           player,
		environmentalRNG: rand.New(rand.NewSource(42)),
	}

	for i := 0; i < 1000; i++ {
		position, ok := model.randomEnvironmentalSoundPosition(5)
		if !ok {
			t.Fatal("expected a valid position")
		}

		if position == player.Position {
			t.Fatalf("iteration %d: selected player's position %v", i, position)
		}

		if floor.TileAt(position) == world.TileWall {
			t.Fatalf("iteration %d: selected wall at %v", i, position)
		}
	}
}

func TestRandomEnvironmentalSoundPositionNoValidPosition(t *testing.T) {
	floor := world.NewFloor(5, 5, 1)

	// Make the entire floor impassable.
	for y := 0; y < floor.Height; y++ {
		for x := 0; x < floor.Width; x++ {
			floor.SetTile(world.Position{X: x, Y: y}, world.TileWall)
		}
	}

	// The entrance must remain valid for player creation.
	floor.Entrance = world.Position{X: 2, Y: 2}
	floor.SetTile(floor.Entrance, world.TileEntrance)

	player, err := game.NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	model := Model{
		floor:            floor,
		player:           player,
		environmentalRNG: rand.New(rand.NewSource(42)),
	}

	position, ok := model.randomEnvironmentalSoundPosition(5)
	if ok {
		t.Fatalf("expected no valid position, got %v", position)
	}
}

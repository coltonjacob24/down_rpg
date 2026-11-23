package game

import (
	"testing"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func createTestFloor() *world.Floor {
	floor := world.NewFloor(10, 10, 12345)

	// Create a small walkable path.
	floor.Entrance = world.Position{X: 2, Y: 2}
	floor.Exit = world.Position{X: 4, Y: 2}

	floor.SetTile(floor.Entrance, world.TileEntrance)
	floor.SetTile(world.Position{X: 3, Y: 2}, world.TileCorridor)
	floor.SetTile(floor.Exit, world.TileExit)

	return floor
}

func TestNewPlayerStartsAtEntrance(t *testing.T) {
	floor := createTestFloor()

	player, err := NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	if player.Position != floor.Entrance {
		t.Errorf(
			"expected player at entrance %v, got %v",
			floor.Entrance,
			player.Position,
		)
	}
}

func TestPlayerMovesThroughCorridor(t *testing.T) {
	floor := createTestFloor()

	player, err := NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	moved := player.Move(floor, East)

	if !moved {
		t.Fatal("expected player to move east")
	}

	expected := world.Position{X: 3, Y: 2}
	if player.Position != expected {
		t.Errorf("expected position %v, got %v", expected, player.Position)
	}
}

func TestPlayerCannotMoveThroughWall(t *testing.T) {
	floor := createTestFloor()

	player, err := NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	moved := player.Move(floor, North)

	if moved {
		t.Fatal("player should not move through a wall")
	}

	if player.Position != floor.Entrance {
		t.Errorf("player position changed unexpectedly: %v", player.Position)
	}
}

func TestPlayerCannotMoveOutsideFloor(t *testing.T) {
	floor := createTestFloor()

	player, err := NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	player.Position = world.Position{X: 0, Y: 0}

	moved := player.Move(floor, North)

	if moved {
		t.Fatal("player should not move outside the floor")
	}
}

func TestPlayerReachesExit(t *testing.T) {
	floor := createTestFloor()

	player, err := NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	if player.AtExit(floor) {
		t.Fatal("player should not start at the exit")
	}

	player.Move(floor, East)
	player.Move(floor, East)

	if !player.AtExit(floor) {
		t.Fatal("player should be at the exit")
	}
}

func TestNewPlayerRejectsInvalidFloor(t *testing.T) {
	_, err := NewPlayer(nil)

	if err != ErrInvalidFloor {
		t.Errorf("expected ErrInvalidFloor, got %v", err)
	}
}

func TestNewPlayerRejectsInvalidEntrance(t *testing.T) {
	floor := world.NewFloor(10, 10, 12345)

	_, err := NewPlayer(floor)

	if err != ErrInvalidEntrance {
		t.Errorf("expected ErrInvalidEntrance, got %v", err)
	}
}

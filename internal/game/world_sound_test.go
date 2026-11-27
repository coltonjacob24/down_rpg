package game

import (
	"testing"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func TestWorldSoundCanHear(t *testing.T) {
	tests := []struct {
		name     string
		sound    WorldSound
		listener world.Position
		want     bool
	}{
		{
			name: "listener at source",
			sound: WorldSound{
				Position: world.Position{X: 5, Y: 5},
				Volume:   3,
			},
			listener: world.Position{X: 5, Y: 5},
			want:     true,
		},
		{
			name: "listener within range",
			sound: WorldSound{
				Position: world.Position{X: 5, Y: 5},
				Volume:   3,
			},
			listener: world.Position{X: 7, Y: 6},
			want:     true,
		},
		{
			name: "listener exactly at maximum range",
			sound: WorldSound{
				Position: world.Position{X: 5, Y: 5},
				Volume:   3,
			},
			listener: world.Position{X: 8, Y: 5},
			want:     true,
		},
		{
			name: "listener outside range",
			sound: WorldSound{
				Position: world.Position{X: 5, Y: 5},
				Volume:   3,
			},
			listener: world.Position{X: 9, Y: 5},
			want:     false,
		},
		{
			name: "zero volume",
			sound: WorldSound{
				Position: world.Position{X: 5, Y: 5},
				Volume:   0,
			},
			listener: world.Position{X: 5, Y: 5},
			want:     false,
		},
		{
			name: "negative volume",
			sound: WorldSound{
				Position: world.Position{X: 5, Y: 5},
				Volume:   -1,
			},
			listener: world.Position{X: 5, Y: 5},
			want:     false,
		},
	}

	// Create an open floor so sound can propagate.
	floor := world.NewFloor(12, 12, 1)

	for y := 1; y < 11; y++ {
		for x := 1; x < 11; x++ {
			floor.SetTile(
				world.Position{X: x, Y: y},
				world.TileFloor,
			)
		}
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.sound.CanHear(floor, tt.listener)

			if got != tt.want {
				t.Errorf("CanHear() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWorldSoundBlockedByWall(t *testing.T) {
	floor := world.NewFloor(7, 7, 1)

	// Open a straight corridor.
	for x := 1; x <= 5; x++ {
		floor.SetTile(
			world.Position{X: x, Y: 3},
			world.TileFloor,
		)
	}

	// Place a wall between the source and listener.
	floor.SetTile(
		world.Position{X: 3, Y: 3},
		world.TileWall,
	)

	sound := WorldSound{
		Position: world.Position{X: 1, Y: 3},
		Volume:   5,
	}

	listener := world.Position{X: 5, Y: 3}

	if sound.CanHear(floor, listener) {
		t.Error("listener should not hear sound through a wall")
	}
}

func TestWorldSoundTravelsAroundCorner(t *testing.T) {
	floor := world.NewFloor(7, 7, 1)

	// Create an L-shaped corridor.
	for x := 1; x <= 3; x++ {
		floor.SetTile(
			world.Position{X: x, Y: 3},
			world.TileCorridor,
		)
	}

	for y := 3; y <= 5; y++ {
		floor.SetTile(
			world.Position{X: 3, Y: y},
			world.TileCorridor,
		)
	}

	sound := WorldSound{
		Position: world.Position{X: 1, Y: 3},
		Volume:   4,
	}

	listener := world.Position{X: 3, Y: 5}

	if !sound.CanHear(floor, listener) {
		t.Error("listener should hear sound traveling around a corner")
	}
}

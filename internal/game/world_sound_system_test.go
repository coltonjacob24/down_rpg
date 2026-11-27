package game

import (
	"testing"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func TestAudibleWorldSound(t *testing.T) {
	floor := world.NewFloor(10, 10, 1)

	for y := 1; y < 9; y++ {
		for x := 1; x < 9; x++ {
			floor.SetTile(
				world.Position{X: x, Y: y},
				world.TileFloor,
			)
		}
	}

	sound := WorldSound{
		Source:   WorldSoundEnvironment,
		Message:  "Something scrapes against the stone.",
		Position: world.Position{X: 2, Y: 2},
		Volume:   3,
	}

	playerPosition := world.Position{X: 4, Y: 2}

	got, ok := AudibleWorldSound(sound, floor, playerPosition)

	if !ok {
		t.Fatal("expected player to hear the sound")
	}

	if got.Message != sound.Message {
		t.Errorf("message = %q, want %q", got.Message, sound.Message)
	}
}

func TestAudibleWorldSoundOutOfRange(t *testing.T) {
	floor := world.NewFloor(10, 10, 1)

	for y := 1; y < 9; y++ {
		for x := 1; x < 9; x++ {
			floor.SetTile(
				world.Position{X: x, Y: y},
				world.TileFloor,
			)
		}
	}

	sound := WorldSound{
		Source:   WorldSoundEnvironment,
		Message:  "Something scrapes against the stone.",
		Position: world.Position{X: 2, Y: 2},
		Volume:   2,
	}

	playerPosition := world.Position{X: 5, Y: 2}

	_, ok := AudibleWorldSound(sound, floor, playerPosition)

	if ok {
		t.Error("player should not hear a sound outside its range")
	}
}

func TestAudibleWorldSoundEmptyMessage(t *testing.T) {
	floor := world.NewFloor(10, 10, 1)

	sound := WorldSound{
		Source:   WorldSoundEnvironment,
		Position: world.Position{X: 2, Y: 2},
		Volume:   3,
	}

	_, ok := AudibleWorldSound(
		sound,
		floor,
		world.Position{X: 2, Y: 2},
	)

	if ok {
		t.Error("sound without a message should not be returned")
	}
}

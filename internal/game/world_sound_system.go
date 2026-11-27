package game

import (
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

// AudibleWorldSound returns a sound if the player can hear it.
func AudibleWorldSound(
	sound WorldSound,
	floor *world.Floor,
	playerPosition world.Position,
) (WorldSound, bool) {
	if sound.Message == "" {
		return WorldSound{}, false
	}

	if !sound.CanHear(floor, playerPosition) {
		return WorldSound{}, false
	}

	return sound, true
}

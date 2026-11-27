package game

import "github.com/coltonjacob24/down_rpg/internal/game/world"

// EnvironmentalSound defines a genuine sound the environment can produce.
type EnvironmentalSound struct {
	ID      string
	Message string
	Volume  int
}

// WorldSoundAt creates a world sound at the specified position.
func (s EnvironmentalSound) WorldSoundAt(position world.Position) WorldSound {
	return WorldSound{
		Source:   WorldSoundEnvironment,
		Message:  s.Message,
		Position: position,
		Volume:   s.Volume,
	}
}

// EnvironmentalSounds contains the available environmental sound definitions.
var EnvironmentalSounds = []EnvironmentalSound{
	{
		ID:      "water_dripping",
		Message: "You hear water dripping somewhere in the darkness.",
		Volume:  5,
	},
	{
		ID:      "shifting_stones",
		Message: "Loose stones shift and tumble somewhere nearby.",
		Volume:  4,
	},
	{
		ID:      "distant_rumble",
		Message: "A low rumble rolls through the cavern around you.",
		Volume:  8,
	},
	{
		ID:      "stone_scraping",
		Message: "Stone scrapes against stone somewhere beyond your view.",
		Volume:  6,
	},
	{
		ID:      "cavern_groan",
		Message: "A deep, hollow groan echoes through the cavern.",
		Volume:  7,
	},
}

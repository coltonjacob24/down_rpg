package game

import (
	"math/rand"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

type Coin struct {
	Position world.Position
}

type Chest struct {
	Position world.Position
}

// SpawnCoinsAndChests places loot in valid rooms without overlapping
// NPCs, enemies, or other loot.
func SpawnCoinsAndChests(
	floor *world.Floor,
	npcs []NPC,
	enemies []Enemy,
) ([]Coin, []Chest) {
	if floor == nil || len(floor.Rooms) == 0 {
		return nil, nil
	}

	// Use a separate deterministic random sequence for loot.
	rng := rand.New(rand.NewSource(floor.Seed + 1))

	occupied := make(map[world.Position]bool)

	for _, npc := range npcs {
		occupied[npc.Position] = true
	}

	for _, enemy := range enemies {
		occupied[enemy.Position] = true
	}

	// Gather valid positions from rooms outside the entrance and exit.
	var candidates []world.Position

	for _, room := range floor.Rooms {
		if room.Contains(floor.Entrance) ||
			room.Contains(floor.Exit) {
			continue
		}

		for y := room.Y; y < room.Y+room.Height; y++ {
			for x := room.X; x < room.X+room.Width; x++ {
				position := world.Position{X: x, Y: y}

				if validSpawnPosition(floor, position, occupied) {
					candidates = append(candidates, position)
				}
			}
		}
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	// Shuffle candidates so loot placement is deterministic but varied.
	rng.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	coinCount := rng.Intn(4) + 2 // 2–5 coins
	chestCount := rng.Intn(3)    // 0–2 chests

	coins := make([]Coin, 0, coinCount)
	chests := make([]Chest, 0, chestCount)

	// Place coins first.
	for i := 0; i < coinCount && i < len(candidates); i++ {
		coins = append(coins, Coin{
			Position: candidates[i],
		})
	}

	// Place chests in the remaining positions.
	for i := 0; i < chestCount && coinCount+i < len(candidates); i++ {
		chests = append(chests, Chest{
			Position: candidates[coinCount+i],
		})
	}

	return coins, chests
}

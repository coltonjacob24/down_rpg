package ui

import (
	"fmt"
	"time"

	"github.com/coltonjacob24/down_rpg/internal/game"
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func (m *Model) startNewGame() {
	config := world.DefaultGeneratorConfig()

	generator, err := world.NewGenerator(config)
	if err != nil {
		m.messages = append(m.messages,
			fmt.Sprintf("Unable to generate the starting floor: %v", err),
		)
		return
	}

	floor, err := generator.Generate(time.Now().UnixNano())
	if err != nil {
		m.messages = append(m.messages,
			fmt.Sprintf("Floor generation failed: %v", err),
		)
		return
	}

	player, err := game.NewPlayer(floor)
	if err != nil {
		m.messages = append(m.messages,
			fmt.Sprintf("Player initialization failed: %v", err),
		)
		return
	}

	m.floor = floor
	m.player = player
	m.player.Icon = m.selectedCharacterIcon
	m.entities = game.NewFloorEntities()
	m.entities.NPCs = game.SpawnNPCs(floor)
	m.entities.Enemies = game.SpawnEnemies(floor, m.entities.NPCs)
	m.entities.Coins, m.entities.Chests = game.SpawnCoinsAndChests(
		floor,
		m.entities.NPCs,
		m.entities.Enemies,
	)
	m.floorNumber = 1
	m.elapsedMinutes = 0
	m.visible = nil
	m.explored = nil
	m.movementMode = false

	m.messages = []string{
		"You wake in darkness.",
		"",
		"Your head aches. Your memory is fragmented.",
		"Somewhere nearby, you hear the faint sound of falling water.",
	}

	m.updateVisibility()
	m.refreshOutput()

	m.screen = Playing

	// Start continuous cave ambience for the new game.
	if m.audioManager != nil {
		m.audioManager.PlayAmbient("ambient_music_ominous")
	}
}

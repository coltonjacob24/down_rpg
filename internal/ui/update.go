package ui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/coltonjacob24/down_rpg/internal/game"
	"github.com/coltonjacob24/down_rpg/internal/game/world"
	"github.com/coltonjacob24/down_rpg/internal/screen"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resize()

	case tea.KeyPressMsg:
		key := strings.ToLower(msg.String())

		if key == "ctrl+c" {
			return m, tea.Quit
		}

		// Main menu input.
		if m.screen == MainMenu {
			optionCount := len(mainMenuOptions)

			if optionCount == 0 {
				return m, nil
			}

			switch key {
			case "up", "w":
				m.menuSelection = (m.menuSelection - 1 + optionCount) % optionCount

			case "down", "s":
				m.menuSelection = (m.menuSelection + 1) % optionCount

			case "enter":
				switch mainMenuOptions[m.menuSelection] {
				case "New Game":
					m.startNewGame()

				case "Character":
					m.screen = CharacterSelect

				case "Quit":
					return m, tea.Quit
				}
			}

			return m, nil
		}

		// Custom character input.
		if m.screen == CustomCharacter {
			switch key {
			case "esc":
				m.customCharacterInput.Blur()
				m.customCharacterError = ""
				m.screen = CharacterSelect
				return m, nil

			case "enter":
				value := m.customCharacterInput.Value()

				if len(value) != 1 || value[0] < 33 || value[0] > 126 {
					m.customCharacterError = "Enter one printable ASCII character."
					return m, nil
				}

				m.selectedCharacterIcon = value
				m.customCharacterInput.Blur()
				m.customCharacterError = ""
				m.screen = MainMenu
				return m, nil
			}

			var cmd tea.Cmd
			m.customCharacterInput, cmd = m.customCharacterInput.Update(msg)

			return m, cmd
		}

		// Character selection input.
		if m.screen == CharacterSelect {
			optionCount := len(screen.CharacterOptions)

			if optionCount == 0 {
				return m, nil
			}

			switch key {
			case "up", "w":
				m.characterSelection = (m.characterSelection - 1 + optionCount) % optionCount

			case "down", "s":
				m.characterSelection = (m.characterSelection + 1) % optionCount

			case "enter":
				if m.characterSelection == optionCount-1 {
					m.customCharacterInput.Reset()
					m.customCharacterInput.Focus()
					m.screen = CustomCharacter
					return m, textinput.Blink
				}

				m.selectedCharacterIcon = screen.CharacterOptions[m.characterSelection].Icon
				m.screen = MainMenu

			case "esc":
				m.screen = MainMenu
			}

			return m, nil
		}

		switch key {
		case "tab":
			if m.movementMode {
				m.movementMode = false
				m.input.Placeholder = "Enter a command... (Tab for movement)"
				return m, m.input.Focus()
			}

			m.movementMode = true
			m.input.Blur()
			m.input.Placeholder = "Movement mode - WASD / arrows"
			return m, nil
		}

		if m.movementMode {
			m.handleMovement(key)
			return m, nil
		}

		switch key {
		case "enter":
			command := strings.TrimSpace(m.input.Value())

			if command != "" {
				m.executeCommand(command)
				m.input.Reset()
				m.refreshOutput()
			}

			return m, nil

		case "pgup", "pgdown":
			var cmd tea.Cmd
			m.output, cmd = m.output.Update(msg)
			return m, cmd
		}
	}

	if m.movementMode {
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)

	return m, cmd
}

func (m *Model) handleMovement(key string) {
	if m.player == nil || m.floor == nil {
		return
	}

	var direction game.Direction

	switch key {
	case "w", "up":
		direction = game.North
	case "s", "down":
		direction = game.South
	case "a", "left":
		direction = game.West
	case "d", "right":
		direction = game.East
	default:
		return
	}

	moved := m.player.Move(m.floor, direction)
	if moved {
		m.advanceTime(1)

		if m.player.AtExit(m.floor) {
			m.transitionFloor()
		} else {
			m.updateVisibility()
		}
	}
}

func (m *Model) resize() {
	if m.width <= 0 || m.height <= 0 {
		return
	}

	m.topHeight = m.height * 2 / 3
	m.bottomHeight = m.height - m.topHeight

	m.mapWidth = m.width * 3 / 5
	m.statsWidth = m.width - m.mapWidth

	m.inventoryHeight = m.topHeight / 3

	m.inputWidth = m.width / 2
	m.outputWidth = m.width - m.inputWidth

	m.input.SetWidth(max(1, m.inputWidth-6))

	m.output.SetWidth(max(1, m.outputWidth-4))
	m.output.SetHeight(max(1, m.bottomHeight-4))

	m.ready = true
}

func (m *Model) executeCommand(command string) {
	m.messages = append(m.messages, "> "+command)

	parts := strings.Fields(command)

	// Developer commands for testing player attributes.
	if len(parts) > 0 {
		switch strings.ToLower(parts[0]) {
		case "damage", "heal", "thirst", "hunger":
			if len(parts) != 2 {
				m.messages = append(
					m.messages,
					"Usage: "+strings.ToLower(parts[0])+" <amount>",
				)
				return
			}

			amount, err := strconv.Atoi(parts[1])
			if err != nil || amount <= 0 {
				m.messages = append(
					m.messages,
					"Please enter a positive whole number.",
				)
				return
			}

			if m.player == nil {
				m.messages = append(m.messages, "Player unavailable.")
				return
			}

			stats := &m.player.Stats

			switch strings.ToLower(parts[0]) {
			case "damage":
				stats.Health = max(0, stats.Health-amount)
				m.messages = append(
					m.messages,
					fmt.Sprintf("You took %d damage. Health: %d/%d",
						amount, stats.Health, stats.MaxHealth),
				)

			case "heal":
				stats.Health = min(stats.MaxHealth, stats.Health+amount)
				m.messages = append(
					m.messages,
					fmt.Sprintf("You restored %d health. Health: %d/%d",
						amount, stats.Health, stats.MaxHealth),
				)

			case "thirst":
				stats.Thirst = max(0, stats.Thirst-amount)
				m.messages = append(
					m.messages,
					fmt.Sprintf("Thirst decreased. Thirst: %d%%", stats.Thirst),
				)

			case "hunger":
				stats.Hunger = max(0, stats.Hunger-amount)
				m.messages = append(
					m.messages,
					fmt.Sprintf("Hunger decreased. Hunger: %d%%", stats.Hunger),
				)
			}

			return
		}
	}

	// Inspect an item without consuming or modifying it.
	if len(parts) > 0 && strings.EqualFold(parts[0], "inspect") {
		if len(parts) < 2 {
			m.messages = append(m.messages, "Usage: inspect <item>")
			return
		}

		itemName := strings.Join(parts[1:], " ")
		m.inspectItem(itemName)
		return
	}

	// Use a consumable inventory item.
	if len(parts) > 0 && strings.EqualFold(parts[0], "use") {
		if len(parts) < 2 {
			m.messages = append(m.messages, "Usage: use <item>")
			return
		}

		itemName := strings.Join(parts[1:], " ")
		m.useItem(itemName)
		return
	}

	switch strings.ToLower(command) {
	case "help":
		m.messages = append(m.messages,
			"Available commands:",
			"  help           - Show available commands",
			"  look           - Examine your surroundings",
			"  inspect <item> - Examine an inventory item",
			"  status         - Display character information",
			"  clear          - Clear the output window",
			"  use <item>     - Use an inventory item",
			"",
			"Movement:",
			"  Tab    - Switch to movement mode",
			"  WASD   - Move in four directions",
			"  Arrows - Move in four directions",
			"",
			"Developer testing commands:",
			"  damage 10 - Reduce health by 10",
			"  heal 10   - Restore health by 10",
			"  thirst 10 - Reduce thirst by 10",
			"  hunger 10 - Reduce hunger by 10",
		)

	case "look":
		if m.player != nil {
			// Looking around advances in-game time by 2 minutes
			m.advanceTime(2)

			m.messages = append(m.messages,
				fmt.Sprintf(
					"You are at position (%d, %d).",
					m.player.Position.X,
					m.player.Position.Y,
				),
			)
		}

	case "status":
		m.messages = append(m.messages,
			"Character: Adventurer",
			fmt.Sprintf("Floor: %d", m.floorNumber),
			"HP: 100/100",
		)

	case "clear":
		m.messages = nil

	default:
		m.messages = append(m.messages,
			fmt.Sprintf("Unknown command: %s", command),
			"Type 'help' for a list of commands.",
		)
	}
}

func (m *Model) inspectItem(itemName string) {
	if m.player == nil {
		m.messages = append(m.messages, "Player unavailable.")
		return
	}

	itemName = strings.TrimSpace(itemName)

	for itemID, definition := range game.ItemCatalog {
		if !strings.EqualFold(itemID, itemName) &&
			!strings.EqualFold(definition.Name, itemName) {
			continue
		}

		if m.player.Inventory.Count(itemID) == 0 {
			m.messages = append(m.messages,
				fmt.Sprintf("You don't have a %s.", definition.Name),
			)
			return
		}

		m.advanceTime(2)

		m.messages = append(m.messages,
			"",
			definition.Name,
			definition.Description,
			"",
		)
		return
	}

	m.messages = append(m.messages,
		fmt.Sprintf("You don't recognize '%s'.", itemName),
	)
}

func (m *Model) useItem(itemName string) {
	if m.player == nil {
		m.messages = append(m.messages, "Player unavailable.")
		return
	}

	itemName = strings.TrimSpace(itemName)
	itemID := ""

	// Accept either the item's ID or its display name.
	for id, definition := range game.ItemCatalog {
		if strings.EqualFold(id, itemName) ||
			strings.EqualFold(definition.Name, itemName) {
			itemID = id
			break
		}
	}

	if itemID == "" {
		m.messages = append(m.messages,
			fmt.Sprintf("You don't recognize '%s'.", itemName),
		)
		return
	}

	restored, err := m.player.UseItem(itemID)

	if err != nil {
		switch {
		case errors.Is(err, game.ErrItemNotOwned):
			m.messages = append(m.messages,
				fmt.Sprintf("You don't have a %s.", game.ItemCatalog[itemID].Name),
			)

		case errors.Is(err, game.ErrItemCannotBeUsed):
			m.messages = append(m.messages,
				"You can't use that item right now.",
			)

		case errors.Is(err, game.ErrNoBenefit):
			m.messages = append(m.messages,
				"You don't need to use that item right now.",
			)

		case errors.Is(err, game.ErrFlashlightBatteryDepleted):
			m.messages = append(m.messages,
				"The flashlight won't turn on. Its battery is completely drained.",
			)

		default:
			m.messages = append(m.messages,
				fmt.Sprintf("Something went wrong: %v", err),
			)
		}
		return
	}

	if itemID != "flashlight" {
		m.advanceTime(1)
	}

	// Describe the result of using the item.
	switch itemID {
	case "water_bottle":
		m.messages = append(m.messages,
			fmt.Sprintf(
				"You take a few careful drinks. Your thirst eases. (+%d thirst)",
				restored,
			),
		)

	case "snack_bar":
		m.messages = append(m.messages,
			fmt.Sprintf(
				"You eat the snack bar. The hunger begins to fade. (+%d hunger)",
				restored,
			),
		)

	case "first_aid_kit":
		m.messages = append(m.messages,
			fmt.Sprintf(
				"You tend to your injuries. You feel a little better. (+%d health)",
				restored,
			),
		)

	case "flashlight":
		m.updateVisibility()
		if m.player.FlashlightOn {
			m.messages = append(m.messages,
				"You switch on your flashlight. A narrow beam cuts through the darkness.",
			)
		} else {
			m.messages = append(m.messages,
				"You switch off your flashlight. The darkness closes in around you.",
			)
		}
	}
}

func (m *Model) emitWorldSound(sound game.WorldSound) bool {
	if m.floor == nil || m.player == nil {
		return false
	}

	audible, ok := game.AudibleWorldSound(
		sound,
		m.floor,
		m.player.Position,
	)

	if !ok {
		return false
	}

	m.messages = append(m.messages, audible.Message)
	return true
}

func (m *Model) randomEnvironmentalSoundPosition(volume int) (world.Position, bool) {
	if m.floor == nil || m.player == nil ||
		m.environmentalRNG == nil || volume <= 0 {
		return world.Position{}, false
	}

	positions := make([]world.Position, 0)

	for y := 0; y < m.floor.Height; y++ {
		for x := 0; x < m.floor.Width; x++ {
			position := world.Position{X: x, Y: y}

			if position == m.player.Position {
				continue
			}

			sound := game.WorldSound{
				Source:   game.WorldSoundEnvironment,
				Position: position,
				Volume:   volume,
			}

			if sound.CanHear(m.floor, m.player.Position) {
				positions = append(positions, position)
			}
		}
	}

	if len(positions) == 0 {
		return world.Position{}, false
	}

	index := m.environmentalRNG.Intn(len(positions))
	return positions[index], true
}

func (m *Model) refreshOutput() {
	m.output.SetContent(strings.Join(m.messages, "\n"))
	m.output.GotoBottom()
}

func (m *Model) transitionFloor() {
	config := world.DefaultGeneratorConfig()

	generator, err := world.NewGenerator(config)
	if err != nil {
		m.messages = append(m.messages,
			fmt.Sprintf("Unable to generate the next floor: %v", err),
		)
		m.refreshOutput()
		return
	}

	// Generate a completely new procedural floor.
	nextFloor, err := generator.Generate(time.Now().UnixNano())
	if err != nil {
		m.messages = append(m.messages,
			fmt.Sprintf("Floor generation failed: %v", err),
		)
		m.refreshOutput()
		return
	}

	// Create a new player at the entrance.
	nextPlayer, err := game.NewPlayer(nextFloor)
	if err != nil {
		m.messages = append(m.messages,
			fmt.Sprintf("Player initialization failed: %v", err),
		)
		m.refreshOutput()
		return
	}

	// Carry the player's stats and survival progress into the new floor.
	nextPlayer.Stats = m.player.Stats
	nextPlayer.Icon = m.player.Icon
	nextPlayer.Inventory = m.player.Inventory
	nextPlayer.MovesSinceThirstLoss = m.player.MovesSinceThirstLoss
	nextPlayer.MovesSinceHungerLoss = m.player.MovesSinceHungerLoss
	nextPlayer.FlashlightOn = m.player.FlashlightOn
	nextPlayer.FlashlightBattery = m.player.FlashlightBattery
	nextPlayer.FlashlightDrainProgress = m.player.FlashlightDrainProgress
	nextPlayer.SanityDrainProgress = m.player.SanityDrainProgress

	m.floor = nextFloor
	m.player = nextPlayer
	m.entities = game.NewFloorEntities()
	m.entities.NPCs = game.SpawnNPCs(nextFloor)
	m.entities.Enemies = game.SpawnEnemies(nextFloor, m.entities.NPCs)
	m.entities.Coins, m.entities.Chests = game.SpawnCoinsAndChests(
		nextFloor,
		m.entities.NPCs,
		m.entities.Enemies,
	)
	m.floorNumber++
	m.visible = nil
	m.explored = nil
	m.updateVisibility()

	// Keep the narrative deliberately ambiguous.
	m.messages = append(m.messages,
		"",
		"You pass through the opening.",
		"The passage twists and narrows behind you.",
		"",
		"When you emerge, the air feels different.",
		"You cannot tell whether you've moved closer to the surface.",
		"",
		fmt.Sprintf("Floor %d", m.floorNumber),
	)

	m.refreshOutput()
}

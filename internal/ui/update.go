package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/coltonjacob24/down_rpg/internal/game"
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resize()

	case tea.KeyPressMsg:
		key := strings.ToLower(msg.String())

		switch key {
		case "ctrl+c":
			return m, tea.Quit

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

	if moved && m.player.AtExit(m.floor) {
		m.transitionFloor()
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

	m.inputWidth = m.width / 2
	m.outputWidth = m.width - m.inputWidth

	m.input.SetWidth(max(1, m.inputWidth-6))

	m.output.SetWidth(max(1, m.outputWidth-4))
	m.output.SetHeight(max(1, m.bottomHeight-4))

	m.ready = true
}

func (m *Model) executeCommand(command string) {
	m.messages = append(m.messages, "> "+command)

	// Developer commands for testing player attributes.
	parts := strings.Fields(command)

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

	switch strings.ToLower(command) {

	case "help":
		m.messages = append(m.messages,
			"Available commands:",
			"  help   - Show available commands",
			"  look   - Examine your surroundings",
			"  status - Display character information",
			"  clear  - Clear the output window",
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
	nextPlayer.MovesSinceThirstLoss = m.player.MovesSinceThirstLoss
	nextPlayer.MovesSinceHungerLoss = m.player.MovesSinceHungerLoss

	m.floor = nextFloor
	m.player = nextPlayer
	m.floorNumber++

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

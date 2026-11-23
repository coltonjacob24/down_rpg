package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/coltonjacob24/down_rpg/internal/game"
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
		m.messages = append(
			m.messages,
			"You have reached the exit!",
			"A passage leads deeper into the underground.",
		)
		m.refreshOutput()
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
			"Level: 1",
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

package ui

import (
	"fmt"

	"github.com/coltonjacob24/down_rpg/internal/screen"
	"github.com/coltonjacob24/down_rpg/internal/ui/panels"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	if !m.ready {
		return tea.NewView("Initializing RPG...")
	}

	if m.screen == MainMenu {
		view := tea.NewView(
			screen.RenderMainMenu(
				m.width,
				m.height,
				mainMenuOptions,
				m.menuSelection,
			),
		)
		view.AltScreen = true
		return view
	}

	if m.screen == CharacterSelect {
		view := tea.NewView(
			screen.RenderCharacterSelect(
				m.width,
				m.height,
				m.characterSelection,
			),
		)
		view.AltScreen = true
		return view
	}

	if m.screen == CustomCharacter {
		content := "CUSTOM CHARACTER\n\nEnter one printable ASCII character:\n\n" +
			m.customCharacterInput.View() +
			"\n\nPress Enter to confirm • Esc to cancel"

		if m.customCharacterError != "" {
			content += "\n\n" + warningStyle.Render(m.customCharacterError)
		}

		view := tea.NewView(
			lipgloss.Place(
				m.width,
				m.height,
				lipgloss.Center,
				lipgloss.Center,
				content,
			),
		)
		view.AltScreen = true
		return view
	}

	if m.width < minWidth || m.height < minHeight {
		return tea.NewView(
			warningStyle.Render(
				fmt.Sprintf(
					"Terminal too small. Minimum size: %dx%d",
					minWidth,
					minHeight,
				),
			),
		)
	}

	// Calculate the right-column panel heights.
	statsHeight := m.topHeight - m.inventoryHeight

	// Render individual panels.
	mapPanel := renderPanel(
		"MAP",
		panels.RenderMap(
			m.floor,
			m.player,
			m.entities,
			m.visible,
			m.explored,
			m.mapWidth-4,
			m.topHeight-4,
		),
		m.mapWidth,
		m.topHeight,
	)

	statsPanel := renderPanel(
		"CHARACTER STATS",
		panels.RenderStats(m.player, m.floorNumber),
		m.statsWidth,
		statsHeight,
	)

	inventoryPanel := renderPanel(
		"INVENTORY",
		panels.RenderInventory(m.player),
		m.statsWidth,
		m.inventoryHeight,
	)

	inputPanel := renderPanel(
		"USER INPUT / COMMANDS",
		panels.RenderInput(m.input),
		m.inputWidth,
		m.bottomHeight,
	)

	outputPanel := renderPanel(
		"OUTPUT",
		panels.RenderOutput(m.output),
		m.outputWidth,
		m.bottomHeight,
	)

	// Compose the right column.
	rightColumn := lipgloss.JoinVertical(
		lipgloss.Left,
		statsPanel,
		inventoryPanel,
	)

	// Compose the top row.
	topRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		mapPanel,
		rightColumn,
	)

	// Compose the bottom row.
	bottomRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		inputPanel,
		outputPanel,
	)

	screen := lipgloss.JoinVertical(
		lipgloss.Left,
		topRow,
		bottomRow,
	)

	view := tea.NewView(screen)
	view.AltScreen = true

	return view
}

func renderPanel(
	title string,
	content string,
	width int,
	height int,
) string {
	contentWidth := max(1, width-4)
	contentHeight := max(1, height-2)

	header := titleStyle.
		Width(contentWidth).
		Render(title)

	body := lipgloss.NewStyle().
		Width(contentWidth).
		Render(content)

	panelContent := header + "\n" + body

	return panelStyle.
		Width(contentWidth).
		Height(contentHeight).
		Render(panelContent)
}

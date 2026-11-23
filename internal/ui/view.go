package ui

import (
	"fmt"

	"github.com/coltonjacob24/down_rpg/internal/ui/panels"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	if !m.ready {
		return tea.NewView("Initializing RPG...")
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

	// Calculate panel dimensions.
	//topHeight := m.height * 2 / 3
	//bottomHeight := m.height - topHeight

	//topLeftWidth := m.width * 3 / 5
	//topRightWidth := m.width - topLeftWidth

	//bottomLeftWidth := m.width / 2
	//bottomRightWidth := m.width - bottomLeftWidth

	// Render individual panels.
	mapPanel := renderPanel(
		"MAP",
		panels.RenderMap(
			m.floor,
			m.player,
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
		m.topHeight,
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

	// Compose the top row.
	topRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		mapPanel,
		statsPanel,
	)

	// Compose the bottom row.
	bottomRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		inputPanel,
		outputPanel,
	)

	// Compose the complete interface.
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

package ui

import (
	"charm.land/lipgloss/v2"
)

var (
	// Panel border
	panelBoarder = lipgloss.RoundedBorder()

	// General styling
	panelStyle = lipgloss.NewStyle().Border(panelBoarder).BorderForeground(lipgloss.Color("#565656")).Padding(0, 1)

	// Titles for panel
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5C07B")).Align(lipgloss.Center)

	// General text
	textStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#98C379"))

	// Error or warning
	warningStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E06C75"))
)

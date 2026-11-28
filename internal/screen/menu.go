package screen

import (
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	menuTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF4FA3"))

	menuOptionStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#B6A58A"))

	menuSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FF4FA3"))

	menuSubtitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#858B96"))
)

// RenderMainMenu renders the main menu centered in the terminal.
func RenderMainMenu(
	width int,
	height int,
	options []string,
	selected int,
) string {
	var b strings.Builder

	title := menuTitleStyle.Render("DOWN")
	subtitle := menuSubtitleStyle.Render("A descent into the unknown")

	b.WriteString(title)
	b.WriteString("\n")
	b.WriteString(subtitle)
	b.WriteString("\n\n")

	for i, option := range options {
		if i == selected {
			b.WriteString(menuSelectedStyle.Render("> " + option))
		} else {
			b.WriteString(menuOptionStyle.Render("  " + option))
		}

		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(
		menuSubtitleStyle.Render(
			"Use ↑ / ↓ to navigate • Enter to select",
		),
	)

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		b.String(),
	)
}

package screen

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type CharacterOption struct {
	Name string
	Icon string
}

var CharacterOptions = []CharacterOption{
	{Name: "Default", Icon: "@"},
	{Name: "Ampersand", Icon: "&"},
	{Name: "Dollar", Icon: "$"},
	{Name: "Custom Character", Icon: "+"},
}

var (
	characterTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FF4FA3"))

	characterOptionStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#B6A58A"))

	characterSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FF4FA3"))

	characterSubtitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#858B96"))
)

// RenderCharacterSelect displays the available character choices.
func RenderCharacterSelect(
	width int,
	height int,
	selected int,
) string {
	var b strings.Builder

	b.WriteString(characterTitleStyle.Render("CHOOSE YOUR CHARACTER"))
	b.WriteString("\n\n")

	for i, option := range CharacterOptions {
		line := option.Icon + "  " + option.Name

		if i == selected {
			b.WriteString(characterSelectedStyle.Render("> " + line))
		} else {
			b.WriteString(characterOptionStyle.Render("  " + line))
		}

		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(characterSubtitleStyle.Render(
		"Use ↑ / ↓ to navigate • Enter to select • Esc to return",
	))

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		b.String(),
	)
}

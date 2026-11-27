package panels

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/coltonjacob24/down_rpg/internal/game"
)

var (
	healthStyle = lipgloss.NewStyle().Bold(true)
	thirstStyle = lipgloss.NewStyle().Bold(true)
	hungerStyle = lipgloss.NewStyle().Bold(true)

	attributeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D4D4D4"))

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#858B96"))
)

func RenderStats(player *game.Player, floorNumber int) string {
	if player == nil {
		return mutedStyle.Render("Player unavailable")
	}

	stats := player.Stats

	var result strings.Builder

	result.WriteString(renderStatBar(
		"HEALTH",
		stats.Health,
		stats.MaxHealth,
		healthColor(stats.Health, stats.MaxHealth),
	))
	result.WriteString("\n")

	result.WriteString(renderStatBar(
		"THIRST",
		stats.Thirst,
		100,
		thirstColor(stats.Thirst),
	))
	result.WriteString("\n")

	result.WriteString(renderStatBar(
		"HUNGER",
		stats.Hunger,
		100,
		hungerColor(stats.Hunger),
	))
	result.WriteString("\n")

	result.WriteString(renderStatBar(
		"SANITY",
		stats.Sanity,
		stats.MaxSanity,
		sanityColor(),
	))
	result.WriteString("\n\n")

	result.WriteString(attributeStyle.Render("ATTRIBUTES"))
	result.WriteString("\n")

	result.WriteString(fmt.Sprintf("Floor:       %d\n", floorNumber))
	result.WriteString(fmt.Sprintf("Power Level: %d\n", stats.PowerLevel))
	result.WriteString(fmt.Sprintf("Toughness:   %d\n", stats.Toughness))
	result.WriteString(fmt.Sprintf("Speed:       %.1fx\n", stats.Speed))
	result.WriteString(fmt.Sprintf("Agility:     %.1fx", stats.Agility))

	return result.String()
}

func renderStatBar(label string, value, maximum int, color string) string {
	if maximum <= 0 {
		maximum = 1
	}

	value = max(0, min(value, maximum))
	percentage := value * 100 / maximum

	const barWidth = 10

	filled := percentage * barWidth / 100
	empty := barWidth - filled

	bar := strings.Repeat("█", filled) +
		strings.Repeat("░", empty)

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(color)).
		Bold(true)

	return fmt.Sprintf(
		"%s %s %3d%%",
		label,
		style.Render(bar),
		percentage,
	)
}

func healthColor(value, maximum int) string {
	if maximum <= 0 {
		return "#FF5555"
	}

	percentage := value * 100 / maximum

	switch {
	case percentage <= 50:
		return "#FF5555"
	case percentage <= 80:
		return "#FFD166"
	default:
		return "#50D890"
	}
}

func thirstColor(value int) string {
	switch {
	case value <= 50:
		return "#FF69B4"
	case value <= 80:
		return "#FF9F43"
	default:
		return "#61A9E8"
	}
}

func hungerColor(value int) string {
	switch {
	case value <= 50:
		return "#858B96"
	case value <= 80:
		return "#B084CC"
	default:
		return "#FF8585"
	}
}

func sanityColor() string {
	return "#FF4FA3"
}

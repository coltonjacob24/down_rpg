package panels

import (
	"fmt"

	"charm.land/lipgloss/v2"
)

func RenderStats() string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#D4D4D4")).
		Render(fmt.Sprintf(
			`Name:  Adventurer
Level: 1
Class: Warrior

HEALTH
HP: 100 / 100

MANA
MP:  50 / 50

ATTRIBUTES
STR: 10
DEX: 10
INT: 10
VIT: 10

EXPERIENCE
EXP: 0 / 100

GOLD: 25`,
		))
}

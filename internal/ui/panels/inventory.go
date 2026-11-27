package panels

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/coltonjacob24/down_rpg/internal/game"
)

var (
	inventoryItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#D4D4D4"))

	inventoryQuantityStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#E5C07B"))

	inventoryMutedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#858B96"))
)

func RenderInventory(player *game.Player) string {
	if player == nil {
		return inventoryMutedStyle.Render("Inventory unavailable")
	}

	if len(player.Inventory.Items) == 0 {
		return inventoryMutedStyle.Render("No items")
	}

	var result strings.Builder

	for _, stack := range player.Inventory.Items {
		definition, exists := game.ItemCatalog[stack.ItemID]
		if !exists {
			continue
		}

		result.WriteString(inventoryItemStyle.Render(definition.Name))

		if stack.Quantity > 1 {
			result.WriteString(" ")
			result.WriteString(
				inventoryQuantityStyle.Render(
					fmt.Sprintf("×%d", stack.Quantity),
				),
			)
		}

		result.WriteString("\n")
	}

	return strings.TrimRight(result.String(), "\n")
}

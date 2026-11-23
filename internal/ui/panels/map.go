package panels

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/coltonjacob24/down_rpg/internal/game"
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func RenderMap(
	floor *world.Floor,
	player *game.Player,
	width, height int,
) string {
	if floor == nil || width <= 0 || height <= 0 {
		return ""
	}

	var result strings.Builder

	startX := 0
	startY := 0

	if player != nil {
		startX = player.Position.X - width/2
		startY = player.Position.Y - height/2
	}

	// Keep the camera inside the map boundaries.
	startX = max(0, min(startX, floor.Width-width))
	startY = max(0, min(startY, floor.Height-height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			position := world.Position{
				X: startX + x,
				Y: startY + y,
			}

			// Display the player without modifying the actual floor.
			if player != nil && position == player.Position {
				result.WriteRune('@')
				continue
			}

			if !floor.InBounds(position) {
				result.WriteRune(' ')
				continue
			}

			result.WriteRune(floor.TileAt(position).Rune())
		}

		if y < height-1 {
			result.WriteByte('\n')
		}
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#98C379")).
		Render(result.String())
}

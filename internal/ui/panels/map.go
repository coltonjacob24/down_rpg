package panels

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/coltonjacob24/down_rpg/internal/game"
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

var (
	playerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF4FA3")).
			Bold(true)

	entranceStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF9F43")).
			Bold(true)

	exitStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#50D890")).
			Bold(true)

	doorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#61A9E8")).
			Bold(true)

	wallStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#858B96"))

	floorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#B6A58A"))

	corridorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9B927F"))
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
				result.WriteString(playerStyle.Render("@"))
				continue
			}

			if !floor.InBounds(position) {
				result.WriteByte(' ')
				continue
			}

			tile := floor.TileAt(position)
			result.WriteString(renderTile(tile))
		}

		if y < height-1 {
			result.WriteByte('\n')
		}
	}

	return result.String()
}

// renderTile applies the appropriate color to each map tile.
func renderTile(tile world.Tile) string {
	switch tile {
	case world.TileWall:
		return wallStyle.Render("#")
	case world.TileFloor:
		return floorStyle.Render(".")
	case world.TileCorridor:
		return corridorStyle.Render(".")
	case world.TileDoor:
		return doorStyle.Render("+")
	case world.TileEntrance:
		return entranceStyle.Render("<")
	case world.TileExit:
		return exitStyle.Render(">")
	default:
		return " "
	}
}

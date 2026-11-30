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

	shroomieStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#90EE90")).
			Bold(true)

	molekinStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C4A484")).
			Bold(true)

	cavecrawlerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#A855F7")).
				Bold(true)

	abyssalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#3498DB")).
			Bold(true)

	brawnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#2455A4")).
			Bold(true)

	stalkerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C8A2C8")).
			Bold(true)

	bossStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF4040")).
			Bold(true)

	coinStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD700")).
			Bold(true)

	chestStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5C4033")).
			Bold(true)
)

func RenderMap(
	floor *world.Floor,
	player *game.Player,
	entities *game.FloorEntities,
	visible [][]bool,
	explored [][]bool,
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

			if !floor.InBounds(position) {
				result.WriteByte(' ')
				continue
			}

			// The player is always visible.
			if player != nil && position == player.Position {
				icon := player.Icon
				if icon == "" {
					icon = "@"
				}

				result.WriteString(playerStyle.Render(icon))
				continue
			}

			mapX := position.X
			mapY := position.Y

			// Never explored: completely hidden.
			if mapY >= len(explored) ||
				mapX >= len(explored[mapY]) ||
				!explored[mapY][mapX] {
				result.WriteByte(' ')
				continue
			}

			tile := floor.TileAt(position)

			// Previously explored, but currently dark.
			if mapY >= len(visible) ||
				mapX >= len(visible[mapY]) ||
				!visible[mapY][mapX] {
				result.WriteString(renderDimTile(tile))
				continue
			}

			// Currently visible: render entities before terrain.
			if icon, found := renderEntity(entities, position); found {
				result.WriteString(icon)
				continue
			}

			// Currently visible.
			result.WriteString(renderTile(tile))
		}

		if y < height-1 {
			result.WriteByte('\n')
		}
	}

	return result.String()
}

// renderEntity displays an NPC or enemy at the given position.
func renderEntity(
	entities *game.FloorEntities,
	position world.Position,
) (string, bool) {
	if entities == nil {
		return "", false
	}

	for _, npc := range entities.NPCs {
		if npc.Position == position {
			switch npc.Type {
			case game.NPCShroomie:
				return shroomieStyle.Render(npc.Icon()), true
			case game.NPCMolekin:
				return molekinStyle.Render(npc.Icon()), true
			}
		}
	}

	for _, enemy := range entities.Enemies {
		if enemy.Position == position {
			switch enemy.Type {
			case game.EnemyCavecrawler:
				return cavecrawlerStyle.Render(enemy.Icon()), true
			case game.EnemyAbyssal:
				return abyssalStyle.Render(enemy.Icon()), true
			case game.EnemyBrawn:
				return brawnStyle.Render(enemy.Icon()), true
			case game.EnemyStalker:
				return stalkerStyle.Render(enemy.Icon()), true
			case game.EnemyBoss:
				return bossStyle.Render(enemy.Icon()), true
			}
		}
	}

	for _, coin := range entities.Coins {
		if coin.Position == position {
			return coinStyle.Render("0"), true
		}
	}

	for _, chest := range entities.Chests {
		if chest.Position == position {
			return chestStyle.Render("="), true
		}
	}

	return "", false
}

// renderDimTile displays previously explored terrain in muted colors.
func renderDimTile(tile world.Tile) string {
	dimStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#454545"))

	switch tile {
	case world.TileWall:
		return dimStyle.Render("#")
	case world.TileFloor, world.TileCorridor:
		return dimStyle.Render(".")
	case world.TileDoor:
		return dimStyle.Render("+")
	case world.TileEntrance:
		return dimStyle.Render("<")
	case world.TileExit:
		return dimStyle.Render(">")
	default:
		return " "
	}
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

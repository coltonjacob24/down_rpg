package ui

import (
	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

// updateVisibility recalculates which tiles the player can currently see
// and remembers every tile that has been explored.
func (m *Model) updateVisibility() {
	if m.floor == nil || m.player == nil {
		return
	}

	width := m.floor.Width
	height := m.floor.Height

	// Initialize or resize visibility maps when necessary.
	if len(m.visible) != height || len(m.explored) != height {
		m.visible = make([][]bool, height)
		m.explored = make([][]bool, height)

		for y := 0; y < height; y++ {
			m.visible[y] = make([]bool, width)
			m.explored[y] = make([]bool, width)
		}
	}

	// Clear current visibility without erasing exploration history.
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			m.visible[y][x] = false
		}
	}

	// Determine the player's visibility radius.
	radius := 2
	if m.player.FlashlightOn {
		radius = 7
	}

	playerPosition := m.player.Position
	radiusSquared := radius * radius

	for y := max(0, playerPosition.Y-radius); y <= min(height-1, playerPosition.Y+radius); y++ {
		for x := max(0, playerPosition.X-radius); x <= min(width-1, playerPosition.X+radius); x++ {
			dx := x - playerPosition.X
			dy := y - playerPosition.Y

			if dx*dx+dy*dy > radiusSquared {
				continue
			}

			position := world.Position{X: x, Y: y}

			if !m.floor.InBounds(position) {
				continue
			}

			// Walls block visibility beyond themselves.
			if !hasLineOfSight(m.floor, playerPosition, position) {
				continue
			}

			m.visible[y][x] = true
			m.explored[y][x] = true
		}
	}
}

// hasLineOfSight checks whether a straight path between two positions
// is obstructed by walls.
func hasLineOfSight(
	floor *world.Floor,
	from, to world.Position,
) bool {
	dx := absInt(to.X - from.X)
	dy := -absInt(to.Y - from.Y)

	sx := -1
	if from.X < to.X {
		sx = 1
	}

	sy := -1
	if from.Y < to.Y {
		sy = 1
	}

	err := dx + dy
	x := from.X
	y := from.Y

	for x != to.X || y != to.Y {
		previousX := x
		previousY := y

		e2 := 2 * err

		if e2 >= dy {
			err += dy
			x += sx
		}

		if e2 <= dx {
			err += dx
			y += sy
		}

		// Prevent visibility from slipping diagonally between
		// two walls that meet at a corner.
		if x != previousX && y != previousY {
			sideA := world.Position{X: x, Y: previousY}
			sideB := world.Position{X: previousX, Y: y}

			if floor.TileAt(sideA) == world.TileWall &&
				floor.TileAt(sideB) == world.TileWall {
				return false
			}
		}

		current := world.Position{X: x, Y: y}

		// The destination itself remains visible, even if it is a wall.
		if current == to {
			return true
		}

		if floor.TileAt(current) == world.TileWall {
			return false
		}
	}

	return true
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

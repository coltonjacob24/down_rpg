package game

import "github.com/coltonjacob24/down_rpg/internal/game/world"

// WorldSoundSource identifies what produced a genuine sound.
type WorldSoundSource int

const (
	WorldSoundUnknown WorldSoundSource = iota
	WorldSoundCreature
	WorldSoundEnvironment
	WorldSoundMechanism
	WorldSoundObject
)

// WorldSound represents a genuine sound produced within the world.
type WorldSound struct {
	Source   WorldSoundSource
	Message  string
	Position world.Position
	Volume   int
}

// CanHear reports whether a listener can hear this sound.
// Sound travels through connected, non-wall tiles.
func (s WorldSound) CanHear(
	floor *world.Floor,
	listener world.Position,
) bool {
	if floor == nil || s.Volume <= 0 {
		return false
	}

	if !floor.InBounds(s.Position) || !floor.InBounds(listener) {
		return false
	}

	// A sound cannot originate inside a wall.
	if floor.TileAt(s.Position) == world.TileWall {
		return false
	}

	type soundNode struct {
		position world.Position
		distance int
	}

	queue := []soundNode{
		{
			position: s.Position,
			distance: 0,
		},
	}

	visited := map[world.Position]bool{
		s.Position: true,
	}

	directions := []world.Position{
		{X: 0, Y: -1},
		{X: 0, Y: 1},
		{X: -1, Y: 0},
		{X: 1, Y: 0},
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.position == listener {
			return true
		}

		if current.distance >= s.Volume {
			continue
		}

		for _, direction := range directions {
			next := world.Position{
				X: current.position.X + direction.X,
				Y: current.position.Y + direction.Y,
			}

			if !floor.InBounds(next) || visited[next] {
				continue
			}

			if floor.TileAt(next) == world.TileWall {
				continue
			}

			visited[next] = true

			queue = append(queue, soundNode{
				position: next,
				distance: current.distance + 1,
			})
		}
	}

	return false
}

package world

import "math/rand"

// connectRooms connects every room using a minimum spanning tree.
//
// Each connection is carved as an L-shaped corridor between room centers.
// This guarantees that all rooms belong to one connected network.
func connectRooms(floor *Floor, rng *rand.Rand) {
	roomCount := len(floor.Rooms)

	if roomCount < 2 {
		return
	}

	connected := make([]bool, roomCount)
	connected[0] = true

	// Prim's algorithm: repeatedly connect the nearest unconnected room
	// to any room already in the connected network.
	for connectedCount := 1; connectedCount < roomCount; connectedCount++ {
		bestDistance := int(^uint(0) >> 1)
		bestFrom := -1
		bestTo := -1

		for from := 0; from < roomCount; from++ {
			if !connected[from] {
				continue
			}

			for to := 0; to < roomCount; to++ {
				if connected[to] {
					continue
				}

				distance := manhattanDistance(
					floor.Rooms[from].Center(),
					floor.Rooms[to].Center(),
				)

				if distance < bestDistance {
					bestDistance = distance
					bestFrom = from
					bestTo = to
				}
			}
		}

		if bestFrom == -1 || bestTo == -1 {
			return
		}

		carveCorridor(
			floor,
			floor.Rooms[bestFrom].Center(),
			floor.Rooms[bestTo].Center(),
			rng,
		)

		connected[bestTo] = true
	}
}

// carveCorridor creates an L-shaped corridor between two positions.
func carveCorridor(floor *Floor, start, end Position, rng *rand.Rand) {
	if rng.Intn(2) == 0 {
		carveHorizontal(floor, start.X, end.X, start.Y)
		carveVertical(floor, start.Y, end.Y, end.X)
	} else {
		carveVertical(floor, start.Y, end.Y, start.X)
		carveHorizontal(floor, start.X, end.X, end.Y)
	}
}

// carveHorizontal carves a horizontal corridor.
func carveHorizontal(floor *Floor, startX, endX, y int) {
	step := 1
	if startX > endX {
		step = -1
	}

	for x := startX; ; x += step {
		carveCorridorTile(floor, Position{X: x, Y: y})

		if x == endX {
			break
		}
	}
}

// carveVertical carves a vertical corridor.
func carveVertical(floor *Floor, startY, endY, x int) {
	step := 1
	if startY > endY {
		step = -1
	}

	for y := startY; ; y += step {
		carveCorridorTile(floor, Position{X: x, Y: y})

		if y == endY {
			break
		}
	}
}

// carveCorridorTile carves a corridor without replacing room floor tiles.
func carveCorridorTile(floor *Floor, position Position) {
	if floor.TileAt(position) == TileWall {
		floor.SetTile(position, TileCorridor)
	}
}

// manhattanDistance returns the distance between two positions
// when movement is limited to horizontal and vertical directions.
func manhattanDistance(a, b Position) int {
	dx := a.X - b.X
	if dx < 0 {
		dx = -dx
	}

	dy := a.Y - b.Y
	if dy < 0 {
		dy = -dy
	}

	return dx + dy
}

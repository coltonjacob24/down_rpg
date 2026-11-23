package world

// placeEntrancesAndExits assigns the entrance and exit positions for a floor.
func placeEntrancesAndExits(floor *Floor) {
	if len(floor.Rooms) == 0 {
		return
	}

	entranceRoom := floor.Rooms[0]
	exitRoom := floor.Rooms[len(floor.Rooms)-1]

	// The player starts in the center of the entrance room.
	floor.Entrance = entranceRoom.Center()
	floor.SetTile(floor.Entrance, TileEntrance)

	// Place the exit where a corridor meets the perimeter
	// of the final room.
	exitPosition, found := findRoomDoorway(floor, exitRoom)

	if !found {
		// Defensive fallback: the room center should only be
		// used if no corridor connection can be found.
		exitPosition = exitRoom.Center()
	}

	floor.Exit = exitPosition
	floor.SetTile(floor.Exit, TileExit)
}

// findRoomDoorway finds a room perimeter tile adjacent to a corridor.
func findRoomDoorway(floor *Floor, room Room) (Position, bool) {
	// Check the top and bottom walls.
	for x := room.X + 1; x < room.X+room.Width-1; x++ {
		top := Position{X: x, Y: room.Y}
		bottom := Position{X: x, Y: room.Y + room.Height - 1}

		if floor.TileAt(Position{X: x, Y: room.Y - 1}) == TileCorridor {
			return top, true
		}

		if floor.TileAt(Position{X: x, Y: room.Y + room.Height}) == TileCorridor {
			return bottom, true
		}
	}

	// Check the left and right walls.
	for y := room.Y + 1; y < room.Y+room.Height-1; y++ {
		left := Position{X: room.X, Y: y}
		right := Position{X: room.X + room.Width - 1, Y: y}

		if floor.TileAt(Position{X: room.X - 1, Y: y}) == TileCorridor {
			return left, true
		}

		if floor.TileAt(Position{X: room.X + room.Width, Y: y}) == TileCorridor {
			return right, true
		}
	}

	return Position{}, false
}

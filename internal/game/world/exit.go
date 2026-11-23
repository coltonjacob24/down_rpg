package world

// placeEntrancesAndExits assigns the entrance and exit positions for a floor.
func placeEntrancesAndExits(floor *Floor) {
	if len(floor.Rooms) == 0 {
		return
	}

	entranceRoom := floor.Rooms[0]
	exitRoom := floor.Rooms[len(floor.Rooms)-1]

	floor.Entrance = entranceRoom.Center()
	floor.Exit = exitRoom.Center()

	floor.SetTile(floor.Entrance, TileEntrance)
	floor.SetTile(floor.Exit, TileExit)
}

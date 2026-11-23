package world

// Floor represents one procedurally generated level.
type Floor struct {
	Width    int
	Height   int
	Seed     int64
	Tiles    [][]Tile
	Rooms    []Room
	Entrance Position
	Exit     Position
}

// NewFloor creates a floor filled entirely with wall tiles.
func NewFloor(width, height int, seed int64) *Floor {
	floor := &Floor{
		Width:  width,
		Height: height,
		Seed:   seed,
		Tiles:  make([][]Tile, height),
		Rooms:  make([]Room, 0),
	}

	for y := 0; y < height; y++ {
		floor.Tiles[y] = make([]Tile, width)

		for x := 0; x < width; x++ {
			floor.Tiles[y][x] = TileWall
		}
	}

	return floor
}

// InBounds reports whether a coordinate is inside the floor.
func (f *Floor) InBounds(p Position) bool {
	return p.X >= 0 &&
		p.X < f.Width &&
		p.Y >= 0 &&
		p.Y < f.Height
}

// TileAt returns the tile at a position.
// It returns TileWall for coordinates outside the floor.
func (f *Floor) TileAt(p Position) Tile {
	if !f.InBounds(p) {
		return TileWall
	}

	return f.Tiles[p.Y][p.X]
}

// SetTile changes the tile at a position.
// It does nothing if the position is outside the floor.
func (f *Floor) SetTile(p Position, tile Tile) {
	if !f.InBounds(p) {
		return
	}

	f.Tiles[p.Y][p.X] = tile
}

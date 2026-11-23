package world

// Tile represents one cell in a generated floor.
type Tile int

const (
	TileWall Tile = iota
	TileFloor
	TileCorridor
	TileDoor
	TileEntrance
	TileExit
)

// Rune returns the character used to display a tile on the map.
func (t Tile) Rune() rune {
	switch t {
	case TileWall:
		return '#'
	case TileFloor:
		return '.'
	case TileCorridor:
		return '.'
	case TileDoor:
		return '+'
	case TileEntrance:
		return '<'
	case TileExit:
		return '>'
	default:
		return ' '
	}
}

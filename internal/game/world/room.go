package world

// Position represents a coordinate on the floor map.
type Position struct {
	X int
	Y int
}

// Room represents a rectangular room on a floor.
type Room struct {
	ID     int
	X      int
	Y      int
	Width  int
	Height int
}

// Center returns the center coordinate of the room.
func (r Room) Center() Position {
	return Position{
		X: r.X + r.Width/2,
		Y: r.Y + r.Height/2,
	}
}

// Contains reports whether a coordinate is inside the room.
func (r Room) Contains(p Position) bool {
	return p.X >= r.X &&
		p.X < r.X+r.Width &&
		p.Y >= r.Y &&
		p.Y < r.Y+r.Height
}

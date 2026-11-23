package world

import "strings"

// Render converts the floor's tile grid into a printable ASCII map.
func (f *Floor) Render() string {
	var builder strings.Builder

	for y := 0; y < f.Height; y++ {
		for x := 0; x < f.Width; x++ {
			builder.WriteRune(f.Tiles[y][x].Rune())
		}

		if y < f.Height-1 {
			builder.WriteByte('\n')
		}
	}

	return builder.String()
}

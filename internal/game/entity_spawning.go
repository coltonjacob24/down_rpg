package game

import (
	"math/rand"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

// validSpawnPosition reports whether a position is suitable for an entity.
func validSpawnPosition(
	floor *world.Floor,
	position world.Position,
	occupied map[world.Position]bool,
) bool {
	if floor == nil || !floor.InBounds(position) {
		return false
	}

	if occupied[position] {
		return false
	}

	if position == floor.Entrance || position == floor.Exit {
		return false
	}

	return floor.TileAt(position) == world.TileFloor
}

// randomRoomPosition selects an available floor tile inside a room.
func randomRoomPosition(
	rng *rand.Rand,
	floor *world.Floor,
	room world.Room,
	occupied map[world.Position]bool,
) (world.Position, bool) {
	if rng == nil || floor == nil {
		return world.Position{}, false
	}

	var candidates []world.Position

	for y := room.Y; y < room.Y+room.Height; y++ {
		for x := room.X; x < room.X+room.Width; x++ {
			position := world.Position{X: x, Y: y}

			if validSpawnPosition(floor, position, occupied) {
				candidates = append(candidates, position)
			}
		}
	}

	if len(candidates) == 0 {
		return world.Position{}, false
	}

	return candidates[rng.Intn(len(candidates))], true
}

// SpawnNPCs creates friendly NPCs for a generated floor.
func SpawnNPCs(floor *world.Floor) []NPC {
	if floor == nil || len(floor.Rooms) < 3 {
		return nil
	}

	rng := rand.New(rand.NewSource(floor.Seed))

	// Exclude the entrance and exit rooms.
	var availableRooms []world.Room

	for _, room := range floor.Rooms {
		if room.Contains(floor.Entrance) ||
			room.Contains(floor.Exit) {
			continue
		}

		availableRooms = append(availableRooms, room)
	}

	if len(availableRooms) == 0 {
		return nil
	}

	// Start with one friendly NPC per floor.
	room := availableRooms[rng.Intn(len(availableRooms))]

	position, ok := randomRoomPosition(
		rng,
		floor,
		room,
		make(map[world.Position]bool),
	)
	if !ok {
		return nil
	}

	npcType := NPCType(rng.Intn(2))

	return []NPC{
		{
			Type:     npcType,
			Position: position,
		},
	}
}

// SpawnEnemies creates hostile enemies for a generated floor.
func SpawnEnemies(floor *world.Floor, npcs []NPC) []Enemy {
	if floor == nil || len(floor.Rooms) < 3 {
		return nil
	}

	rng := rand.New(rand.NewSource(floor.Seed))

	// Reserve NPC positions.
	occupied := make(map[world.Position]bool)

	for _, npc := range npcs {
		occupied[npc.Position] = true
	}

	// Exclude entrance and exit rooms.
	var availableRooms []world.Room

	for _, room := range floor.Rooms {
		if room.Contains(floor.Entrance) ||
			room.Contains(floor.Exit) {
			continue
		}

		availableRooms = append(availableRooms, room)
	}

	if len(availableRooms) == 0 {
		return nil
	}

	// Spawn between one and three enemies, limited by available rooms.
	count := min(rng.Intn(3)+1, len(availableRooms))

	enemies := make([]Enemy, 0, count)

	for i := 0; i < count; i++ {
		roomIndex := rng.Intn(len(availableRooms))
		room := availableRooms[roomIndex]

		// Remove the selected room so each enemy gets a different room.
		availableRooms = append(
			availableRooms[:roomIndex],
			availableRooms[roomIndex+1:]...,
		)

		position, ok := randomRoomPosition(
			rng,
			floor,
			room,
			occupied,
		)
		if !ok {
			continue
		}

		occupied[position] = true

		enemyType := EnemyType(rng.Intn(5))

		enemies = append(enemies, Enemy{
			Type:     enemyType,
			Position: position,
		})
	}

	return enemies
}

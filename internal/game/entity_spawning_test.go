package game

import (
	"reflect"
	"testing"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

// generateEntityTestFloor creates a predictable floor for spawning tests.
func generateEntityTestFloor(t *testing.T) *world.Floor {
	t.Helper()

	config := world.DefaultGeneratorConfig()

	generator, err := world.NewGenerator(config)
	if err != nil {
		t.Fatalf("failed to create world generator: %v", err)
	}

	floor, err := generator.Generate(12345)
	if err != nil {
		t.Fatalf("failed to generate test floor: %v", err)
	}

	return floor
}

// positionInProtectedRoom reports whether a position is in the entrance
// or exit room.
func positionInProtectedRoom(floor *world.Floor, position world.Position) bool {
	for _, room := range floor.Rooms {
		if room.Contains(floor.Entrance) || room.Contains(floor.Exit) {
			if room.Contains(position) {
				return true
			}
		}
	}

	return false
}

// positionInRoom reports whether a position belongs to any generated room.
func positionInRoom(floor *world.Floor, position world.Position) bool {
	for _, room := range floor.Rooms {
		if room.Contains(position) {
			return true
		}
	}

	return false
}

func TestSpawnNPCsPlacesNPCInValidRoom(t *testing.T) {
	floor := generateEntityTestFloor(t)

	npcs := SpawnNPCs(floor)

	if len(npcs) != 1 {
		t.Fatalf("expected 1 NPC, got %d", len(npcs))
	}

	for _, npc := range npcs {
		if !floor.InBounds(npc.Position) {
			t.Fatalf("NPC spawned out of bounds at %+v", npc.Position)
		}

		if floor.TileAt(npc.Position) != world.TileFloor {
			t.Errorf("NPC spawned on invalid tile at %+v", npc.Position)
		}

		if !positionInRoom(floor, npc.Position) {
			t.Errorf("NPC spawned outside a room at %+v", npc.Position)
		}

		if positionInProtectedRoom(floor, npc.Position) {
			t.Errorf("NPC spawned in entrance or exit room at %+v", npc.Position)
		}
	}
}

func TestSpawnEntitiesDoNotOverlap(t *testing.T) {
	floor := generateEntityTestFloor(t)

	npcs := SpawnNPCs(floor)
	enemies := SpawnEnemies(floor, npcs)

	occupied := make(map[world.Position]string)

	for _, npc := range npcs {
		if previous, exists := occupied[npc.Position]; exists {
			t.Fatalf(
				"NPC at %+v overlaps with %s",
				npc.Position,
				previous,
			)
		}

		occupied[npc.Position] = "NPC"
	}

	for _, enemy := range enemies {
		if previous, exists := occupied[enemy.Position]; exists {
			t.Fatalf(
				"Enemy at %+v overlaps with %s",
				enemy.Position,
				previous,
			)
		}

		occupied[enemy.Position] = "Enemy"
	}
}

func TestSpawnEnemiesUseValidRoomPositions(t *testing.T) {
	floor := generateEntityTestFloor(t)

	npcs := SpawnNPCs(floor)
	enemies := SpawnEnemies(floor, npcs)

	if len(enemies) == 0 {
		t.Fatal("expected at least one enemy to spawn")
	}

	for _, enemy := range enemies {
		if !floor.InBounds(enemy.Position) {
			t.Errorf("enemy spawned out of bounds at %+v", enemy.Position)
		}

		if floor.TileAt(enemy.Position) != world.TileFloor {
			t.Errorf("enemy spawned on invalid tile at %+v", enemy.Position)
		}

		if !positionInRoom(floor, enemy.Position) {
			t.Errorf("enemy spawned outside a room at %+v", enemy.Position)
		}

		if positionInProtectedRoom(floor, enemy.Position) {
			t.Errorf("enemy spawned in entrance or exit room at %+v", enemy.Position)
		}
	}
}

func TestEntitySpawningIsDeterministic(t *testing.T) {
	floor := generateEntityTestFloor(t)

	firstNPCs := SpawnNPCs(floor)
	firstEnemies := SpawnEnemies(floor, firstNPCs)

	secondNPCs := SpawnNPCs(floor)
	secondEnemies := SpawnEnemies(floor, secondNPCs)

	if !reflect.DeepEqual(firstNPCs, secondNPCs) {
		t.Error("NPC spawning is not deterministic")
	}

	if !reflect.DeepEqual(firstEnemies, secondEnemies) {
		t.Error("enemy spawning is not deterministic")
	}
}

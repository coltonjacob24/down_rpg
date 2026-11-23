package main

import (
	"fmt"
	"log"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func main() {
	config := world.DefaultGeneratorConfig()

	generator, err := world.NewGenerator(config)
	if err != nil {
		log.Fatal(err)
	}

	// Change this seed to generate a different floor.
	const seed int64 = 12345

	floor, err := generator.Generate(seed)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Dungeon Floor Preview\n")
	fmt.Printf("Seed: %d\n", seed)
	fmt.Printf("Rooms: %d\n\n", len(floor.Rooms))
	fmt.Println(floor.Render())
}

package game

// ItemCategory identifies the general purpose of an item.
type ItemCategory string

const (
	ItemUtility    ItemCategory = "utility"
	ItemConsumable ItemCategory = "consumable"
	ItemWeapon     ItemCategory = "weapon"
	ItemArmor      ItemCategory = "armor"
	ItemQuest      ItemCategory = "quest"
)

// ItemDefinition describes an item in the game.
type ItemDefinition struct {
	ID          string
	Name        string
	Description string
	Category    ItemCategory
	Stackable   bool
}

// ItemCatalog contains the definitions of available items.
var ItemCatalog = map[string]ItemDefinition{
	"flashlight": {
		ID:          "flashlight",
		Name:        "Flashlight",
		Description: "A portable source of light.",
		Category:    ItemUtility,
	},
	"compass": {
		ID:          "compass",
		Name:        "Compass",
		Description: "Helps determine direction.",
		Category:    ItemUtility,
	},
	"pocket_knife": {
		ID:          "pocket_knife",
		Name:        "Pocket Knife",
		Description: "A small folding knife.",
		Category:    ItemWeapon,
	},
	"rope": {
		ID:          "rope",
		Name:        "Rope",
		Description: "A length of sturdy rope.",
		Category:    ItemUtility,
	},
	"matches": {
		ID:          "matches",
		Name:        "Matches",
		Description: "Used to create a small flame.",
		Category:    ItemConsumable,
		Stackable:   true,
	},
	"water_bottle": {
		ID:          "water_bottle",
		Name:        "Water Bottle",
		Description: "A bottle of drinking water.",
		Category:    ItemConsumable,
		Stackable:   true,
	},
	"snack_bar": {
		ID:          "snack_bar",
		Name:        "Snack Bar",
		Description: "A small packaged snack.",
		Category:    ItemConsumable,
		Stackable:   true,
	},
	"first_aid_kit": {
		ID:          "first_aid_kit",
		Name:        "First Aid Kit",
		Description: "Supplies for treating injuries.",
		Category:    ItemConsumable,
		Stackable:   true,
	},
}

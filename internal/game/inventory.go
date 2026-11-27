package game

// ItemStack represents an item and its quantity.
type ItemStack struct {
	ItemID   string
	Quantity int
}

// Inventory contains the items carried by the player.
type Inventory struct {
	Items []ItemStack
}

// NewStartingInventory creates the player's initial inventory.
func NewStartingInventory() Inventory {
	return Inventory{
		Items: []ItemStack{
			{ItemID: "flashlight", Quantity: 1},
			{ItemID: "compass", Quantity: 1},
			{ItemID: "pocket_knife", Quantity: 1},
			{ItemID: "rope", Quantity: 1},
			{ItemID: "matches", Quantity: 10},
			{ItemID: "water_bottle", Quantity: 1},
			{ItemID: "snack_bar", Quantity: 1},
			{ItemID: "first_aid_kit", Quantity: 1},
		},
	}
}

// Add adds an item to the inventory.
func (inv *Inventory) Add(itemID string, quantity int) bool {
	if inv == nil || quantity <= 0 {
		return false
	}

	definition, exists := ItemCatalog[itemID]
	if !exists {
		return false
	}

	if definition.Stackable {
		for i := range inv.Items {
			if inv.Items[i].ItemID == itemID {
				inv.Items[i].Quantity += quantity
				return true
			}
		}
	}

	inv.Items = append(inv.Items, ItemStack{
		ItemID:   itemID,
		Quantity: quantity,
	})

	return true
}

// Remove removes a quantity of an item from the inventory.
func (inv *Inventory) Remove(itemID string, quantity int) bool {
	if inv == nil || quantity <= 0 {
		return false
	}

	for i := range inv.Items {
		if inv.Items[i].ItemID != itemID {
			continue
		}

		if inv.Items[i].Quantity < quantity {
			return false
		}

		inv.Items[i].Quantity -= quantity

		if inv.Items[i].Quantity == 0 {
			inv.Items = append(inv.Items[:i], inv.Items[i+1:]...)
		}

		return true
	}

	return false
}

// Count returns the quantity of an item in the inventory.
func (inv *Inventory) Count(itemID string) int {
	if inv == nil {
		return 0
	}

	for _, item := range inv.Items {
		if item.ItemID == itemID {
			return item.Quantity
		}
	}

	return 0
}

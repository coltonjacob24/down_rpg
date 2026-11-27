package game

import "testing"

func TestNewStartingInventory(t *testing.T) {
	inv := NewStartingInventory()

	expected := map[string]int{
		"flashlight":    1,
		"compass":       1,
		"pocket_knife":  1,
		"rope":          1,
		"matches":       10,
		"water_bottle":  1,
		"snack_bar":     1,
		"first_aid_kit": 1,
	}

	for itemID, quantity := range expected {
		if got := inv.Count(itemID); got != quantity {
			t.Errorf("%s: expected quantity %d, got %d", itemID, quantity, got)
		}
	}

	if len(inv.Items) != len(expected) {
		t.Errorf("expected %d inventory entries, got %d", len(expected), len(inv.Items))
	}
}

func TestInventoryAddStackableItem(t *testing.T) {
	inv := NewStartingInventory()

	if !inv.Add("matches", 5) {
		t.Fatal("expected adding matches to succeed")
	}

	if got := inv.Count("matches"); got != 15 {
		t.Errorf("expected 15 matches, got %d", got)
	}

	if len(inv.Items) != 8 {
		t.Errorf("expected stackable item to reuse existing entry; got %d entries", len(inv.Items))
	}
}

func TestInventoryAddNonStackableItem(t *testing.T) {
	var inv Inventory

	if !inv.Add("flashlight", 1) {
		t.Fatal("expected first flashlight addition to succeed")
	}

	if !inv.Add("flashlight", 1) {
		t.Fatal("expected second flashlight addition to succeed")
	}

	if len(inv.Items) != 2 {
		t.Fatalf("expected 2 separate entries, got %d", len(inv.Items))
	}

	if got := inv.Count("flashlight"); got != 1 {
		t.Errorf("expected Count to return the first matching entry's quantity (1), got %d", got)
	}
}

func TestInventoryRemovePartialQuantity(t *testing.T) {
	inv := NewStartingInventory()

	if !inv.Remove("matches", 3) {
		t.Fatal("expected removing matches to succeed")
	}

	if got := inv.Count("matches"); got != 7 {
		t.Errorf("expected 7 matches remaining, got %d", got)
	}
}

func TestInventoryRemoveEntireStack(t *testing.T) {
	inv := NewStartingInventory()

	if !inv.Remove("matches", 10) {
		t.Fatal("expected removing all matches to succeed")
	}

	if got := inv.Count("matches"); got != 0 {
		t.Errorf("expected 0 matches remaining, got %d", got)
	}

	for _, item := range inv.Items {
		if item.ItemID == "matches" {
			t.Error("expected matches entry to be removed from inventory")
		}
	}
}

func TestInventoryRejectInvalidOperations(t *testing.T) {
	var inv Inventory

	tests := []struct {
		name     string
		itemID   string
		quantity int
	}{
		{"unknown item", "unknown_item", 1},
		{"zero quantity", "matches", 0},
		{"negative quantity", "matches", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if inv.Add(tt.itemID, tt.quantity) {
				t.Error("expected Add to reject invalid operation")
			}

			if inv.Remove(tt.itemID, tt.quantity) {
				t.Error("expected Remove to reject invalid operation")
			}
		})
	}
}

func TestInventoryRemoveInsufficientQuantity(t *testing.T) {
	inv := NewStartingInventory()

	if inv.Remove("matches", 11) {
		t.Fatal("expected removal to fail when quantity is insufficient")
	}

	if got := inv.Count("matches"); got != 10 {
		t.Errorf("expected inventory to remain unchanged, got %d matches", got)
	}
}

func TestInventoryCountMissingItem(t *testing.T) {
	inv := NewStartingInventory()

	if got := inv.Count("unknown_item"); got != 0 {
		t.Errorf("expected missing item count to be 0, got %d", got)
	}
}

func TestNilInventory(t *testing.T) {
	var inv *Inventory

	if inv.Add("matches", 1) {
		t.Error("expected Add on nil inventory to fail")
	}

	if inv.Remove("matches", 1) {
		t.Error("expected Remove on nil inventory to fail")
	}

	if got := inv.Count("matches"); got != 0 {
		t.Errorf("expected Count on nil inventory to return 0, got %d", got)
	}
}

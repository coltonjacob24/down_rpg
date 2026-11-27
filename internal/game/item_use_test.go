package game

import (
	"errors"
	"testing"

	"github.com/coltonjacob24/down_rpg/internal/game/world"
)

func newTestPlayer(t *testing.T) *Player {
	t.Helper()

	config := world.DefaultGeneratorConfig()
	generator, err := world.NewGenerator(config)
	if err != nil {
		t.Fatalf("failed to create generator: %v", err)
	}

	floor, err := generator.Generate(12345)
	if err != nil {
		t.Fatalf("failed to generate floor: %v", err)
	}

	player, err := NewPlayer(floor)
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	return player
}

func TestUseWaterBottle(t *testing.T) {
	player := newTestPlayer(t)
	player.Stats.Thirst = 50

	restored, err := player.UseItem("water_bottle")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if restored != 30 {
		t.Errorf("expected 30 thirst restored, got %d", restored)
	}

	if player.Stats.Thirst != 80 {
		t.Errorf("expected thirst 80, got %d", player.Stats.Thirst)
	}

	if player.Inventory.Count("water_bottle") != 0 {
		t.Error("expected water bottle to be consumed")
	}
}

func TestUseSnackBar(t *testing.T) {
	player := newTestPlayer(t)
	player.Stats.Hunger = 50

	restored, err := player.UseItem("snack_bar")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if restored != 25 {
		t.Errorf("expected 25 hunger restored, got %d", restored)
	}

	if player.Stats.Hunger != 75 {
		t.Errorf("expected hunger 75, got %d", player.Stats.Hunger)
	}

	if player.Inventory.Count("snack_bar") != 0 {
		t.Error("expected snack bar to be consumed")
	}
}

func TestUseFirstAidKit(t *testing.T) {
	player := newTestPlayer(t)
	player.Stats.Health = 50

	restored, err := player.UseItem("first_aid_kit")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if restored != 40 {
		t.Errorf("expected 40 health restored, got %d", restored)
	}

	if player.Stats.Health != 90 {
		t.Errorf("expected health 90, got %d", player.Stats.Health)
	}

	if player.Inventory.Count("first_aid_kit") != 0 {
		t.Error("expected first aid kit to be consumed")
	}
}

func TestUseItemDoesNotExceedMaximum(t *testing.T) {
	tests := []struct {
		name     string
		itemID   string
		setStats func(*Player)
		getStat  func(*Player) int
		expected int
	}{
		{
			name:   "water bottle",
			itemID: "water_bottle",
			setStats: func(p *Player) {
				p.Stats.Thirst = 90
			},
			getStat: func(p *Player) int {
				return p.Stats.Thirst
			},
			expected: 100,
		},
		{
			name:   "snack bar",
			itemID: "snack_bar",
			setStats: func(p *Player) {
				p.Stats.Hunger = 90
			},
			getStat: func(p *Player) int {
				return p.Stats.Hunger
			},
			expected: 100,
		},
		{
			name:   "first aid kit",
			itemID: "first_aid_kit",
			setStats: func(p *Player) {
				p.Stats.Health = 90
			},
			getStat: func(p *Player) int {
				return p.Stats.Health
			},
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player := newTestPlayer(t)
			tt.setStats(player)

			_, err := player.UseItem(tt.itemID)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := tt.getStat(player); got != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, got)
			}
		})
	}
}

func TestUseItemProvidesNoBenefit(t *testing.T) {
	player := newTestPlayer(t)

	tests := []struct {
		itemID string
	}{
		{"water_bottle"},
		{"snack_bar"},
		{"first_aid_kit"},
	}

	for _, tt := range tests {
		t.Run(tt.itemID, func(t *testing.T) {
			before := player.Inventory.Count(tt.itemID)

			_, err := player.UseItem(tt.itemID)

			if !errors.Is(err, ErrNoBenefit) {
				t.Errorf("expected ErrNoBenefit, got %v", err)
			}

			if player.Inventory.Count(tt.itemID) != before {
				t.Error("item should not be consumed when it provides no benefit")
			}
		})
	}
}

func TestUseItemNotOwned(t *testing.T) {
	player := newTestPlayer(t)
	player.Stats.Thirst = 50

	// Use the starting water bottle.
	if _, err := player.UseItem("water_bottle"); err != nil {
		t.Fatalf("unexpected error using first water bottle: %v", err)
	}

	// The bottle should now be gone.
	if player.Inventory.Count("water_bottle") != 0 {
		t.Fatal("expected water bottle to be consumed")
	}

	// Attempting to use another should fail.
	_, err := player.UseItem("water_bottle")

	if !errors.Is(err, ErrItemNotOwned) {
		t.Errorf("expected ErrItemNotOwned, got %v", err)
	}
}

func TestUseNonConsumableItem(t *testing.T) {
	player := newTestPlayer(t)

	_, err := player.UseItem("pocket_knife")

	if !errors.Is(err, ErrItemCannotBeUsed) {
		t.Fatalf("expected ErrItemCannotBeUsed, got %v", err)
	}

	if player.Inventory.Count("pocket_knife") != 1 {
		t.Fatal("pocket knife should remain in inventory")
	}
}

func TestUseUnknownItem(t *testing.T) {
	player := newTestPlayer(t)

	_, err := player.UseItem("unknown_item")

	if !errors.Is(err, ErrItemNotOwned) {
		t.Errorf("expected ErrItemNotOwned, got %v", err)
	}
}

func TestUseItemNilPlayer(t *testing.T) {
	var player *Player

	_, err := player.UseItem("water_bottle")

	if err == nil {
		t.Error("expected an error when using an item with a nil player")
	}
}

func TestUseFlashlightTurnsOn(t *testing.T) {
	player := newTestPlayer(t)

	_, err := player.UseItem("flashlight")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !player.FlashlightOn {
		t.Fatal("expected flashlight to be on")
	}

	if player.Inventory.Count("flashlight") != 1 {
		t.Fatal("flashlight should remain in inventory")
	}
}

func TestUseFlashlightTurnsOff(t *testing.T) {
	player := newTestPlayer(t)

	player.FlashlightOn = true

	_, err := player.UseItem("flashlight")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if player.FlashlightOn {
		t.Fatal("expected flashlight to be off")
	}

	if player.Inventory.Count("flashlight") != 1 {
		t.Fatal("flashlight should remain in inventory")
	}
}

func TestUseFlashlightCannotTurnOnWithEmptyBattery(t *testing.T) {
	player := newTestPlayer(t)

	player.FlashlightBattery = 0

	_, err := player.UseItem("flashlight")

	if !errors.Is(err, ErrFlashlightBatteryDepleted) {
		t.Fatalf("expected ErrFlashlightBatteryDepleted, got %v", err)
	}

	if player.FlashlightOn {
		t.Fatal("flashlight should remain off")
	}
}

func TestUseFlashlightCanTurnOffWithEmptyBattery(t *testing.T) {
	player := newTestPlayer(t)

	player.FlashlightOn = true
	player.FlashlightBattery = 0

	_, err := player.UseItem("flashlight")
	if err != nil {
		t.Fatalf("unexpected error turning off flashlight: %v", err)
	}

	if player.FlashlightOn {
		t.Fatal("expected flashlight to turn off")
	}
}

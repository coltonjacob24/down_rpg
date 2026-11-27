package game

import "errors"

const (
	WaterBottleThirstRestore = 30
	SnackBarHungerRestore    = 25
	FirstAidKitHealthRestore = 40
)

var (
	ErrItemNotOwned              = errors.New("you don't have that item")
	ErrItemCannotBeUsed          = errors.New("that item cannot be used")
	ErrNoBenefit                 = errors.New("that item would provide no benefit")
	ErrFlashlightBatteryDepleted = errors.New("flashlight battery is depleted")
)

func (p *Player) UseItem(itemID string) (int, error) {
	if p == nil {
		return 0, errors.New("player unavailable")
	}

	if p.Inventory.Count(itemID) <= 0 {
		return 0, ErrItemNotOwned
	}

	// Utility items have their own behavior.
	switch itemID {
	case "flashlight":
		if p.FlashlightOn {
			p.FlashlightOn = false
			return 0, nil
		}

		if p.FlashlightBattery <= 0 {
			return 0, ErrFlashlightBatteryDepleted
		}

		p.FlashlightOn = true
		return 0, nil
	}

	// Consumable items restore player attributes.
	var restored int

	switch itemID {
	case "water_bottle":
		restored = min(WaterBottleThirstRestore, 100-p.Stats.Thirst)

	case "snack_bar":
		restored = min(SnackBarHungerRestore, 100-p.Stats.Hunger)

	case "first_aid_kit":
		restored = min(FirstAidKitHealthRestore, p.Stats.MaxHealth-p.Stats.Health)

	default:
		return 0, ErrItemCannotBeUsed
	}

	if restored <= 0 {
		return 0, ErrNoBenefit
	}

	if !p.Inventory.Remove(itemID, 1) {
		return 0, ErrItemNotOwned
	}

	switch itemID {
	case "water_bottle":
		p.Stats.Thirst += restored

	case "snack_bar":
		p.Stats.Hunger += restored

	case "first_aid_kit":
		p.Stats.Health += restored
	}

	return restored, nil
}

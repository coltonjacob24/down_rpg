package game

import "testing"

func TestFlashlightBatteryDrainsAfterTwelveMinutes(t *testing.T) {
	player := &Player{
		FlashlightOn:      true,
		FlashlightBattery: 100,
	}

	player.AdvanceFlashlightTime(11)

	if player.FlashlightBattery != 100 {
		t.Fatalf("expected battery 100, got %d", player.FlashlightBattery)
	}

	if player.FlashlightDrainProgress != 11 {
		t.Fatalf("expected drain progress 2, got %d", player.FlashlightDrainProgress)
	}

	player.AdvanceFlashlightTime(1)

	if player.FlashlightBattery != 99 {
		t.Fatalf("expected battery 99, got %d", player.FlashlightBattery)
	}

	if player.FlashlightDrainProgress != 0 {
		t.Fatalf("expected drain progress 0, got %d", player.FlashlightDrainProgress)
	}
}

func TestFlashlightDoesNotDrainWhenOff(t *testing.T) {
	player := &Player{
		FlashlightOn:            true,
		FlashlightBattery:       100,
		FlashlightDrainProgress: 2,
	}

	player.FlashlightOn = false
	player.AdvanceFlashlightTime(10)

	if player.FlashlightBattery != 100 {
		t.Fatalf("expected battery 100, got %d", player.FlashlightBattery)
	}

	if player.FlashlightDrainProgress != 2 {
		t.Fatalf("expected progress 2, got %d", player.FlashlightDrainProgress)
	}
}

func TestFlashlightAutomaticallyShutsOffWhenDepleted(t *testing.T) {
	player := &Player{
		FlashlightOn:            true,
		FlashlightBattery:       1,
		FlashlightDrainProgress: 11,
	}

	shutOff := player.AdvanceFlashlightTime(1)

	if !shutOff {
		t.Fatal("expected flashlight to shut off")
	}

	if player.FlashlightOn {
		t.Fatal("expected flashlight to be off")
	}

	if player.FlashlightBattery != 0 {
		t.Fatalf("expected battery 0, got %d", player.FlashlightBattery)
	}

	if player.FlashlightDrainProgress != 0 {
		t.Fatalf("expected progress 0, got %d", player.FlashlightDrainProgress)
	}
}

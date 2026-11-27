package game

import (
	"math/rand"
	"testing"
)

func TestEnvironmentalSoundCycleNoRepeatsBeforeExhaustion(t *testing.T) {
	cycle := NewEnvironmentalSoundCycle()
	rng := rand.New(rand.NewSource(1))

	seen := make(map[string]bool)

	for range EnvironmentalSounds {
		sound, ok := cycle.Next(rng)
		if !ok {
			t.Fatal("expected an environmental sound")
		}

		if seen[sound.ID] {
			t.Fatalf("environmental sound repeated before exhaustion: %s", sound.ID)
		}

		seen[sound.ID] = true
	}

	if len(seen) != len(EnvironmentalSounds) {
		t.Fatalf(
			"expected %d unique sounds, got %d",
			len(EnvironmentalSounds),
			len(seen),
		)
	}
}

func TestEnvironmentalSoundCycleRefillsAfterExhaustion(t *testing.T) {
	cycle := NewEnvironmentalSoundCycle()
	rng := rand.New(rand.NewSource(2))

	for range EnvironmentalSounds {
		if _, ok := cycle.Next(rng); !ok {
			t.Fatal("expected sound before pool exhaustion")
		}
	}

	sound, ok := cycle.Next(rng)
	if !ok {
		t.Fatal("expected cycle to refill after exhaustion")
	}

	if sound.ID == "" {
		t.Fatal("expected refilled sound to have an ID")
	}
}

func TestEnvironmentalSoundCycleNilRandom(t *testing.T) {
	cycle := NewEnvironmentalSoundCycle()

	if _, ok := cycle.Next(nil); ok {
		t.Fatal("expected nil RNG to return no sound")
	}
}

func TestEnvironmentalSoundCycleNilReceiver(t *testing.T) {
	var cycle *EnvironmentalSoundCycle
	rng := rand.New(rand.NewSource(3))

	if _, ok := cycle.Next(rng); ok {
		t.Fatal("expected nil cycle to return no sound")
	}
}

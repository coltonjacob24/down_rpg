package game

import (
	"math/rand"
	"testing"
)

func TestEnvironmentalSchedulerWaitsForInterval(t *testing.T) {
	scheduler := NewEnvironmentalSoundScheduler()
	rng := rand.New(rand.NewSource(1))

	// Initialize the randomized interval.
	if scheduler.Advance(1, rng) {
		t.Fatal("scheduler should not trigger immediately")
	}

	remaining := scheduler.minutesUntilNext

	if remaining < EnvironmentalSoundMinInterval-1 ||
		remaining > EnvironmentalSoundMaxInterval-1 {
		t.Fatalf("unexpected remaining interval: %d", remaining)
	}

	// Advance without exhausting the interval.
	if scheduler.Advance(remaining-1, rng) {
		t.Fatal("scheduler triggered before its interval elapsed")
	}

	// The final minute should trigger the opportunity.
	if !scheduler.Advance(1, rng) {
		t.Fatal("expected scheduler opportunity after interval elapsed")
	}
}

func TestEnvironmentalSchedulerUsesRandomIntervals(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	first := NewEnvironmentalSoundScheduler()
	second := NewEnvironmentalSoundScheduler()

	if first.Advance(1, rng) {
		t.Fatal("first scheduler triggered unexpectedly")
	}

	firstInterval := first.minutesUntilNext

	if firstInterval < EnvironmentalSoundMinInterval-1 ||
		firstInterval > EnvironmentalSoundMaxInterval-1 {
		t.Fatalf("first interval out of range: %d", firstInterval)
	}

	// A separate scheduler with the same seed should produce
	// the same initial interval.
	rng2 := rand.New(rand.NewSource(42))

	if second.Advance(1, rng2) {
		t.Fatal("second scheduler triggered unexpectedly")
	}

	if first.minutesUntilNext != second.minutesUntilNext {
		t.Fatal("expected deterministic intervals with identical RNG seeds")
	}
}

func TestEnvironmentalSchedulerRejectsInvalidInput(t *testing.T) {
	scheduler := NewEnvironmentalSoundScheduler()
	rng := rand.New(rand.NewSource(1))

	if scheduler.Advance(0, rng) {
		t.Fatal("zero minutes should not trigger an opportunity")
	}

	if scheduler.Advance(-5, rng) {
		t.Fatal("negative minutes should not trigger an opportunity")
	}

	if scheduler.Advance(10, nil) {
		t.Fatal("nil RNG should not trigger an opportunity")
	}

	var nilScheduler *EnvironmentalSoundScheduler

	if nilScheduler.Advance(10, rng) {
		t.Fatal("nil scheduler should not trigger an opportunity")
	}
}

package game

import (
	"math/rand"
	"testing"
)

func TestAuditoryEventCycleNoRepeatsBeforeExhaustion(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	cycle := NewAuditoryEventCycle()

	tier := SanityBroken
	eligibleCount := 0

	for _, event := range auditoryEvents {
		if tier >= event.MinTier {
			eligibleCount++
		}
	}

	seen := make(map[string]bool)

	for i := 0; i < eligibleCount; i++ {
		event, ok := cycle.Next(tier, rng)
		if !ok {
			t.Fatal("expected an auditory event")
		}

		if seen[event.ID] {
			t.Fatalf("event %q repeated before pool exhaustion", event.ID)
		}

		seen[event.ID] = true
	}

	if len(seen) != eligibleCount {
		t.Fatalf("expected %d unique events, got %d",
			eligibleCount, len(seen))
	}
}

func TestAuditoryEventCycleRefillsAfterExhaustion(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	cycle := NewAuditoryEventCycle()

	tier := SanityUneasy
	eligibleCount := 0

	for _, event := range auditoryEvents {
		if tier >= event.MinTier {
			eligibleCount++
		}
	}

	for i := 0; i < eligibleCount; i++ {
		if _, ok := cycle.Next(tier, rng); !ok {
			t.Fatal("expected an auditory event")
		}
	}

	event, ok := cycle.Next(tier, rng)
	if !ok {
		t.Fatal("expected a new event after pool refill")
	}

	if event.ID == "" {
		t.Fatal("expected a valid event after pool refill")
	}
}

func TestAuditoryEventCycleRebuildsWhenTierChanges(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	cycle := NewAuditoryEventCycle()

	_, ok := cycle.Next(SanityUneasy, rng)
	if !ok {
		t.Fatal("expected an event at uneasy sanity")
	}

	// Higher tiers unlock additional events.
	for _, event := range auditoryEvents {
		if event.MinTier == SanityBroken {
			found := false

			for i := 0; i < 100; i++ {
				selected, ok := cycle.Next(SanityBroken, rng)
				if !ok {
					t.Fatal("expected an event at broken sanity")
				}

				if selected.ID == event.ID {
					found = true
					break
				}
			}

			if !found {
				t.Fatalf("expected newly eligible event %q", event.ID)
			}
		}
	}
}

func TestAuditoryEventCycleStableSanity(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	cycle := NewAuditoryEventCycle()

	_, ok := cycle.Next(SanityStable, rng)

	if ok {
		t.Fatal("stable sanity should not produce auditory events")
	}
}

func TestAuditoryEventCycleNilRandom(t *testing.T) {
	cycle := NewAuditoryEventCycle()

	_, ok := cycle.Next(SanityDisturbed, nil)

	if ok {
		t.Fatal("nil random source should not produce an event")
	}
}

func TestAuditoryEventCycleNilReceiver(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	var cycle *AuditoryEventCycle

	_, ok := cycle.Next(SanityDisturbed, rng)

	if ok {
		t.Fatal("nil cycle should not produce an event")
	}
}

package game

import "testing"

func TestSanityDrainsAfterTenMinutes(t *testing.T) {
	player := &Player{}
	player.Stats.Sanity = 100

	if lost := player.AdvanceSanityTime(9); lost != 0 {
		t.Fatalf("expected 0 sanity lost, got %d", lost)
	}

	if player.Stats.Sanity != 100 {
		t.Fatalf("expected sanity 100, got %d", player.Stats.Sanity)
	}

	if lost := player.AdvanceSanityTime(1); lost != 1 {
		t.Fatalf("expected 1 sanity lost, got %d", lost)
	}

	if player.Stats.Sanity != 99 {
		t.Fatalf("expected sanity 99, got %d", player.Stats.Sanity)
	}
}

func TestSanityPreservesPartialProgress(t *testing.T) {
	player := &Player{}
	player.Stats.Sanity = 100

	player.AdvanceSanityTime(6)

	if player.SanityDrainProgress != 6 {
		t.Fatalf("expected progress 6, got %d", player.SanityDrainProgress)
	}

	player.AdvanceSanityTime(4)

	if player.Stats.Sanity != 99 {
		t.Fatalf("expected sanity 99, got %d", player.Stats.Sanity)
	}

	if player.SanityDrainProgress != 0 {
		t.Fatalf("expected progress 0, got %d", player.SanityDrainProgress)
	}
}

func TestSanityCannotDropBelowZero(t *testing.T) {
	player := &Player{}
	player.Stats.Sanity = 1

	lost := player.AdvanceSanityTime(20)

	if lost != 1 {
		t.Fatalf("expected 1 sanity lost, got %d", lost)
	}

	if player.Stats.Sanity != 0 {
		t.Fatalf("expected sanity 0, got %d", player.Stats.Sanity)
	}
}

func TestSanityDoesNotDrainBelowZero(t *testing.T) {
	player := &Player{}
	player.Stats.Sanity = 0

	if lost := player.AdvanceSanityTime(100); lost != 0 {
		t.Fatalf("expected 0 sanity lost, got %d", lost)
	}
}

func TestSanityDoesNotDrainForNonPositiveTime(t *testing.T) {
	player := &Player{}
	player.Stats.Sanity = 100

	player.AdvanceSanityTime(0)
	player.AdvanceSanityTime(-5)

	if player.Stats.Sanity != 100 || player.SanityDrainProgress != 0 {
		t.Fatal("sanity should not change for non-positive time")
	}
}
func TestSanityTierFor(t *testing.T) {
	tests := []struct {
		name     string
		sanity   int
		expected SanityTier
	}{
		{"stable", 100, SanityStable},
		{"stable boundary", 76, SanityStable},
		{"uneasy", 75, SanityUneasy},
		{"uneasy boundary", 51, SanityUneasy},
		{"disturbed", 50, SanityDisturbed},
		{"disturbed boundary", 26, SanityDisturbed},
		{"unstable", 25, SanityUnstable},
		{"unstable boundary", 16, SanityUnstable},
		{"critical", 15, SanityCritical},
		{"critical boundary", 1, SanityCritical},
		{"broken", 0, SanityBroken},
		{"negative sanity", -1, SanityBroken},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := SanityTierFor(test.sanity)

			if got != test.expected {
				t.Fatalf("expected tier %d, got %d", test.expected, got)
			}
		})
	}
}

func TestPlayerSanityTier(t *testing.T) {
	player := &Player{}
	player.Stats.Sanity = 15

	if got := player.SanityTier(); got != SanityCritical {
		t.Fatalf("expected critical tier, got %d", got)
	}
}

func TestNilPlayerSanityTier(t *testing.T) {
	var player *Player

	if got := player.SanityTier(); got != SanityBroken {
		t.Fatalf("expected broken tier for nil player, got %d", got)
	}
}

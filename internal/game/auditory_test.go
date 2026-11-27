package game

import "testing"

func TestAuditorySchedulerStableSanityProducesNoOpportunities(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	if scheduler.Advance(100, SanityStable) {
		t.Fatal("stable sanity should not produce auditory opportunities")
	}
}

func TestAuditorySchedulerUneasyInterval(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	if scheduler.Advance(29, SanityUneasy) {
		t.Fatal("opportunity occurred before 30 minutes")
	}

	if !scheduler.Advance(1, SanityUneasy) {
		t.Fatal("expected opportunity after 30 minutes")
	}
}

func TestAuditorySchedulerDisturbedInterval(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	if scheduler.Advance(19, SanityDisturbed) {
		t.Fatal("opportunity occurred before 20 minutes")
	}

	if !scheduler.Advance(1, SanityDisturbed) {
		t.Fatal("expected opportunity after 20 minutes")
	}
}

func TestAuditorySchedulerUnstableInterval(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	if scheduler.Advance(11, SanityUnstable) {
		t.Fatal("opportunity occurred before 12 minutes")
	}

	if !scheduler.Advance(1, SanityUnstable) {
		t.Fatal("expected opportunity after 12 minutes")
	}
}

func TestAuditorySchedulerCriticalInterval(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	if scheduler.Advance(7, SanityCritical) {
		t.Fatal("opportunity occurred before 8 minutes")
	}

	if !scheduler.Advance(1, SanityCritical) {
		t.Fatal("expected opportunity after 8 minutes")
	}
}

func TestAuditorySchedulerBrokenInterval(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	if scheduler.Advance(4, SanityBroken) {
		t.Fatal("opportunity occurred before 5 minutes")
	}

	if !scheduler.Advance(1, SanityBroken) {
		t.Fatal("expected opportunity after 5 minutes")
	}
}

func TestAuditorySchedulerResetsAfterOpportunity(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	if !scheduler.Advance(30, SanityUneasy) {
		t.Fatal("expected first opportunity")
	}

	if scheduler.Advance(29, SanityUneasy) {
		t.Fatal("expected scheduler to reset after opportunity")
	}

	if !scheduler.Advance(1, SanityUneasy) {
		t.Fatal("expected second opportunity after another 30 minutes")
	}
}

func TestAuditorySchedulerResetsAtStableSanity(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	scheduler.Advance(20, SanityUneasy)
	scheduler.Advance(1, SanityStable)

	if scheduler.Advance(10, SanityUneasy) {
		t.Fatal("stable sanity should reset accumulated time")
	}

	if !scheduler.Advance(20, SanityUneasy) {
		t.Fatal("expected opportunity after a fresh 30-minute interval")
	}
}

func TestAuditorySchedulerIgnoresInvalidTime(t *testing.T) {
	scheduler := NewAuditoryScheduler()

	if scheduler.Advance(0, SanityUneasy) {
		t.Fatal("zero minutes should not produce an opportunity")
	}

	if scheduler.Advance(-5, SanityUneasy) {
		t.Fatal("negative minutes should not produce an opportunity")
	}
}
func TestAuditoryEventsHaveValidOrigins(t *testing.T) {
	for _, event := range auditoryEvents {
		t.Run(event.ID, func(t *testing.T) {
			if event.Origin == AuditoryOriginUnknown {
				t.Fatal("event has unknown origin")
			}

			switch event.Origin {
			case AuditoryOriginWorld,
				AuditoryOriginUncertain,
				AuditoryOriginPsychological:
				// Valid origin.
			default:
				t.Fatalf("invalid auditory origin: %v", event.Origin)
			}
		})
	}
}

package game

// AuditoryScheduler controls how often auditory disturbances may occur.
// It creates opportunities; it does not generate or play sounds.
type AuditoryScheduler struct {
	minutesSinceLastOpportunity int
}

// NewAuditoryScheduler creates a fresh auditory scheduler.
func NewAuditoryScheduler() *AuditoryScheduler {
	return &AuditoryScheduler{}
}

// Advance advances the scheduler by the supplied number of in-game minutes.
// It returns true when an auditory event opportunity becomes available.
func (s *AuditoryScheduler) Advance(minutes int, tier SanityTier) bool {
	if s == nil || minutes <= 0 {
		return false
	}

	interval := auditoryInterval(tier)
	if interval == 0 {
		s.minutesSinceLastOpportunity = 0
		return false
	}

	s.minutesSinceLastOpportunity += minutes

	if s.minutesSinceLastOpportunity >= interval {
		s.minutesSinceLastOpportunity = 0
		return true
	}

	return false
}

// auditoryInterval returns the number of in-game minutes between
// auditory event opportunities for the given sanity tier.
func auditoryInterval(tier SanityTier) int {
	switch tier {
	case SanityUneasy:
		return 30
	case SanityDisturbed:
		return 20
	case SanityUnstable:
		return 12
	case SanityCritical:
		return 8
	case SanityBroken:
		return 5
	default:
		return 0
	}
}

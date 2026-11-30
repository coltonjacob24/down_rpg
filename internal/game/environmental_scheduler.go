package game

import "math/rand"

const (
	EnvironmentalSoundMinInterval = 40
	EnvironmentalSoundMaxInterval = 80
)

// EnvironmentalSoundScheduler controls when genuine environmental
// sound events become eligible to occur.
type EnvironmentalSoundScheduler struct {
	minutesUntilNext int
}

// NewEnvironmentalSoundScheduler creates a new scheduler.
func NewEnvironmentalSoundScheduler() *EnvironmentalSoundScheduler {
	return &EnvironmentalSoundScheduler{}
}

// Advance advances the scheduler and reports whether a sound opportunity
// has occurred.
func (s *EnvironmentalSoundScheduler) Advance(
	minutes int,
	rng *rand.Rand,
) bool {
	if s == nil || minutes <= 0 || rng == nil {
		return false
	}

	// Establish the initial randomized interval.
	if s.minutesUntilNext <= 0 {
		s.minutesUntilNext = EnvironmentalSoundMinInterval +
			rng.Intn(
				EnvironmentalSoundMaxInterval-
					EnvironmentalSoundMinInterval+1,
			)
	}

	s.minutesUntilNext -= minutes

	if s.minutesUntilNext > 0 {
		return false
	}

	// Schedule the next opportunity.
	s.minutesUntilNext = EnvironmentalSoundMinInterval +
		rng.Intn(
			EnvironmentalSoundMaxInterval-
				EnvironmentalSoundMinInterval+1,
		)

	return true
}

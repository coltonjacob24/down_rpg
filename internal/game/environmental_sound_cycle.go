package game

import "math/rand"

// EnvironmentalSoundCycle selects environmental sounds without
// replacement until its available sound pool has been exhausted.
type EnvironmentalSoundCycle struct {
	initialized bool
	remaining   []EnvironmentalSound
}

// NewEnvironmentalSoundCycle creates a new environmental sound cycle.
func NewEnvironmentalSoundCycle() *EnvironmentalSoundCycle {
	return &EnvironmentalSoundCycle{}
}

// Next returns the next shuffled environmental sound.
func (c *EnvironmentalSoundCycle) Next(
	rng *rand.Rand,
) (EnvironmentalSound, bool) {
	if c == nil || rng == nil {
		return EnvironmentalSound{}, false
	}

	// Build the initial sound pool.
	if !c.initialized {
		c.initialized = true
		c.refill(rng)
	}

	// Refill after every sound has been used.
	if len(c.remaining) == 0 {
		c.refill(rng)
	}

	if len(c.remaining) == 0 {
		return EnvironmentalSound{}, false
	}

	// Remove the selected sound from the pool.
	last := len(c.remaining) - 1
	sound := c.remaining[last]
	c.remaining = c.remaining[:last]

	return sound, true
}

// refill rebuilds and shuffles the environmental sound pool.
func (c *EnvironmentalSoundCycle) refill(rng *rand.Rand) {
	c.remaining = c.remaining[:0]
	c.remaining = append(c.remaining, EnvironmentalSounds...)

	rng.Shuffle(len(c.remaining), func(i, j int) {
		c.remaining[i], c.remaining[j] =
			c.remaining[j], c.remaining[i]
	})
}

package game

import "math/rand"

// AuditoryOrigin describes the internal source classification of a sound.
// It is never directly presented to the player.
type AuditoryOrigin int

const (
	AuditoryOriginUnknown AuditoryOrigin = iota
	AuditoryOriginWorld
	AuditoryOriginUncertain
	AuditoryOriginPsychological
)

// AuditoryEvent describes an auditory disturbance presented to the player.
type AuditoryEvent struct {
	ID        string
	Message   string
	MinTier   SanityTier
	Distorted bool
	Origin    AuditoryOrigin
}

// AuditoryEventCycle selects events without replacement until its
// available event pool has been exhausted.
type AuditoryEventCycle struct {
	tier        SanityTier
	initialized bool
	remaining   []AuditoryEvent
}

// auditoryEvents contains the disturbances currently available.
var auditoryEvents = []AuditoryEvent{
	{
		ID:      "distant_footsteps",
		Message: "A few faint footsteps echo somewhere in the distance.",
		MinTier: SanityUneasy,
		Origin:  AuditoryOriginUncertain,
	},
	{
		ID:      "faint_voice",
		Message: "A soft, indistinct voice drifts through the darkness.",
		MinTier: SanityUneasy,
		Origin:  AuditoryOriginUncertain,
	},
	{
		ID:      "stone_scraping",
		Message: "Something scrapes against stone somewhere nearby.",
		MinTier: SanityDisturbed,
		Origin:  AuditoryOriginUncertain,
	},
	{
		ID:      "receding_footsteps",
		Message: "Slow footsteps fade into the distance.",
		MinTier: SanityDisturbed,
		Origin:  AuditoryOriginUncertain,
	},
	{
		ID:      "distant_knocking",
		Message: "Three faint knocks echo somewhere beyond your view.",
		MinTier: SanityDisturbed,
		Origin:  AuditoryOriginUncertain,
	},
	{
		ID:        "following_footsteps",
		Message:   "You hear footsteps keeping pace with yours. Then they stop.",
		MinTier:   SanityUnstable,
		Distorted: true,
		Origin:    AuditoryOriginUncertain,
	},
	{
		ID:        "voice_behind",
		Message:   "A voice seems to whisper just behind you. When you turn, nothing is there.",
		MinTier:   SanityUnstable,
		Distorted: true,
		Origin:    AuditoryOriginUncertain,
	},
	{
		ID:        "scraping_nearby",
		Message:   "A scraping sound moves closer, then abruptly stops.",
		MinTier:   SanityCritical,
		Distorted: true,
		Origin:    AuditoryOriginUncertain,
	},
	{
		ID:        "impossible_footsteps",
		Message:   "You hear footsteps that sound exactly like your own, though you haven't moved.",
		MinTier:   SanityBroken,
		Distorted: true,
		Origin:    AuditoryOriginPsychological,
	},
	{
		ID:        "whispering",
		Message:   "Several voices whisper at once. None of them seem to be speaking to each other.",
		MinTier:   SanityBroken,
		Distorted: true,
		Origin:    AuditoryOriginPsychological,
	},
}

func NewAuditoryEventCycle() *AuditoryEventCycle {
	return &AuditoryEventCycle{}
}

// Next returns the next shuffled event available at the given sanity tier.
func (c *AuditoryEventCycle) Next(
	tier SanityTier,
	rng *rand.Rand,
) (AuditoryEvent, bool) {
	if c == nil || rng == nil || tier <= SanityStable {
		return AuditoryEvent{}, false
	}

	// A change in sanity tier changes the eligible event pool.
	if !c.initialized || c.tier != tier {
		c.tier = tier
		c.initialized = true
		c.refill(tier, rng)
	}

	// Refill after every eligible event has been used.
	if len(c.remaining) == 0 {
		c.refill(tier, rng)
	}

	if len(c.remaining) == 0 {
		return AuditoryEvent{}, false
	}

	// Remove the selected event from the pool.
	last := len(c.remaining) - 1
	event := c.remaining[last]
	c.remaining = c.remaining[:last]

	return event, true
}

// refill rebuilds and shuffles the eligible event pool.
func (c *AuditoryEventCycle) refill(
	tier SanityTier,
	rng *rand.Rand,
) {
	c.remaining = c.remaining[:0]

	for _, event := range auditoryEvents {
		if tier >= event.MinTier {
			c.remaining = append(c.remaining, event)
		}
	}

	rng.Shuffle(len(c.remaining), func(i, j int) {
		c.remaining[i], c.remaining[j] =
			c.remaining[j], c.remaining[i]
	})
}

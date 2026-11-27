package game

const SanityMinutesPerPoint = 10

// SanityTier represents the player's current psychological state.
type SanityTier int

const (
	SanityStable SanityTier = iota
	SanityUneasy
	SanityDisturbed
	SanityUnstable
	SanityCritical
	SanityBroken
)

// SanityTierFor returns the psychological tier associated with a sanity value.
func SanityTierFor(sanity int) SanityTier {
	switch {
	case sanity >= 76:
		return SanityStable
	case sanity >= 51:
		return SanityUneasy
	case sanity >= 26:
		return SanityDisturbed
	case sanity >= 16:
		return SanityUnstable
	case sanity >= 1:
		return SanityCritical
	default:
		return SanityBroken
	}
}

// (p *Player) SanityTier returns the player's current psychological tier.
func (p *Player) SanityTier() SanityTier {
	if p == nil {
		return SanityBroken
	}

	return SanityTierFor(p.Stats.Sanity)
}

// AdvanceSanityTime advances sanity deterioration by the supplied
// number of in-game minutes. It returns the amount of sanity lost.
func (p *Player) AdvanceSanityTime(minutes int) int {
	if p == nil || minutes <= 0 || p.Stats.Sanity <= 0 {
		return 0
	}

	p.SanityDrainProgress += minutes

	sanityLost := 0

	for p.SanityDrainProgress >= SanityMinutesPerPoint &&
		p.Stats.Sanity > 0 {
		p.SanityDrainProgress -= SanityMinutesPerPoint
		p.Stats.Sanity--
		sanityLost++
	}

	if p.Stats.Sanity <= 0 {
		p.Stats.Sanity = 0
		p.SanityDrainProgress = 0
	}

	return sanityLost
}

package ui

func (m *Model) advanceTime(minutes int) {
	if minutes <= 0 {
		return
	}

	m.elapsedMinutes += minutes

	if m.player == nil {
		return
	}

	if m.player.AdvanceFlashlightTime(minutes) {
		m.updateVisibility()
		m.messages = append(m.messages,
			"The flashlight flickers once, then goes dark.",
		)
	}

	// Advance passive sanity deterioration.
	m.player.AdvanceSanityTime(minutes)

	// Check whether an auditory disturbance opportunity is available.
	if m.auditoryScheduler != nil &&
		m.auditoryRNG != nil &&
		m.auditoryCycle != nil {

		tier := m.player.SanityTier()

		if m.auditoryScheduler.Advance(minutes, tier) {
			if event, ok := m.auditoryCycle.Next(tier, m.auditoryRNG); ok {
				m.messages = append(m.messages, event.Message)

				if m.audioManager != nil {
					m.audioManager.PlayPsychological(event.ID)
				}
			}
		}
	}

	// Check whether a genuine environmental sound opportunity is available.
	if m.environmentalScheduler != nil &&
		m.environmentalRNG != nil &&
		m.environmentalCycle != nil {

		if m.environmentalScheduler.Advance(minutes, m.environmentalRNG) {
			if sound, ok := m.environmentalCycle.Next(m.environmentalRNG); ok {
				if position, valid := m.randomEnvironmentalSoundPosition(sound.Volume); valid {
					worldSound := sound.WorldSoundAt(position)

					if m.emitWorldSound(worldSound) && m.audioManager != nil {
						dx := position.X - m.player.Position.X
						dy := position.Y - m.player.Position.Y
						distance := absInt(dx) + absInt(dy)

						m.audioManager.PlayEnvironment(sound.ID, distance, dx)
					}
				}
			}
		}
	}
}

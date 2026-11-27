package game

const FlashlightMinutesPerBattery = 12

// AdvanceFlashlightTime advances battery consumption by the supplied
// number of in-game minutes. It returns true if the flashlight shuts off.
func (p *Player) AdvanceFlashlightTime(minutes int) bool {
	if p == nil || minutes <= 0 || !p.FlashlightOn {
		return false
	}

	if p.FlashlightBattery <= 0 {
		p.FlashlightBattery = 0
		p.FlashlightOn = false
		p.FlashlightDrainProgress = 0
		return true
	}

	p.FlashlightDrainProgress += minutes

	for p.FlashlightDrainProgress >= FlashlightMinutesPerBattery &&
		p.FlashlightBattery > 0 {
		p.FlashlightDrainProgress -= FlashlightMinutesPerBattery
		p.FlashlightBattery--
	}

	if p.FlashlightBattery <= 0 {
		p.FlashlightBattery = 0
		p.FlashlightOn = false
		p.FlashlightDrainProgress = 0
		return true
	}

	return false
}

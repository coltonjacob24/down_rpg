package audio

import "encoding/binary"

// applyPan applies stereo panning to interleaved PCM16 audio.
//
// pan:
//
//	-1 = full left
//	 0 = center
//	+1 = full right
func applyPan(pcm []byte, pan float64) {
	pan = clamp(pan, -1, 1)

	leftGain := 1.0
	rightGain := 1.0

	if pan > 0 {
		leftGain = 1 - pan
	} else {
		rightGain = 1 + pan
	}

	for i := 0; i+3 < len(pcm); i += 4 {
		left := int16(binary.LittleEndian.Uint16(pcm[i : i+2]))
		right := int16(binary.LittleEndian.Uint16(pcm[i+2 : i+4]))

		l := clamp(float64(left)*leftGain, -32768, 32767)
		r := clamp(float64(right)*rightGain, -32768, 32767)

		binary.LittleEndian.PutUint16(
			pcm[i:i+2],
			uint16(int16(l)),
		)

		binary.LittleEndian.PutUint16(
			pcm[i+2:i+4],
			uint16(int16(r)),
		)
	}
}

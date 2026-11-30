import math
import random
import struct
import wave

SAMPLE_RATE = 44100
DURATION = 5.0
OUTPUT = "assets/audio/effects/environment/distant_rumble.wav"

random.seed()

total = int(SAMPLE_RATE * DURATION)
samples = []

# Layer several low-frequency tones.
frequencies = [
    random.uniform(32, 45),
    random.uniform(48, 65),
    random.uniform(70, 90),
]

phases = [random.uniform(0, math.tau) for _ in frequencies]

for i in range(total):
    t = i / SAMPLE_RATE

    # Slowly swell and fade the rumble.
    swell = math.sin(math.pi * t / DURATION) ** 1.5

    value = 0.0

    for frequency, phase in zip(frequencies, phases):
        modulation = 1.0 + 0.025 * math.sin(2 * math.pi * 0.18 * t)
        value += math.sin(
            2 * math.pi * frequency * modulation * t + phase
        )

    # Add restrained low-frequency noise for a rough cavern texture.
    noise = random.uniform(-1, 1) * 0.10

    value = (value / len(frequencies) + noise) * swell * 0.65

    value = max(-1.0, min(1.0, value))
    samples.append(int(value * 32767))

with wave.open(OUTPUT, "wb") as wav:
    wav.setnchannels(1)
    wav.setsampwidth(2)
    wav.setframerate(SAMPLE_RATE)
    wav.writeframes(
        b"".join(struct.pack("<h", sample) for sample in samples)
    )

print(f"Created {OUTPUT}")

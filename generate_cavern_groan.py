import math
import random
import struct
import wave

SAMPLE_RATE = 44100
DURATION = 5.0
OUTPUT = "assets/audio/effects/environment/cavern_groan.wav"

random.seed()

total = int(SAMPLE_RATE * DURATION)
samples = []

# Deep resonant frequencies.
base_frequency = random.uniform(38, 52)
phase = random.uniform(0, math.tau)

for i in range(total):
    t = i / SAMPLE_RATE

    # Slow rise and fall.
    swell = math.sin(math.pi * t / DURATION) ** 1.2

    # Slowly shifting pitch creates a groaning quality.
    pitch = base_frequency + 5 * math.sin(2 * math.pi * 0.22 * t)

    fundamental = math.sin(2 * math.pi * pitch * t + phase)
    harmonic = math.sin(2 * math.pi * pitch * 2.03 * t) * 0.35
    overtone = math.sin(2 * math.pi * pitch * 3.1 * t) * 0.12

    # Subtle roughness and cavernous texture.
    texture = random.uniform(-1, 1) * 0.045

    value = (fundamental + harmonic + overtone + texture) * swell * 0.55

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

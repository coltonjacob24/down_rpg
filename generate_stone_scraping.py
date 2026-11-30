import math
import random
import struct
import wave

SAMPLE_RATE = 44100
DURATION = 3.5
OUTPUT = "assets/audio/effects/environment/stone_scraping.wav"

random.seed()

total = int(SAMPLE_RATE * DURATION)
samples = []

# Several irregular grinding bursts.
bursts = []

for _ in range(7):
    start = random.uniform(0.0, 2.8)
    duration = random.uniform(0.12, 0.45)
    strength = random.uniform(0.3, 0.8)
    frequency = random.uniform(45, 110)
    bursts.append((start, duration, strength, frequency))

for i in range(total):
    t = i / SAMPLE_RATE
    value = 0.0

    for start, duration, strength, frequency in bursts:
        elapsed = t - start

        if 0 <= elapsed < duration:
            fade = math.sin(math.pi * elapsed / duration)
            grit = random.uniform(-1, 1)
            grind = math.sin(2 * math.pi * frequency * elapsed)

            value += strength * fade * (0.65 * grit + 0.35 * grind)

    # Add a faint continuous friction layer.
    value += random.uniform(-1, 1) * 0.025

    value *= 0.65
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

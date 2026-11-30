import math
import random
import struct
import wave

SAMPLE_RATE = 44100
DURATION = 2.5
OUTPUT = "assets/audio/effects/environment/shifting_stones.wav"

random.seed()

samples = []
total = int(SAMPLE_RATE * DURATION)

# Generate several irregular stone impacts and gravel movements.
events = []

for _ in range(18):
    start = random.uniform(0.0, 2.2)
    frequency = random.uniform(90, 850)
    amplitude = random.uniform(0.15, 0.65)
    decay = random.uniform(0.025, 0.16)
    events.append((start, frequency, amplitude, decay))

for i in range(total):
    t = i / SAMPLE_RATE
    value = 0.0

    for start, frequency, amplitude, decay in events:
        elapsed = t - start

        if 0 <= elapsed < decay:
            envelope = math.exp(-elapsed * 22)
            tone = math.sin(2 * math.pi * frequency * elapsed)
            noise = random.uniform(-1, 1) * 0.35

            value += amplitude * envelope * (tone + noise)

    # Add subtle rolling gravel texture.
    texture = random.uniform(-1, 1) * 0.035
    value += texture

    # Keep the signal within the valid audio range.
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

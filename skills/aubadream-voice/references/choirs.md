# Ranges, dynamics, harmonies and choirs

## Keys that fit the voice

Indicative ranges, cautious choral writing and the comfortable middle
(musictheoryprint.com/charts/voice-types-vocal-range-chart,
armonai.app/en/lessons/vocal-ranges):

| Voice | Preset | Choir range | Sit mostly in |
|---|---|---|---|
| soprano | `soprano` | C4-G5 | G4-E5 |
| alto | `female` | G3-D5 | A3-C5 |
| tenor | `male` | C3-G4 | E3-E4 |
| bass | `bass` | F2-D4 | A2-A3 |
| child | `child` | about C4-E5 | D4-C5 |

The engine stays within a few cents of the note from C2 to C6, but pitch
changes loudness: measured, a sustained vowel rose about 10 dB from the
bottom of a range to its middle, and from about C4 up most voices peak at
the limiter (`.750`). Transpose (`transpose`, semitones) to bring a melody
into the sweet part.

## Dynamics

| Wanted | Do |
|---|---|
| soft | `pressure` 5-6, `tension` .4, `breathiness` .3 |
| medium | defaults (9) or `pressure` 7 |
| belted | `pressure` 12-14, `tension` .7, `twang` .6 (timbre changes; level hardly, past the limiter) |
| keep headroom | `gain` -3 to -6; a positive gain can clip and warns |

One take has one dynamic: cut the song at the rests, sing each section with
its voice and the same `bpm`, and lay them end to end at their beats.

## Harmonies and choir

Each singer is a take; all start on the same clock, so vowels land
together. The engine is deterministic: a doubled take is only louder. Vary
each singer: detune (`transpose`, .05-.1 st), start (`t0`, 10-20 ms),
vibrato rate and depth, body `scale`. This snippet wrote a 7 s, twelve-voice
"ave" with no warnings:

```python
import numpy as np
from scipy.io import wavfile
import aubadream as ad

SR, LYRIC, BEATS = 48000, ["a-", "ve", "a-", "ve"], [2, 2, 2, 4]
PARTS = {"soprano": ("soprano", ["C5", "D5", "B4", "C5"], -.5), "alto": ("female", ["G4", "A4", "G4", "G4"], -.15),
         "tenor": ("male", ["E4", "F4", "D4", "E4"], .2), "bass": ("bass", ["C3", "F3", "G2", "C3"], .5)}
SINGERS = [(0, .300, 5.6, 35, 1), (.08, .318, 5.1, 45, .97), (-.07, .286, 6.2, 25, 1.03)]  # detune, t0, Hz, cents, size
scale = {v.name: v.scale for v in ad.voices()}
bus = np.zeros((SR * 8, 2))  # long enough for the song
for part, (preset, notes, pan) in PARTS.items():
    for i, (detune, t0, hz, cents, size) in enumerate(SINGERS):
        who = ad.Voice(f"{part}{i}", extends=preset, scale=round(scale[preset] * size, 3),
                       vibrato_rate=hz, vibrato_depth=cents, pressure=7)
        take = ad.sing([ad.Note(n, b, s) for n, b, s in zip(notes, BEATS, LYRIC)], f"takes/{part}{i}",
                       bpm=96, voice=who.name, voices=[who], t0=t0, transpose=detune)
        assert not take.warnings, take.warnings
        x = wavfile.read(take.path)[1][: len(bus)] / 32768
        side = np.clip(pan + .15 * (i - 1), -1, 1)
        bus[: len(x)] += np.outer(x / np.sqrt(np.mean(x * x)), [np.cos((side + 1) * np.pi / 4), np.sin((side + 1) * np.pi / 4)])
end = np.flatnonzero(np.abs(bus).max(axis=1) > 1e-6)[-1] + SR // 4
bus = bus[:end] * 10 ** (-1.5 / 20) / np.abs(bus).max()
wavfile.write("choir.wav", SR, np.round(bus * 32767).astype(np.int16))
```

Balance by weighting a part's `x` (melody up 2-3 dB). Harmony notes: thirds
and sixths under a melody, roots in the bass; for composing them, load
`aubadream-music`. Words in a choir: every part sings the same syllables on
the same beats.

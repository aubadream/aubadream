# Rhythm and groove

Positions are beats from the bar's start (0 to 3.75 in 4/4). At 144 BPM:
a beat is 10 frames (417 ms), an eighth `.5` is 5 frames, a sixteenth
`.25` is 2.5 frames, a triplet eighth `1/3`.

## Drum patterns (GM names)

| Feel | `bass_drum_1` | `acoustic_snare` (or `hand_clap`) | `closed_hi_hat` (`ride_cymbal_1`) |
|---|---|---|---|
| backbeat (pop, rock) | 0, 2, 2.5 | 1, 3 | every .5 |
| four on the floor (dance) | 0, 1, 2, 3 | 1, 3 | .5, 1.5, 2.5, 3.5 (open) |
| half-time (big, calm at 144) | 0, 1.5 | 2 | every .5 |
| half-time, trap-like | 0, .75, 2.75 | 2 | every .25, a run of `1/6` in bar 4 |
| boom bap (laid back) | 0, 1.75, 2.5 | 1, 3 | every .5, swung |
| break (busy, comic) | 0, .5, 2.5, 2.75 | 1, 1.75, 3, 3.75 (soft: 1.75, 3.75) | every .5 |
| march | 0, 2 | .75 soft, 1, 2.75 soft, 3, 3.5 | none |
| cinematic toms (`low_tom`) | 0 | `low_tom` 0, .75, 1.5, 2, 2.75, 3.5 | none |
| heartbeat (tension) | 0, .35 soft | none | none |
| lounge, brushes | 0, 2 soft | `side_stick` 1, 3 | ride 0, 1, 1.67, 2, 3, 3.67 |
| 3/4 waltz | 0 | 1, 2 soft | every .5 |

No drums is a choice too: tender, wonder and horror cues pulse with the
bass or an arpeggio instead.

## Velocity (the accent map)

| Position | Velocity |
|---|---|
| downbeat | 105-120 |
| backbeat snare | 95-110 |
| other beats | 80-95 |
| offbeat eighths (hats) | 40-60 |
| sixteenths, ghost notes | 25-45 |
| fill | climbs, 60 -> 115 |

## Swing and micro-timing

Swing moves the second eighth later: at ratio r (long:short) it sits at
`r / (1 + r)` of the beat. Straight is .5; triplet feel (2:1) is .667.
Jazz drummers' ratio falls with tempo, from about 3.5:1 slow to 1:1 fast
(Friberg and Sundstrom 2002, https://doi.org/10.1525/mp.2002.19.3.333).
Defaults: straight; lounge or boom bap at 144, .58 to .64.

```python
import numpy as np


def swing(notes, at_half=0.62):
    return [(b - 0.5 + at_half if abs(b % 1 - 0.5) < 1e-6 else b, d, p, v) for b, d, p, v in notes]


def human(notes, seed, loose=0.012, spread=5, meter=4):
    """Jitter in beats (.012 is 5 ms at 144) and velocity; downbeats stay."""
    rng = np.random.default_rng(seed)
    out = []
    for b, d, p, v in notes:
        late = 0.0 if b % meter == 0 else float(np.clip(rng.normal(0, loose), -2 * loose, 2 * loose))
        out.append((b + late, d, p, int(np.clip(v + rng.integers(-spread, spread + 1), 1, 127))))
    return out


hats = [(k / 2, .25, "closed_hi_hat", 80 if k % 2 == 0 else 48) for k in range(8)]
print(human(swing(hats), seed=1))
```

`studio.produce` already loosens every note off the downbeats (about 4 ms,
8 at most) and every velocity (+-4): `human` is for a mix of your own.

Use it on the audio copy; keep the written score clean for checks and
MIDI. Never loosen a hit that lands on a picture event.

## Groove beyond drums

- Bass: root on 0, then leave room for the kick or join it; one pickup
  before the next bar (3.5).
- Harmony: not block chords every bar. Options: offbeat stabs (.5, 1.5,
  2.5, 3.5), arpeggio in eighths, a rhythm like 0, .75, 1.5 (3+3+2), a
  pad held under a moving part.
- One part syncopates; the others hold the grid.
- Fills: the last beat or two of bar 2, 4, 8 and before every new
  section; or the opposite, a full beat of silence.

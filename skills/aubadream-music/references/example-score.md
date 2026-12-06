# Worked example 1: a 10 second cue, the score

An upbeat intro in D major, 144 BPM, 6 bars of 4: exactly 240 frames,
480000 samples. Render and checks: [example-mix.md](example-mix.md).
Copy its method; write your own notes.

## Plan first

| Bar | Frames | Chord (Roman) | Bass | Does | Picture hit |
|---|---|---|---|---|---|
| 1 | 0-39 | D (I) | D2 | motif | 0: starts |
| 2 | 40-79 | Bm7 (vi) | B1 | motif again, lower | |
| 3 | 80-119 | Gmaj7 (IV) | G2 | answer, stepwise down | 80: whoosh |
| 4 | 120-159 | Asus4 -> A (V) | A1 | half close, pickup | |
| 5 | 160-199 | Em7 -> A7 (ii V) | E2, A1 | climb, fill, riser | |
| 6 | 200-239 | Dadd9 (I) | D2 | final hit, ring, fade | 200: impact |

## The data

```python
# sound/cue.py: the score, then the call (example-mix.md)
BARS, METER = 6, 4
BEATS = BARS * METER


def b(bar, beat=0.0):
    """The beat at which bar (from 1) starts, plus beat."""
    return (bar - 1) * METER + beat


def part(bars):
    """{bar: [(beat in bar, beats, pitch, velocity)]} -> one list."""
    return [(b(i, x), d, p, v) for i, notes in bars.items() for x, d, p, v in notes]


TUNE = {
    1: [(0, .75, "F#5", 100), (.75, .75, "A5", 86), (1.5, .5, "B5", 94), (2, 1.5, "A5", 96)],
    2: [(0, .75, "D5", 94), (.75, .75, "F#5", 80), (1.5, .5, "A5", 90), (2, 1.5, "F#5", 86)],
    3: [(0, .5, "G5", 98), (.5, .5, "F#5", 76), (1, .5, "E5", 84), (1.5, 1, "D5", 90),
        (3, .5, "E5", 78), (3.5, .5, "F#5", 90)],
    4: [(0, 2, "E5", 96), (2.5, .5, "C#5", 72), (3, .5, "D5", 82), (3.5, .5, "E5", 92)],
    5: [(0, .75, "G5", 100), (.75, .75, "B5", 92), (1.5, .5, "D6", 106), (2, 1, "C#6", 100),
        (3, .5, "A5", 90), (3.5, .5, "C#6", 110)],
    6: [(0, 2.5, "D6", 118)],
}

BASS = {i: [(0, 1.5, root, 102), (1.5, .5, root, 70), (2.5, 1, fifth, 84), (3.5, .5, lead, 76)]
        for i, (root, fifth, lead) in enumerate(
            (("D2", "A2", "C#2"), ("B1", "F#2", "A2"), ("G2", "D2", "G2"), ("A1", "E2", "C#2")), 1)}
BASS[5] = [(0, .75, "E2", 100), (.75, .75, "E2", 80), (1.5, .5, "E2", 88), (2, .5, "A1", 84),
           (2.5, .5, "A1", 92), (3, .5, "A1", 100), (3.5, .5, "A1", 112)]
BASS[6] = [(0, 3, "D2", 120)]

CHORDS = ((1, 0, 4, "F#3 A3 D4", 62), (2, 0, 4, "F#3 A3 B3 D4", 60), (3, 0, 4, "F#3 B3 D4", 66),
          (4, 0, 2, "E3 A3 D4", 64), (4, 2, 2, "E3 A3 C#4", 60), (5, 0, 2, "G3 B3 D4 E4", 72),
          (5, 2, 2, "G3 A3 C#4 E4", 80), (6, 0, 3, "F#3 A3 D4 E4", 90))
PAD = [(b(i, x), d, p, v) for i, x, d, chord, v in CHORDS for p in chord.split()]

HATS = (82, 44, 64, 46, 76, 44, 66, 52)
DRUMS = []
for i in range(1, 5):  # half-time: snare on the third beat
    DRUMS += [(b(i, x), .25, "bass_drum_1", v) for x, v in ((0, 112), (1.5, 70), (3.25, 62))[:2 + (i % 2 == 0)]]
    DRUMS += [(b(i, 2), .25, "acoustic_snare", 100)]
    DRUMS += [(b(i, k / 2), .25, "closed_hi_hat", v) for k, v in enumerate(HATS) if not (i == 4 and k == 7)]
DRUMS += [(b(4, 3.5), .5, "open_hi_hat", 76)]
DRUMS += [(b(5, x), .25, "bass_drum_1", 96 + 6 * x) for x in (0, 1, 2, 3)]
DRUMS += [(b(5, x), .25, "acoustic_snare", v) for x, v in
          ((1, 70), (2, 62), (2.5, 72), (3, 82), (3.25, 90), (3.5, 100), (3.75, 112))]
DRUMS += [(b(5, k / 2), .25, "closed_hi_hat", v) for k, v in enumerate(HATS[:4])]
DRUMS += [(b(6), .25, "bass_drum_1", 127), (b(6), 2, "crash_cymbal_1", 104)]

SONG = {"melody": part(TUNE), "pad": PAD, "bass": part(BASS), "drums": DRUMS}
HITS = [(80, "whoosh"), (200, "impact")]  # frames; in a film, from events.json
```

## Why these choices

- The motif is dotted eighth, dotted eighth, eighth (0, .75, 1.5): a
  rhythm one can clap. Bar 2 keeps the rhythm and sits lower; bar 3
  answers with steps; bar 5 brings it back higher and touches D6; bar 6
  lands on D6, the tonic, and holds.
- Pad voices move by step or stay (F#3 and D4 held through bars 1-3); all
  stay under the tune; the seconds (A3-B3, D4-E4) sit above the low limit.
- Bass: root on the downbeat, a pickup on 3.5 into the next root.
- Drums: a groove in bars 1-4, a build in 5, one hit in 6.
- The ending is written: V7 to I, longest note, no new drums after the
  downbeat, then the fade.

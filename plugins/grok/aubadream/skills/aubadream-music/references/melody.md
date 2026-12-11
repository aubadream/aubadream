# Melody

A cue is remembered by one small idea treated several ways, not by many
notes.

## Build it in this order

1. **Rhythm first.** A motif of 3 to 6 notes in one bar, with one long
   note and one rest. Clap it in numbers: onsets `0, .75, 1.5, 2`.
2. **Contour.** Pick a shape: arch (up then down), a leap up then steps
   down, a fall then a climb, one note repeated then a leap.
3. **Pitches.** Chord tones on beats 1 and 3 and on long notes; other
   scale notes between, reached and left by step.
4. **Treat it** (table below) over 2 or 4 bars.
5. **One climax**: the highest, usually longest or loudest note, once,
   about two thirds to three quarters through.

| Treatment | Do | In D, from F#5 A5 B5 A5 |
|---|---|---|
| repeat | the same, exactly (once only) | F#5 A5 B5 A5 |
| sequence | same rhythm, each note moved by the same scale steps | D5 F#5 G5 F#5 (two down) |
| new ending | same start, other last notes | F#5 A5 B5 D6 |
| answer | same rhythm, opposite direction | A5 F#5 E5 F#5 |
| fragment | only its first two notes, repeated faster | F#5 A5, F#5 A5 |
| augment | each length doubled, for the ending | F#5 A5 held |
| rise | the whole motif up for the lift | A5 C#6 D6 C#6 |

## Phrase shapes

| Bars | Call (question) | Answer |
|---|---|---|
| 1 + 1 | motif, ends off the tonic | motif, new ending on a chord tone |
| 2 + 2 | motif, motif sequenced; ends on 2, 5 or 7 of the key | motif, then steps down to 1 or 3 |
| 4 + 4 | as 2 + 2, over a half cadence (ends on V) | same start, climax, full cadence (V I) |
| 2 + 2 + 4 | idea, idea sequenced | fragments rising, climax, cadence |

## Scale degrees (their pull)

| 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|
| home | asks | warm, stable | leans down to 3 | open, stable | longing | pulls up to 1 |

## Rules that keep it singable

- Range: an octave to a twelfth (12-19 semitones) for the whole cue.
  Register: C4-C6 for a lead; above the pad, never inside it.
- Mostly steps and thirds. After a leap of a sixth or more, turn back by
  step.
- A rest at least every 2 bars: a line that never breathes is a drone.
- No more than 3 equal note lengths in a row, unless it is a machine.
- Long notes land on beat 1 or 3; syncopate by starting a note half a
  beat early (3.5 into the next bar).
- Velocity follows the shape: stronger on the beat and the climb, weaker
  on passing notes, 15-30 points of spread.
- Under a voice or dialogue: no melody, or long notes in the gaps.

```python
from aubadream.audio.synth import midi


def ladder(tonic, scale=(0, 2, 4, 5, 7, 9, 11)):
    return [midi(tonic + "0") + 12 * o + s for o in range(9) for s in scale]


def sequence(motif, steps, tonic, scale=(0, 2, 4, 5, 7, 9, 11), shift=4.0):
    """motif [(beat, beats, pitch, velocity)] moved by scale steps and in time."""
    rungs = ladder(tonic, scale)
    return [(b + shift, d, rungs[rungs.index(midi(p)) + steps], v) for b, d, p, v in motif]


motif = [(0, .75, "F#5", 100), (.75, .75, "A5", 86), (1.5, .5, "B5", 94), (2, 1.5, "A5", 96)]
print(sequence(motif, -2, "D"))
```

It returns MIDI numbers (every kit function accepts them), and raises on a
note outside the scale. After a sequence, look at each beat 1 and 3
against that bar's chord and nudge the clashes to chord tones.

## Check it

Piano roll ([pictures.md](pictures.md)): can you see the motif return?
Is there one highest point? Are there gaps? Then `check` and `margin`
([score-checks.md](score-checks.md), [verify.md](verify.md)).

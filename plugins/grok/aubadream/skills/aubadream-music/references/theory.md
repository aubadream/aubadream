# Theory from zero: notes, scales, keys, chords

## Notes and intervals

Twelve notes repeat every octave: `C C#/Db D D#/Eb E F F#/Gb G G#/Ab A
A#/Bb B`. MIDI numbers count semitones: C4 = 60 (middle C), A4 = 69 =
440 Hz, an octave = 12. `hz = 440 * 2 ** ((midi - 69) / 12)`.

| Semitones | Interval | Sound |
|---|---|---|
| 0 / 12 | unison / octave | same note, size |
| 1 / 2 | minor / major second | clash / step |
| 3 / 4 | minor / major third | dark / bright; harmony's main colour |
| 5 | perfect fourth | open, suspended |
| 6 | tritone | tension that wants to move |
| 7 | perfect fifth | hollow, strong |
| 8 / 9 | minor / major sixth | yearning / warm |
| 10 / 11 | minor / major seventh | bluesy / sweet ache |

## Scales (semitones from the tonic; shown on C)

| Scale | Semitones | On C | Colour |
|---|---|---|---|
| major (Ionian) | 0 2 4 5 7 9 11 | C D E F G A B | bright, settled |
| natural minor (Aeolian) | 0 2 3 5 7 8 10 | C D Eb F G Ab Bb | sad, serious |
| harmonic minor | 0 2 3 5 7 8 11 | C D Eb F G Ab B | dramatic, old world |
| Dorian | 0 2 3 5 7 9 10 | C D Eb F G A Bb | cool, hopeful minor |
| Phrygian | 0 1 3 5 7 8 10 | C Db Eb F G Ab Bb | menace, Spain |
| Lydian | 0 2 4 6 7 9 11 | C D E F# G A B | wonder, flight |
| Mixolydian | 0 2 4 5 7 9 10 | C D E F G A Bb | open, folk, rock |
| major pentatonic | 0 2 4 7 9 | C D E G A | no wrong note, folk, child |
| minor pentatonic | 0 3 5 7 10 | C Eb F G Bb | blues, groove |
| whole tone | 0 2 4 6 8 10 | C D E F# G# A# | dream, no home |

## Chords of each major key

| Key | I | ii | iii | IV | V | vi | vii (dim) |
|---|---|---|---|---|---|---|---|
| C | C | Dm | Em | F | G | Am | Bdim |
| G | G | Am | Bm | C | D | Em | F#dim |
| D | D | Em | F#m | G | A | Bm | C#dim |
| A | A | Bm | C#m | D | E | F#m | G#dim |
| E | E | F#m | G#m | A | B | C#m | D#dim |
| F | F | Gm | Am | Bb | C | Dm | Edim |
| Bb | Bb | Cm | Dm | Eb | F | Gm | Adim |
| Eb | Eb | Fm | Gm | Ab | Bb | Cm | Ddim |

## Chords of each minor key (V major comes from harmonic minor)

| Key | i | ii (dim) | III | iv | v / V | VI | VII |
|---|---|---|---|---|---|---|---|
| Am | Am | Bdim | C | Dm | Em / E | F | G |
| Em | Em | F#dim | G | Am | Bm / B | C | D |
| Bm | Bm | C#dim | D | Em | F#m / F# | G | A |
| F#m | F#m | G#dim | A | Bm | C#m / C# | D | E |
| Dm | Dm | Edim | F | Gm | Am / A | Bb | C |
| Gm | Gm | Adim | Bb | Cm | Dm / D | Eb | F |
| Cm | Cm | Ddim | Eb | Fm | Gm / G | Ab | Bb |

Capitals are major chords, small letters minor; `b` before a numeral is
a chord borrowed a semitone down (bVII in C is Bb).

## Chord formulas

| Symbol | Semitones | On C | Feel |
|---|---|---|---|
| (major) | 0 4 7 | C E G | plain, bright |
| m | 0 3 7 | C Eb G | plain, dark |
| dim | 0 3 6 | C Eb Gb | alarm |
| aug | 0 4 8 | C E G# | strange lift |
| sus2 / sus4 | 0 2 7 / 0 5 7 | C D G / C F G | waiting |
| add9 | 0 4 7 14 | C E G D | shine |
| 6/9 | 0 4 7 9 14 | C E G A D | warm ending |
| maj7 | 0 4 7 11 | C E G B | tender |
| 7 | 0 4 7 10 | C E G Bb | wants to resolve down a fifth |
| m7 | 0 3 7 10 | C Eb G Bb | soft, smooth |
| m9 | 0 3 7 10 14 | C Eb G Bb D | deep, lush |
| m7b5 | 0 3 6 10 | C Eb Gb Bb | the ii of a minor key |
| dim7 | 0 3 6 9 | C Eb Gb A | silent-film danger |

```python
from aubadream.audio.synth import midi

NAMES = "C C# D Eb E F F# G Ab A Bb B".split()
KINDS = {"": (0, 4, 7), "m": (0, 3, 7), "dim": (0, 3, 6), "sus2": (0, 2, 7), "sus4": (0, 5, 7),
         "add9": (0, 4, 7, 14), "maj7": (0, 4, 7, 11), "7": (0, 4, 7, 10), "m7": (0, 3, 7, 10),
         "m9": (0, 3, 7, 10, 14), "6/9": (0, 4, 7, 9, 14)}


def name(m):
    return f"{NAMES[m % 12]}{m // 12 - 1}"


def chord(root, kind="", octave=3):
    return [name(midi(f"{root}{octave}") + i) for i in KINDS[kind]]


print(chord("D"), chord("B", "m7"), chord("G", "maj7", 2))
```

`chord` gives root position. Rearranging those names into smooth
voicings: [harmony.md](harmony.md).

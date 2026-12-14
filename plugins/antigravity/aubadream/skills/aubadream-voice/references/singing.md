# Singing

`aubadream-voice sing`. A note: `note` (`C4` is MIDI 60, `F#3`, `Bb2`) or
`pitch` (fractions allowed), `beats`, `lyric`. Rests: `{"rest": true,
"beats": 1}`. Song fields: `voice`, `voices`, `bpm`, `t0` (0.3 s),
`transpose`, `language`, `notes`. 144 BPM is the film's clock: a beat is
10 frames. The take warns of crushed vowels, notes under C2 and lyrics
that read as spelling ([warnings.md](warnings.md)).

## One syllable, one vowel or one held consonant

- A lyric without a vowel holds a consonant: `m` or `mm` hums, `n`, `ŋ`,
  `l`, `v`, `z`, `ʒ` ring, `s`, `ʃ`, `f` hush (no pitch). `_` carries a
  hum to the next pitch. A hum is about 13 dB under an open vowel.
- Hold a note by its `beats` (up to 256): 12 s on one vowel keeps its level.
- Otherwise `lyric` holds exactly one vowel. `aɪ aʊ ɔɪ eɪ oʊ` count as one. `ia`,
  `əʊ`, `ɪə` are two: refused. Glides are consonants: `ja wi mwa ɥi`.
- A final `-` joins the next syllable into one word.
- `_` holds the previous vowel on a new pitch (melisma); it cannot open a
  phrase.

## Where consonants go

The **vowel starts on the beat**; the engine places the onset consonants
before it, stealing from the note before (measured: `m` ran 60 ms before the
beat). That is how singers do it (Sundberg; pubmed.ncbi.nlm.nih.gov/16564674).
So:

- Give consonants to the **next** syllable: "merci" is `mɛʁ-` `si`;
  "forever" is `fə-` `ɹɛ-` `vɚ`.
- Keep codas short. `stɹɛŋkθs` on a 0.42 s note left its vowel 53 ms and
  pushed consonants 0.2 s before the beat. Simplify (`stɹɛŋs`) or give the
  note more beats.
- Allow `t0` for the first onset (0.3 s is enough).
- A diphthong is held on its first vowel and closes at the end: write
  `naɪt` on one long note, nothing special.
- French e muet that is sung gets its own note: "rose" `ʁo-` `zə`.

```json
{"voice": "female", "bpm": 96, "notes": [
  {"note": "C4", "beats": 1, "lyric": "mɛʁ-"}, {"note": "E4", "beats": 1, "lyric": "si"},
  {"note": "G4", "beats": 2, "lyric": "la-"}, {"note": "A4", "beats": 1, "lyric": "_"},
  {"note": "G4", "beats": 1, "lyric": "_", "breath": true},
  {"rest": true, "beats": 1},
  {"note": "A4", "beats": 4, "lyric": "mwa", "bends": [{"at": "start", "length": 0.2, "max": 0.2, "semitones": -2}]}]}
```

## Breathing

A phrase is one breath. `"breath": true` ends it after the note: the sound
dips for about 0.1 s. A `rest` gives real silence. Plan a breath at least
every 4 to 8 beats at moderate tempo, at the ends of lyric lines, never
inside a word.

## Vibrato

Vowels longer than 0.3 s get vibrato: measured about 35 cents each side at
6 Hz by default. Set `folds.vibrato_rate` (3-9 Hz) and `vibrato_depth`
(cents each side): 0 for a straight early-music or childlike tone, 25-40
pop, 50-90 classical (usual classical ranges: 5-7 Hz, about 50-100 cents;
Journal of Voice, S0892-1997(25)00094-3). Short notes stay straight by
themselves.

## Bends (pitch gestures inside a vowel)

`{"at": "start"|"middle"|"end", "length": 0-1 of the vowel, "max": seconds,
"semitones": n}`:

| Gesture | Bend |
|---|---|
| scoop into a note | start, .2, .2 s, -2 |
| turn up in the middle | middle, .4, .4 s, +2 |
| fall off at the end | end, .4, .5 s, -5 |

Use them on one or two notes a phrase.

## Expression

The default singer begins a phrase gently, swells and releases the last
note. Put a rest or breath where you want another swell. A held vowel
starts straight and reaches full vibrato within 440 ms. A softer limiter
leaves room for resonant vowels. The default folds use .38 breathiness
and .08 brightness. Explicit fold settings still win.

`delivery.variation` scales the pressure change up to 1.4. Set it to 0
to restore the previous song delivery, limiter and fold defaults (.15
and .25). The ported engine, rules timing and whispers keep those too.

The song takes the voice's timbre, `pressure` (9 sung), `tension`,
`posture` and `gain`; **not** its `pitch`, `range`, `rate` or intonation. There
is no volume per note: sing a quiet verse and a loud chorus as two takes
with two voices, then join them ([choirs.md](choirs.md)).

`words` holds the sung words (syllables joined by `-` are one entry),
`phonemes` the sounds: check that each vowel's `start` is on its beat
(`t0 + beats before * 60 / bpm`). A sung nasal vowel is listed in
`phonemes` without its tilde; it is sung nasal.

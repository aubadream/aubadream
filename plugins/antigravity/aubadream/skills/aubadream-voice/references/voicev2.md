# Experimental acoustic voice V2

Use only when asked for V2. This standalone command handles both speech
and song. It takes a new JSON format. Check for the binary first.

```bash
aubadream-voicev2 -defaults
aubadream-voicev2 -voice character.json -o line.wav score.json > line.take.json
```

Start the voice file from the output of `-defaults`. An omitted field keeps
its default. Render the same score after changing just a few fields.

Use `air` for the breath behind voiced sounds. Start around .2, then
increase toward .7 for an airy effect. Zero effective air removes this
noise. Emotion and curve offsets can add it back. The separate `inhale`
and consonant sounds still work. `grain` varies pulse timing and level
smoothly. Re-render older scores to hear these changes.

The upper harmonics now carry more of the vowel's colour. Listen to
the default before raising `brightness`. For French ch and English sh
write `ʃ`. Both `s` and `ʃ` taper over the last 44% of the sound, up
to 52 ms. A duration mark includes this release.

| Profile control | Range and use |
|---|---|
| name | character label |
| pitch | 65–410 Hz speech baseline |
| scale | .72–1.45 resonance frequency multiplier, higher for a smaller voice |
| resonance | up to five offsets in semitones, each −3 to 3, lowest resonance first |
| warmth | −1 to 1, weight of the lower harmonics |
| brightness, air, grain | 0–1 each for upper harmonics, breath noise and cycle variation |
| motion | 0–1 for slow pitch, colour and amplitude drift |
| range, pace | 0–2 pitch excursion and .5–2 speech rate |
| vibrato, vibrato_hz | 0–120 cents and 3–9 Hz in song |

## Write the score

```json
{
  "seed": 7,
  "bpm": 100,
  "lines": [
    {"ipa": "ty ɑ̃ˈtɑ̃", "question": true, "emotion": "curious", "pause": 0.35},
    {"ipa": "m{200}a{850}", "emotion": "tender", "pause": 0.3},
    {"notes": [{"ipa": "la", "midi": 60, "beats": 1, "scoop": -1},
               {"ipa": "_", "midi": 64, "beats": 2}]}
  ]
}
```

- Use one IPA phrase or one note list per line. Optional `text` is a label.
  The French inventory includes nasal vowels, `ʁ` and `ɥ`. Use `ˈ` before
  the stressed vowel or syllable, `ː` to lengthen, `{250}` to set a sound
  to 250 ms, a comma for 210 ms or `,{320}` for 320 ms. Spaces and dots
  carry no time. Use `question` for the final rise.
- Pick `neutral`, `curious`, `joy`, `tender`, `sad`, `urgent`, `angry` or
  `awe` for `emotion`. `intensity` is 0–1, default 1. `inhale` at .25 gives
  a light intake before the line. `pause` is silence in seconds after it.
  Mark the important syllable with `ˈ`. Try `angry` for a short, grainy
  attack or `sad` for a longer, fading ending. Cluster timing and emphasis
  change the take length. Read fresh cue times after each render.
- `pace` .5–2 applies to speech. `shift` ±12 semitones and `gain` −40 to
  +12 dB apply to either delivery. For finer direction write a `curve`
  with increasing `at` fractions and offsets in `pitch` (semitones),
  `gain` (dB) and `air`. Example for a soft release
  `[{"at":0},{"at":0.8},{"at":1,"gain":-5,"air":0.2}]`.
- In song, write one vowel per syllable, or hum on m, n or ŋ. Use `_`
  after an open syllable to carry the vowel and vibrato across pitches.
  Repeat the vowel explicitly to restart its envelope. Use `-` with
  just `beats` for a rest. MIDI 60 is middle C. Notes allow fractional
  pitches, `gain` and an initial `scoop` of −6 to 6 semitones. Timing
  includes the consonants. Leave them enough time.
- Check `seconds`, `peak` and the start and end of each entry in `sounds`.
  Listen for confused consonants, nasal vowels and lyrics in the upper
  register. Compare two readings with the same seed. Give the WAV and
  both JSON files to the user.

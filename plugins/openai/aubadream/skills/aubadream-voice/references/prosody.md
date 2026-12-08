# Prosody: pitch, rate, breath and time

## Diction first

A listener hears even syllables and no room before they hear the timbre.
The default timing is already unequal and unhurried; your stresses, marks
and pauses make it a reading: [timing.md](timing.md), mandatory.

## What the planner does by itself

Per breath group, from the voice's `pitch` (the baseline):

| Event | Pitch (at `range` 1, `accent` .14) |
|---|---|
| declination | falls about 10% across the group |
| `ˈ` syllable | about +2 semitones |
| last `ˈ` of the group | about +4 st, then falls to about -3.5 st |
| `"intonation": "question"` | last syllable ends about +5 st |
| `"flat"` | accents only, no final fall |

`range` scales all of it: measured vowel pitch spread 0.8 st at range 0,
2.6 at .5, 5.3 at 1, 10.6 at 2. `accent` (the rise of a stressed syllable)
.05 gave 3.4 st of spread, .35 gave 9.1.

## Rate

At rate 1 the engine articulates about 4.7 to 4.9 syllables a second
(French and English), pauses removed. Read speech averages 7.2 in French and 6.2 in British English with
pauses removed (Pellegrino, Coupé & Marsico 2011,
gwern.net/doc/cs/algorithm/information/2011-pellegrino.pdf).

| Use | `rate` |
|---|---|
| slow, solemn, elderly | .7-.85 |
| narration, instructions, clear | .85-1 |
| conversation | 1-1.15 |
| excited, comic, disclaimer | 1.2-1.45 |

Speech time scales as 1/rate.

## Breath groups and pauses

A breath group runs until a sentence ends, the voice changes, or a pause of
0.3 s or more. Each has its own declination and final contour.

| Break | Write | Heard silence |
|---|---|---|
| light phrase break | `,` | about 0.3 s |
| chosen short pause (stays in the group) | `"pause": 0.2` | 0.2 s |
| sentence | `.` in text, `/` in ipa, `"end": "sentence"` | about 0.7 s |
| beat before a reveal | `"pause": 0.8` to 1.2 | about that + 0.06 s |
| paragraph | `"end": "paragraph"` | about 1.25 s |

The engine's own pauses are unequal and scale with `delivery.pauses`; a
`pause` you write is exact.

Give a breath every 6 to 14 syllables. A pause before the key word, not
after every word. Vary pause lengths: equal gaps sound mechanical.

## Hitting a duration

A one-group take lasts 0.11 s lead + speech + 0.55 s tail; speech runs from
`words[0].start` to `words[-1].end`. `prosody.duration` (seconds) fits a
stretch exactly; items sharing `group` are fitted together, pauses under
0.3 s included:

```json
{"language": "fr-FR", "speech": [
  {"ipa": "bɔ̃ˈʒuʁ a ˈtus", "pause": 0.2, "prosody": {"group": "a", "duration": 2.0}},
  {"ipa": "ʒə maˈpɛl leˈa", "prosody": {"group": "a", "duration": 2.0}}]}
```

A group never spans two sentences: fit each. If fitting needs less than
about .8 or more than about 1.3 of the natural length, rewrite the line.

## Item fields

`ipa` or `text`; `voice`, `language`, `role`; `emphasis`
strong|moderate|none|reduced; `intonation`; `pause`; `mark`; `end`;
`prosody`: `pitch_hz`, `pitch_semitones`, `pitch_offset_hz`, `range`
(times the voice's), `range_hz`, `rate`, `duration`, `volume_db`,
`contour`, `group`, `silent`. `ad.Say` takes them flat, without
`pitch_offset_hz`, `range_hz` and `silent`; its contour is `(at,
semitones)` pairs.

`emphasis: "strong"` makes an item about 25% longer, 2 st higher and 2 dB
louder.

# Voice fields: what each one does

A voice `extends` a preset or one of yours (`male` if unsaid) and sets only
what changes. New names only: presets cannot be redefined. A value out of
range or an unknown field is refused by name. See every resolved value:
`aubadream-voice voices female --cast cast.json`.

"Measured" is on one sentence of a preset voice; timbre words are the
physics' intent, judged by ear.

## anatomy (who it is)

| Field (range) | Effect |
|---|---|
| `female`, `child` (0-1) | blends the calibrated bodies and their articulation |
| `scale` (.65-1.25) | size: bigger is darker (formants fall) |
| `pharynx` (.7-1.3) | longer is darker |
| `tongue_radius` (1.9-2.5), `lip_width` (3.5-5.5) | small shifts of vowel colour |
| `fold_length` (.25-1.4) | match the body: male 1, female .67, child .35, bass 1.25. Measured: .25 on a man: 9 dB quieter and hissier |
| `open_phase` (-.15-.2) | higher is softer |

## folds (timbre and effort)

| Field (range) | Measured effect |
|---|---|
| `pressure` (3-25; 7.2 spoken) | effort: 4 is 5.5 dB quieter, 12 is 5 dB louder; beyond about 12 the limiter flattens it |
| `tension` (0-1) | .9: +3.5 dB, 6 dB more high band, near the limiter (pressed); .1: 4 dB softer |
| `breathiness` (0-1; .5 spoken, .38 sung) | soft folds, strong noise above 4 kHz at .9; a spoken voice's level is held (the vowels' loss, 4.7 dB at .5, 9 at .8, is given back) |
| `brightness` (0-1; 0 spoken, .08 sung) | 1: +3.5 dB, 7 dB more high band, near the limiter; 0: darker (its 1.3 dB given back in speech) |
| `roughness` (0-1) | irregular cycles, pitch unchanged; .9 clearly rough |
| `fry` (0-1) | pulls pitch down toward creak: 110 Hz became 90 at .3, 79 at .5; .9 breaks up |
| `whisper` (bool) | no pitch, noise only, 8-12 dB quieter: add `gain` |
| `drift` (0-100 cents) | slow wobble: 60 is unsteady, aged or frightened |
| `vibrato_depth` (0-200 cents), `vibrato_rate` (3-9 Hz) | each side of the note; also in speech (tremor) |
| `glide` (.01-.5 s) | time to reach a pitch: .01 is mechanical, .12 languid |

## posture (held under every sound)

| Field | Effect |
|---|---|
| `larynx` (-1 to 1 cm) | low is deep and big, high is small and young |
| `twang` (0-1) | ringing, cutting: cartoons, announcers, belting |
| `ventricular` (0-1) | false folds narrowed: strain, growl |
| `nasality` (0-1) | air through the nose on every sound |

Level hardly moves with these four: only the user can judge them.

## delivery (how it talks)

| Field (range) | Effect |
|---|---|
| `pitch` (40-800 Hz; man 124, woman 200, child 250) | baseline. It changes loudness too: a man at 250 Hz hits the limiter; under 90 Hz gets quieter and hissier (very noisy at 40 Hz) |
| `range` (0-3; 1.2) | intonation width; 0 is a monotone, 1 the planner's |
| `accent` (0-.6; .14) | how high stressed syllables jump |
| `rate` (.4-2.5; 1) | speed; 1 is a person's pace |
| `gain` (-40 to 12 dB) | level **after** the engine's limiter: above 0.9 peak the take warns |
| `intonation` | `statement`, `question`, `flat` unless a sentence says otherwise |
| `timing` | `natural` (default) or `rules`: CHIMERA's planner alone, even and tight (robot) |
| `engine` (beside `name`, not in delivery) | `refined` (default): clean source, firm folds in speech, no pops; `ported`: CHIMERA's body, darker and raspier |
| `variation` (0-2; 1) | how unequal syllables, accents, loudness and pauses are |
| `seed` (0-1000000) | another reading of the same script |
| `pauses` (.25-4; 1) | the engine's own silences |
| `vowels` (.5-1.5; .86), `consonants` (.5-2; 1.22) | their lengths over the planner's rules |
| `contrast` (0-1; .15) | stress timing: stressed vowels longer, unstressed ones swallowed |
| `phrase_final` (1-2; 1.05) | the syllable before a comma's pause, lengthened further |
| `spacing` (0-1 s; .08) | room after a word: a drawn-out end, beyond .08 silence ([timing.md](timing.md)) |
| `breath` (0-1; 0) | quiet breaths in when the lungs need one: .35 sits about 37 dB under speech |

Lengths of single sounds are written in the IPA: [timing.md](timing.md).
A narrator to start from: `rate` .9, `breath` .3, then marks on the lines.

`gender`, `age`, `languages` only steer SSML's `<voice>` selection.

## Changing a voice well

1. Start from the nearest preset: male female child bass soprano elder
   breathy whisper pressed creaky toon robot.
2. Change two or three fields, keep `fold_length` and `pitch` plausible for
   the body.
3. Render the same test line each time; compare `peak` and level.
4. Offer the user two or three candidates, named, same line.

## The spoken source, and the old one

A voice that does not say its `breathiness` and `brightness` speaks with .5 and 0
and sings with .38 and .08 in natural refined delivery (see [singing.md](singing.md)). Against one man and one woman reading French the
old spoken ones (.15, .25) were brighter (vowels 8 dB per decade) and far more
periodic: with .5 and 0 the vowels' spectrum is 3 dB rms off the real man's (7
before), the air above 8 kHz within 2 dB of the real voices (`breathiness` .7 is
8 dB over at 8 to 10 kHz: do not). A spoken voice's vowel level is held for any
values: what air and a soft closing cost is given back to the voice (about 5 to 6
dB for .5 and 0), written out or left unsaid, so the same folds are the same
loudness. For the old voice say them: `"folds": {"breathiness": .15, "brightness":
.25}`. The presets `robot`, `pressed`, `creaky`, `toon` and `whisper` keep them.
Compare the two by ear. A question's last
vowel peaks about 7.5 semitones over the sentence's median and a wider `range`
does not raise it; a wider pitch in statements (`range` 1.5, `accent` .18: sd 2.3
semitones, real 2.7) does not shout the questions.

# A voice: aubadream-voice

For an explicit V2 request, use the separate experimental binary and the
voice skill's `references/voicev2.md`. Check availability with
`aubadream-voicev2 -defaults`. Render with
`aubadream-voicev2 -voice character.json -o line.wav score.json` and mix
the WAV into the film. Its JSON belongs to V2. The Python API and the
library's voice profiles still use the engine below.
For V2, render again before syncing the film. Consonant clusters and
emotional emphasis now change speech timing. Use the new take's
`sounds` for cues. Pin a phone with `{150}` for 150 ms. Song beats
keep their timing across emotions.

`aubadream-voice` runs on your machine: a physically modelled human voice
(vocal folds and vocal tract) to a WAV, 48 kHz, with the time of every
word, sound and mark, and the articulator tracks a drawn mouth can follow.
Voices are yours to design. It speaks IPA: text needs a lexicon that holds
its words. Write English `ɹ` and `dʒ` and French `ʁ` plainly (`ˈfɹi`,
`ɪˈmædʒɪn`, `fabʁike`): the engine times them. If it is not installed, tell the user the voice is
unavailable rather than faking one.

## In Python

```python
import aubadream as ad
from pathlib import Path

ad.voices()          # the presets, every value: male female child bass soprano elder
                     # breathy whisper pressed creaky toon robot
fox = ad.Voice("fox", extends="child", pitch=300, twang=.5, scale=.7, languages=["fr-FR"])
take = ad.say("bɔ̃ʒuʁ / sa va", "out/line", voice="fox", voices=[fox], language="fr-FR",
              artic="out/line.artic.json")
take = ad.say([ad.Say("bɔ̃ʒuʁ", mark="hi", emphasis="strong"), ad.Say(pause=.5),
               ad.Say(text="salut", voice="female", rate=.8, contour=[(0, 0), (1, 7)])],
              "out/x", language="fr-FR", lexicon={"salut": "saly"})
take = ad.ssml(Path("line.ssml"), "out/y", lexicons=["words.pls"], voices=[fox])
take = ad.sing([ad.Note("C4", 1, "deɪ-"), ad.Note("A3", 1, "zi"), ad.Note.silence(1),
                ad.Note("F3", 2, "lɑ", breath=True), ad.Note("C3", 2, "mi")],
               "out/song", bpm=144, voice="fox", voices=[fox])
take.path, take.duration, take.words, take.phonemes, take.marks, take.warnings
```

The CLI takes the same as JSON; SSML, PLS and the JSON script are in
[voice-markup.md](voice-markup.md).

```bash
aubadream-voice voices [name...] [--cast voices.json]
aubadream-voice say script.json -o out/line [--lexicon words.pls] [--artic out/line.artic.json]
aubadream-voice ssml line.ssml -o out/line [--voice female] [--cast voices.json] [--lexicon words.pls]
aubadream-voice sing song.json -o out/song
```

`say`, `ssml` and `sing` also take `--cast`, `--artic`, `--voice` (who
speaks when the input names nobody) and `--float` (a 32-bit float WAV).
Each prints the take: `file`, `sample_rate`, `duration`, `peak`,
`voices`, `words` [{text, voice, start, end}], `phonemes` [{ipa, kind,
stress, voice, start, end}], `marks` [{name, time}], `warnings`, `artic`.
`-` reads stdin.
`warnings` are also printed on stderr (by the CLI and by `ad`): read them
after every take, since you cannot hear it. Anything after the script's
JSON object is refused.

## Designing a voice

A voice extends a preset or another voice of yours (`male` by default) and
changes what it sets. In JSON the fields are grouped; in `ad.Voice` they
are flat keywords.

| Group | Fields (range) | What they change |
|---|---|---|
| `anatomy` | `female`, `child` (0-1: mix of the calibrated bodies); `scale` .65-1.25; `pharynx` .7-1.3; `tongue_radius` 1.9-2.5; `lip_width` 3.5-5.5; `fold_length` .25-1.4; `open_phase` -.15-.2 | who it is: bigger and longer is darker |
| `folds` | `breathiness` (.5 spoken, .38 sung), `tension`, `brightness` (0 spoken, .08 sung), `roughness`, `fry` 0-1; `whisper`; `pressure` 3-25 (7.2 spoken, 9 sung); `drift` 0-100 cents; `vibrato_depth` 0-200; `vibrato_rate` 3-9; `glide` .01-.5 s | timbre and effort |
| `posture` | `larynx` -1-1; `twang`, `ventricular`, `nasality` 0-1 | deep or small; ringing; growl; nasal |
| `delivery` | `pitch` 40-800 Hz (124 man, 200 woman, 250 child); `range` 0-3 (0 monotone, 1.2); `accent` 0-.6; `rate` .4-2.5 (1: a person's pace); `gain` -40-12 dB; `intonation`; `timing` natural\|rules (`engine` refined\|ported sits beside `name`), `variation` 0-2, `seed`, `pauses` .25-4; `vowels` .5-1.5, `consonants` .5-2, `contrast` 0-1, `phrase_final` 1-2, `spacing` 0-1 s (room after a word, .08), `breath` 0-1 | how it speaks (aubadream-voice's voice-fields and timing) |

Change a few fields from the nearest preset, render a short line, let the
user listen: you cannot hear it. Very small folds on a big body, or a very
low pitch, hiss.

## Sing

In natural refined delivery, speech leans into stressed syllables and
French rises into a comma. Song swells once per phrase and eases into
vibrato. Use `delivery.variation` to scale the pressure changes. At zero
the singer keeps the previous delivery and fold defaults (.15 and .25).

A note: `note` (`C4` is 60) or `pitch`, `beats`, and `lyric`, one IPA
syllable with one vowel (`aɪ aʊ ɔɪ eɪ oʊ` count as one), or none and a
consonant it holds (`m` hums, `ʃ` hushes). A final `-`
joins the next note's syllable in one word; `_` holds the vowel before at
the new pitch (melisma); `breath` ends the phrase after the note; `{"rest":
true, "beats": 1}` is a silence. `bends`: [{`at` start|middle|end,
`length` 0-1, `max` s, `semitones`}]. Pitch, range and rate of the voice
do not apply to songs; the notes do (`transpose` shifts them). `language`
(`it`, `es`...) says the lyrics' rolled `r` is meant. At 144 BPM the
film's score and the song share a beat.

```json
{"voice": "female", "bpm": 144, "t0": 0.3,
 "notes": [{"note": "C4", "beats": 1, "lyric": "deɪ-"}, {"note": "A3", "beats": 1, "lyric": "zi"}]}
```

## Mouths that follow the voice

`artic=` writes the articulators at 100 Hz. `take.mouth().at(seconds)`
gives them by name: `jaw`, `tbX`, `tbY`, `ttX`, `ttY`, `ttCurl`, `root`,
`lipAp`, `lipProt`, `lipWidth`, `labiodental`, `velum`, `larynx`,
`epilarynx`, `ventricular`, `lateral`, `dorsum`. Drive a drawn mouth from
`jaw`, `lipAp` and `lipWidth`. Load the tracks in `setup()`, never read
them in `frame(f)`; film frame f is `f / ad.FPS` seconds, offset by where
the line starts in the film.

## Library voices

The library's `voice` dreams may hold a voice and its recordings: browse
with `aubadream dreams list --type voice --no-code` (cards carry no
`voice`: keep those with `audio`), listen to their `audio`
(`aubadream storage objects get '<bucket>' '<key>' --out audio/line.mp3`), then
retrieve the one you choose.

```python
d = ad.dream(id)                        # d.voice, d.audio [title, text, bucket, key]
ad.say("bɔ̃ʒuʁ", "out/line", voice=d.voice.name, voices=[d.voice])
```

```bash
aubadream dreams get <id> --voice-out cast.json
aubadream-voice say script.json --cast cast.json -o out/line     # "voice": its name
```

## Into the film

1. Date each line as an `EVENTS` entry of its shot.
2. `python -m aubadream events` gives each event's `time` in seconds.
3. Make the lines and mix them with the rest of the sound at those times
   with `aubadream.audio` (`bed.under` ducks the music under each line,
   `master.master(mix, -14.0)` delivers: the recipe is the voice skill's
   `references/mixing.md`, the sound's the music skill's), then
   `python -m aubadream render --audio mix.wav`.
   Subtitles and word-synced events come from `take.words` and
   `take.marks`, offset the same way; captions and the SRT are
   `ad.type.captions` ([type.md](type.md)).

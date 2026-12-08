---
name: aubadream-voice
description: Use this skill when the user wants a synthetic voice made, written or fixed with aubadream-voice - voice-over, narration, TTS, dialogue lines, a character, robot, creature or announcer voice, a whisper, emotion or intonation in speech, singing, a choir or harmonies, French or English pronunciation in IPA, PLS lexicons, SSML, lip sync or mouth shapes from speech, subtitles timed to words, or mixing speech over music - even if they never say Aubadream or IPA. Teaches phonetics, prosody, singing and how to verify a take without hearing it. Not for transcribing speech, recording, cloning or editing a real person's voice, instrumental music and sound effects (aubadream-music), character animation (aubadream-animation), titles and motion design (aubadream-motion), or the library, films and CLI in general (aubadream-creator).
license: Proprietary. Free to use with Aubadream, see LICENSE at github.com/Aubadream/Aubadream
compatibility: Needs the aubadream-voice binary on PATH (or AUBADREAM_VOICE). Python snippets need Python 3.12+ with the aubadream package (numpy, scipy, opencv). FFmpeg optional, for pictures of a take. No server and no GPU to make a voice.
metadata:
  version: "0.5.0"
---

# Aubadream voice

`aubadream-voice` is a physical model of vocal folds and tract running on
your machine. It says **IPA**: no engine reads spelling for you. You cannot
hear, so you write sounds, plan the timing, render, read the take, measure,
open pictures, and the user listens. Never call a take good.

First run `aubadream-voice voices`. If it is not installed, tell the user
the voice is unavailable. Never substitute another TTS or a placeholder.

## This file is only the door

SKILL.md names the concepts; the craft itself is in `references/`, and
reading it is **mandatory**, never optional. Before writing any code,
read every file marked **always** below, then every other file
whose case your task has. Never write from memory what a reference
teaches. In your plan, list the files you read, each with one rule you
took from it.

## Workflow

- [ ] 1. Brief: language, speaker, emotion, length (s or frames), where it plays
- [ ] 2. Voice: a preset, or an archetype ([references/archetypes.md](references/archetypes.md))
- [ ] 3. Write the words **as pronounced**, in IPA, with stresses
- [ ] 4. Plan breath groups, pauses, intonation, target duration
- [ ] 5. Render; read `warnings`
- [ ] 6. Run the validation loop below
- [ ] 7. Film: timing, mouths, mix
- [ ] 8. Deliver the WAV, say what you measured, ask the user to listen

## Defaults

- Voice `female` or `male`. Input: a JSON script, one item per sentence or
  subtitle: `{"ipa": ..., "text": the words as written}`.
- Always set `language` (`fr-FR`, `en-US`). English is General American.
- Rate .9-1.05 narration, 1.05-1.2 conversation.
- Never flat: stress content words only, lengthen what carries the line
  (`{x1.5}`, `*{x0.8}`), hold (`mmmm`). No breaths unless wanted.
- Emotion moves pitch, range, rate and effort together, never pitch alone.

## Speak

```json
{"language": "fr-FR", "voice": "female", "speech": [
  {"ipa": "bɔ̃ˈʒu{x1.4}ʁ", "text": "Bonjour.", "pause": 0.6},
  {"ipa": "ty vjɛ̃ dəˈmɛ̃", "text": "Tu viens demain ?", "intonation": "question"}]}
```

```bash
aubadream-voice say line.json -o out/line --artic out/line.artic.json > out/line.take.json
```

The take holds `file` (48 kHz mono WAV), `duration`, `peak`, `words` and
`phonemes` with times, `marks`, `warnings`.

## Sing

One note, one syllable: one vowel, or a consonant held (`m`). `C4` is middle C.

```json
{"voice": "female", "bpm": 144, "notes": [
  {"note": "C4", "beats": 1, "lyric": "bɔ̃-"}, {"note": "E4", "beats": 1, "lyric": "ʒuʁ"},
  {"note": "G4", "beats": 4, "lyric": "mwa"}]}
```

```bash
aubadream-voice sing song.json -o out/song > out/song.take.json
```

## Python

```python
import aubadream as ad
low = ad.Voice("low", extends="male", pitch=95, rate=.95)
take = ad.say([ad.Say("həˈloʊ", text="Hello.")], "out/hi", voice="low", voices=[low], language="en-US")
song = ad.sing([ad.Note("C4", 2, "la")], "out/la", bpm=144, voice="female")
```

Every command, field and SSML element, and voices published in the library:
the `aubadream-creator` skill (references/voice.md, voice-markup.md).

## References: mandatory reading

| Read | When |
|---|---|
| [references/ipa-marks.md](references/ipa-marks.md) | before writing any IPA: marks, traps, symbols with no sound |
| [references/ipa-french.md](references/ipa-french.md) | **always** when the text is French: every sound with examples |
| [references/french-rules.md](references/french-rules.md) | **always** when the text is French: silent letters, e muet, liaison, stress |
| [references/ipa-english.md](references/ipa-english.md) | the text is English: every sound with examples |
| [references/english-rules.md](references/english-rules.md) | **always** when the text is English: stress, schwa, flap, linking |
| [references/worked-french.md](references/worked-french.md), [worked-english.md](references/worked-english.md) | converting your first sentences |
| [references/lexicons.md](references/lexicons.md) | the user gives plain text, repeated words, names, numbers, PLS |
| [references/timing.md](references/timing.md) | **always.** unequal syllables: your marks in the IPA, rate, breath |
| [references/prosody.md](references/prosody.md) | **always.** planning rate, pauses, a duration to hit |
| [references/intonation.md](references/intonation.md) | **always.** questions, lists, exclamation, irony, emphasis, any pitch contour |
| [references/emotion.md](references/emotion.md) | the line carries a feeling |
| [references/archetypes.md](references/archetypes.md) | a character: narrator, hero, villain, child, elder, robot, creature, whisper, announcer |
| [references/voice-fields.md](references/voice-fields.md) | designing or adjusting a voice field by field |
| [references/singing.md](references/singing.md) | any song: syllables, consonants, breath, vibrato, bends |
| [references/choirs.md](references/choirs.md) | choosing keys and ranges, dynamics, harmonies, a choir |
| [references/film-timing.md](references/film-timing.md) | lines on film frames, EVENTS, subtitles |
| [references/lipsync.md](references/lipsync.md) | a mouth that follows the voice |
| [references/mixing.md](references/mixing.md) | voice with music or effects |
| [references/warnings.md](references/warnings.md) | the take has `warnings`: what each means, its fix |
| [references/verify.md](references/verify.md) | **always.** checking a take; pitch picture: [verify-pitch.md](references/verify-pitch.md) |
| [references/failures.md](references/failures.md) | **always.** the take is wrong, or before delivering |
| [references/traps.md](references/traps.md) | **always.** the traps that break a first run |

## Gotchas

- The engine's traps (the dot, French accents, the silent limiter):
  [references/traps.md](references/traps.md).
- Spelling written as IPA is said letter by letter: `you`, `quick`,
  `chat`. In IPA `r` is a rolled r, `j` is the y of "yes", `y` is French
  "u", `c` and `q` are other stops. Not all of it can be warned.
- English r is `ɹ`, French r is `ʁ`.
- `?` is not read from `ipa`: set `"intonation": "question"`.
- `intonation` is `statement`, `question` or `flat`, nothing else: shape an
  exclamation with `contour` and `emphasis`
  ([references/intonation.md](references/intonation.md)).

## Validation loop

1. `warnings` is empty, or you can explain each line. Empty is not
   proof: a wrong but real sound is never warned.
2. Join `phonemes[].ipa`: every sound intended, none missing.
3. `words` times against the plan: line length, pauses, hits on frames.
4. `peak` under 0.75 where dynamics matter; never above 0.9.
5. Pitch table or picture: accents on the right syllables, the ending
   falls or rises as meant.
6. Fix one thing, render, compare. When all pass, hand over the WAV and
   ask the user to listen: only they can judge it.

## Elsewhere

Music and sound effects: `aubadream-music`. Drawing the mouth and acting:
`aubadream-animation`. Titles and captions design: `aubadream-motion`.

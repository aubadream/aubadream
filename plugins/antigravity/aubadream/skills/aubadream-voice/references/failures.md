# Failures: what you wrote, what to do instead

Check this before delivering.

| You wrote | What happens | Do instead |
|---|---|---|
| `"ipa": "bonjour"` or `"you"` | letters said one by one; a warning only for some letters | IPA: `bɔ̃ˈʒuʁ`, `ju`; or `text` + lexicon |
| `r` in English or French | a rolled r, with warning | `ɹ` / `ʁ` |
| French without `language` | puffy p t k, no group accent | `"language": "fr-FR"` |
| every word with `ˈ` | every word shouted equally | accents on content words (en), group ends (fr) |
| no `ˈ` in English | flat, one accent at best | mark content words; last `ˈ` = the point |
| `ˈ` on one French group only | final group unaccented, falls flat | mark every group, the last included |
| dots between syllables in `ipa` | each syllable a word | no dots (fine in PLS and `<phoneme>`) |
| `?` inside `ipa` | warning, a statement | `"intonation": "question"` |
| one item, one rate, no pauses | a wall of words | breath groups of 6-14 syllables, varied pauses, rate by section |
| syllables of equal length | a machine | `ˈ` on content words only, then marks ([timing.md](timing.md)) |
| `breath` high, or one before every line | a hospital ventilator | none, or .25-.4, a few placed by item |
| everything at one pitch | monotone | `range` 1-1.5, contours at key moments; monotone only for a machine |
| emotion as `pitch_semitones` alone | sounds like another person | pitch + range + rate + effort ([emotion.md](emotion.md)) |
| `liaison` written with `‿` or `-` | dropped, with warning | the consonant at the next word's start |
| digits, capitals, `é` in `ipa` | dropped, with warning | words, sounds |
| tiny `fold_length` on a big body, or pitch under 60 Hz | hiss, weak voice | match folds to body; deepen with `scale`, `pharynx`, `larynx` |
| man's voice pitched to 300 Hz | limiter, squeezed | use `female` or `child` as the base |
| `gain` +6 to be louder | clipping warning | more `pressure`, or level in the mix |
| `pressure` 20 to be louder | no louder past the limiter | contrast: lower the rest |
| consonant cluster on one short note | vowel crushed, beat smeared | consonants to the next syllable, longer note |
| two vowels in a lyric | refused | one note a syllable |
| one dynamic through a whole song | lifeless | sections as takes with different voices |
| the same take layered for a choir | just louder | detune, offset, vary vibrato and size |
| `duration` squeezing a long line | slurred | shorten the text |
| mouth sampled exactly at `f / fps` | reads late, closures missed | lead 1-2 frames, minimum `lipAp` |
| music at full level under speech | words buried | duck ([mixing.md](mixing.md)) |
| "it sounds great" | you did not hear it | report measures; the user listens |
| a system TTS when the binary is missing | a fake | say the voice is unavailable |

## Errors you may meet

| Message | Fix |
|---|---|
| `no pronunciation for: ...` | add lexemes, or give `ipa` |
| `unknown voice "x"; have ...` | define it in `voices` or `--cast` |
| `the name "x" is taken` | choose a new name and `extends` the preset |
| `delivery.pitch 20 out of 40 to 800` | stay in range |
| `json: unknown field "x"` | check the field names ([prosody.md](prosody.md)) |
| `something follows the JSON object` | one object a file: merge them, or run twice |
| `lyric "..." has 2 vowels` | split into two notes |
| `lyric "_" holds a vowel, but none was sung before` | `_` follows a sung vowel in the same phrase |
| `holds no sound the engine says` | the item is all spelling or punctuation |

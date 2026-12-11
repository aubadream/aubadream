# Warnings: what you cannot hear, the engine tells

You are deaf to your own take. The engine still renders what it will not say
as you meant, and names it in the take's `warnings` (also printed on stderr
as `warning: ...`, so a redirected JSON does not hide them). Many end with
`(in ...)`: the words, items, notes or voices concerned. A warning is not a
refusal: fix it, or say why you meant it.

## IPA that reads as spelling

| Warning starts | Fix |
|---|---|
| `r is a rolled r` | `ɹ` (English), `ʁ` (French); another language: set `language` |
| `c is`, `q is`, `x is` | `k s tʃ`, `k`, `ks gz` |
| `y is the French u of tu` | the y of "yes" is `j`; French: set `language` |
| `ch th sh ph gh is two sounds` | `tʃ θ ð ʃ f` |
| `ll`, `ee`... `is said twice over` | one sound; a long one is `ː` |
| `' is read as the stress` | `ˈ`, or the sounds meant (`lo` for l'eau) |
| `. starts a new word` | no syllable dots in `ipa` |
| `this reads as French but no language is set` | `"language": "fr-FR"` |

The letter checks apply with no language, English or French; `y`, pairs and
doubles with English or none. Still silent: `j` for the j of "jam" (`dʒ`),
`u` for French u (`y`), any wrong vowel that is a real sound.

## Stress

| Warning starts | Fix |
|---|---|
| `a stress mark has no vowel after it` | put `ˈ` before the stressed syllable |
| `an English breath group holds no ˈ` | stress the content words (4 vowels or more) |
| `a French breath group's last vowel has no ˈ` | mark the end too, or write no `ˈ` at all |

## Settings that change nothing

| Warning starts | Fix |
|---|---|
| `an item with no ipa and no text says nothing` | move the settings onto the item that speaks |
| `role picks a lexicon's homograph` | use `text`, or write the right `ipa` |
| `"..." has several pronunciations` / `has no pronunciation of role` | give `role`, or `prefer` in the lexicon |
| `text does not label an ipa of several sentences` | one item a sentence |
| `range_hz replaces range`, `a contour point's hz replaces` | give one |
| `items of one group name different durations` | one duration, one contour a group |
| `a duration or contour spans N breath groups` | fit each sentence by itself |
| `a whisper has no pitch` / `a whispered voice sings no pitch` | rate, pauses, volume; sing with a voiced voice |
| `a mark is given twice` | one name a mark |

## Out of reach

| Warning starts | Fix |
|---|---|
| `duration ... is far from the natural` (under .7, over 1.5 times) | rewrite the line, or ask a closer duration |
| `duration ... asked but ... said` | the same |
| `a pitch asked is outside 30 to 1200 Hz`, `under 60 Hz` | smaller shift; deepen with `scale`, `pharynx` |
| `peak ...: loud enough` / `nearly silent` | `gain`, `volume_db` |

## Songs

| Warning starts | Fix |
|---|---|
| `consonants crush this note's vowel` | consonants to the next syllable, or more beats |
| `under C2 the sung note is faint` | `transpose` up |
| `t0 leaves the first consonants no time` | `t0` 0.3 |
| `a final - joins nothing` | remove it, or the breath or rest after |
| `a rest is only silence` | move the lyric or note to its own note |

A song's `language` (`es`, `it`...) says a rolled `r` is meant; French
lyrics are recognised by `ʁ ɥ œ ø` or a nasal vowel.

## SSML

| Warning | Fix |
|---|---|
| `<x y> is not an attribute the engine reads` | the right name (`time`, not `tme`) |
| `<voice>: ... speaks, which is not name=...` | a preset or a `--cast` voice |
| `rate ... was clamped`, `volume (dB) ... clamped`, `contour ... ignored` | stay in range |
| `lexicon ... no <lookup ref> opens it` | wrap the words in `<lookup ref>` |
| `lexicon ... not read` | its `uri` is a PLS file beside the SSML |
| `<...> of namespace ... is dropped`, `<break> says nothing: its content` | put the words outside |
| `<audio> is not played`, `<say-as ...>`, `no voice has all of` | `<sub alias>`; ask less |

## Symbols

`not said`, `no sound yet`, `mark ignored`: [ipa-marks.md](ipa-marks.md).

# How the engine reads IPA

Read this before writing any `ipa`. A symbol is one sound. Spaces separate
words. Nothing is spelled: write what a speaker says.

## Marks

| Write | Effect |
|---|---|
| space | word boundary (it changes durations) |
| `ˈ` before a syllable or its vowel | primary stress: longer, pitch raised |
| `ˌ` | secondary stress: keeps the vowel long, small pitch rise |
| `ː` after a sound | long: a fixed length, about 1.7 times |
| `ˑ` / extra-short `ă` | half long / shorter |
| `{x1.5}` `{180ms}` `{+3st}` `{-2dB}` after a sound, `*{...}` after a word | your own length, pitch, level ([timing.md](timing.md)) |
| a letter three times or more (`mmmm`) | one held sound |
| combining tilde on a vowel (`ɑ̃ ɔ̃ ɛ̃ œ̃`) | nasal vowel |
| `,` or `|` | a silence of about 0.3 s |
| `/` (in a `say` item's `ipa`) | ends the sentence: about 0.65 s, a new breath group |
| `ʰ` after `p t k` / `˭` | aspirated / not aspirated |
| `ʲ` after a consonant | palatalised |
| `ʱ` after `b d g dʒ` | breathy release |
| `̤` under a vowel | breathy vowel |
| `ʔ` | glottal stop: a hard attack before a vowel |

`ɡ` and `g` are the same. `tʃ dʒ ts dz` are one sound with or without a tie
bar. `aɪ aʊ ɔɪ eɪ oʊ` are one nucleus each. `ɚ` comes back as `ɝ` in the
take.

## Aspiration and weak vowels

With no `language`, or an `en` one, the engine aspirates `p t k` by itself
(word start, stressed onset, not after `s`) and times weak vowels as
English does: do not write `ʰ`. With any other language, they aspirate only
where you write `ʰ`. French also accents a breath group's last vowel when
the group holds no `ˈ`.

## Traps: accepted, wrong sound

The take warns of most ([warnings.md](warnings.md)); `j` and `u` are never
warned.

| You typed | The engine says | For |
|---|---|---|
| `r` | rolled r | English `ɹ`, French `ʁ` |
| `j` | the y of "yes" | the j of "jam" is `dʒ`, of French "je" is `ʒ` |
| `y` | French "u" of "tu" | the y of "yes" is `j` |
| `u` | "oo" | French spelling u is `y` |
| `c` / `q` | palatal / uvular stop | `k` or `s` |
| `x` | the ch of German "Bach" | `ks` or `gz` |
| `ch` | two sounds, `c` then `h` | `ʃ` or `tʃ` |
| `.` in `ipa` | a new word | write no syllable dots (lexicons strip them) |
| `'` | primary stress (`l'eau` stresses `e`) | write the IPA: `lo` |

## Dropped, with a warning

| Warning | Symbols | Do instead |
|---|---|---|
| `not said` | capitals, accented letters (`é`), digits, `- ‿ ? ! ; … ( )`, `ʷ ʼ ˞ ʍ`, arrows | spell sounds; liaison is a plain consonant; numbers as words; `hw` for `ʍ` |
| `no sound yet` | `ʉ ʏ ɘ ɵ ɜ ɞ ɶ` | `ɜː` -> `ɝ` (American) or `əː`; `ʉ` -> `u`; `ʏ` -> `y`; `ɵ` -> `ʊ`; `ɘ` -> `ə`; `ɞ` -> `ə`; `ɶ` -> `œ` |
| `mark ignored` | `t̪ l̪ u̠ u̝ æ̞` and other diacritics | the plain letter |

A warning means a sound is missing or changed: fix it and render again.

## Everything it says (for other languages)

Vowels: `i y ɨ ɯ u ɪ ʊ e ø ɤ o ə ɛ œ ʌ ɔ æ ɐ a ɑ ɒ ɝ ɿ ʅ`.

Consonants: stops `p b t d ʈ ɖ c ɟ k g q ɢ ʔ`; nasals `m ɱ n ɳ ɲ ŋ ɴ`;
fricatives `ɸ β f v θ ð s z ʃ ʒ ʂ ʐ ɕ ʑ ç ʝ x ɣ χ ʁ ħ ʕ h ɦ ɬ ɮ`;
affricates `ts dz tʃ dʒ tɕ dʑ tʂ dʐ pf`; approximants and liquids
`w ʋ ɹ ɻ j ɥ ɰ l ɫ ɭ ʎ`; taps and trills `ɾ ɽ r ʀ ʙ`.

The sounds were calibrated on English; other languages use the same
phonetics with no language model of their own. Say so when it matters.

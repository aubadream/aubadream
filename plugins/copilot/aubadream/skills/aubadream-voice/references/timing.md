# Timing sound by sound

A voice is irregular. Speech whose syllables are all alike is heard as a
machine within a second, whatever the timbre. The engine makes syllables
unequal by context; **you** decide which ones matter. Do both.

## What the engine does by itself (`delivery.timing` "natural", the default)

| Context | Length |
|---|---|
| a word without `ˈ` or `ˌ` (English: of, the, was) | swallowed, and quieter |
| the consonants opening a stressed syllable | longer |
| the last `ˈ` of a phrase | vowel and what closes it longer |
| the last syllable before a pause | drawn out |
| the words before a phrase's first `ˈ` | quicker |
| a stressed syllable followed by many weak ones | hurried; alone, held |
| French | `ə` slips by; a longer word's last vowel leans on |
| chance | the tempo drifts word by word; no two sounds alike |

Pitch accents, word loudness and the engine's own pauses are unequal too.
An English `ɹ` after `p b m f v` is shaped while the lips work, and a `dʒ`
keeps its voice: write both plainly (`ˈfɹi`, `ɪˈmædʒɪn`). The tongue
leaves a French `ʁ` for the vowel after it before that vowel begins: a
short vowel after `ʁ` needs no `{100ms}` to be clear (`fabʁike`). The air
goes down during a final voiced consonant (`m n l ʁ v z`), before the end and
before every pause: nothing sounds after it, so never add an `ə` to end it.
A stop's burst, a voiceless fricative's tail and a vowel keep their air. It
comes back 5 ms before the sound after a pause and at the start of a line, so
nothing sounds before a word either. A vowel between two sounds of the tongue
tip (`dən`, `lɛs`) lasts 80 ms at least in the take, whatever the `rate`: the
tip needs it to leave and return, so never write `{85ms}` on a `də`. The
faster the voice's `rate`, the less: 80 ms divided by the square root of the
rate above 1 (57 ms at 2), so `rate` still sets a line's length (a sentence
dense in tip sounds, 1.0 s at rate 2 before the floor, 1.27 s now). A duration
the sounds cannot take is warned (`1.20 s asked but 1.51 s said`): read the
take's `words` for what was said. A statement's last stressed vowel gets its
pitch peak in proportion to its length from 50 to 110 ms, no step at 80, and
a stressed vowel's pitch rises inside it, as in a person.
A voiceless fricative is kept short (an f at .75 of its planned length,
s and ʃ at .85): draw one out with `{x1.4}` when a line asks for it.
Every sound keeps the time it needs to be made (vowels 55 ms, stressed
85, consonants 48, before `rate`).

**So the stresses you write are the rhythm.** `ˈ` on content words only. A
line with `ˈ` on every word, or none, comes out flat. On its own the engine
accents only the end of a French line: the rise through each content word's
last vowel is yours to write (`lˈɑ̃p də neˈɔ̃ ʁˈuʒ`, never `lɑ̃p də neɔ̃ ʁuʒ`);
a line of 4 vowels or more without any `ˈ` is warned.

The same script renders the same samples. A line said twice is not said
alike. `delivery.seed` (0-1000000) draws another reading: offer two or
three. `variation` (0-2) scales it all: .5 sober, 1 narration, 1.5 lively.
`timing: "rules"` is the bare planner, for a machine.

## What you decide: marks in the IPA

| Write | Effect |
|---|---|
| `a{x1.6}` | that sound 1.6 times its length in context (.2-40; `{1.6}` too) |
| `a{240ms}` | that sound lasts 240 ms (15-30000), over every rule |
| `aˑ` | half long (x1.3) |
| `ă` (IPA extra-short) | x0.65 |
| `aː` | long: a fixed 0.255 s (consonants 0.15), as before |
| `a{+3st}` / `a{-2st}` | that vowel's pitch, against what was planned |
| `a{+2dB}` / `a{-4dB}` | that sound louder, softer |
| `a{x1.5 +3st +2dB}` | together, separated by spaces |
| `ðə*{x0.6 -3dB}` | right after a word: every sound of it |
| `,{600ms}` or `,{x2}` | that comma's pause |

A mark touches what it follows, with no space. They work in `say` items,
lexicon `ipa`, PLS `<phoneme>` and SSML `<phoneme ph>`; not in songs
(beats time those). A mark composes with the context rules; only `ms`
replaces them. `prosody.duration` cannot stretch a sound fixed in `ms`.

## Holding a sound

- Any sound held: `a{2500ms}`, `m{1500ms}`, `ʃ{1800ms}`.
- A letter written three times or more is one held sound, as long as all
  of them together: `mmmmmmmm`, `syyyyyypɛʁ`. Two are two sounds.
- A held vowel keeps its level and pitch and falls only as it ends. A
  diphthong asked 600 ms or more holds its first vowel and glides off at
  the end (`noʊ{3000ms}`).

## Room between words

`delivery.spacing` (0-1 s; .08, rules 0) is the room after a word that
carries a beat: up to .08 s its end is drawn out, beyond that the rest is
silence. In French the little words (`lə la də ʒə`...) and linked words
(`fəˈnɛtʁ ɛ`) keep none. .04 brisk, .08 narration, .15 deliberate, .3
dictation. Mark one spot with `,{200ms}` instead of raising it everywhere.

## Directing a line

In natural refined speech a primary stress also increases lung pressure
briefly. French gives extra pitch to a beat before a comma and restarts
the next clause higher. Use this for a list or a two-part explanation.
Keep the last stress for the conclusion. Set `variation` to 0 to disable
these movements or use a contour to direct the pitch yourself.

Before rendering, choose in each sentence:

1. **The one word that carries it**: `ˈ`, its vowel `{x1.5 +2st}`, often a
   short pause before it (`,{x0.7}`).
2. **What is thrown away**: set phrases and function words `*{x0.8}`.
3. **Where it hesitates or lingers**: one `{x1.8}` on a sonorant or a
   vowel, or on an opening consonant (`m{x1.8}ˈaɪ`).
4. **The end**: last syllable longer for calm, shorter for a snap.

```json
{"language": "en-US", "speech": [
  {"ipa": "ˈsoʊ,{450ms} ɪf ju*{x0.8} ɑɹ əˈf{x1.4}ɹeɪ{x1.3}d,", "text": "So, if you are afraid,", "pause": 0.35},
  {"ipa": "ðeɪ*{x0.8} wɚ ˈɹaɪ{x1.4 +2st +2dB}t", "text": "they were right.", "breath": 0.35}]}
```

Mark a few sounds, not all: marks everywhere are the flatness again. Never
copy one line's marks onto the next. Then read `phonemes[]` of the take:
lengths of neighbouring syllables should differ widely.

## Rate and room

At `rate` 1 the voice speaks at a person's pace. Slow, grave, or
explaining: .8-.9, `pauses` 1.2-1.5. Do not pass 1.1 for narration: the
tongue loses its time. End every sentence: `"end": "sentence"`, a `pause`, or a `text`
ending in `. ! ? …` (which ends an `ipa` item by itself).

## Breath

Breathing is off unless asked. `delivery.breath` (0-1) lets the voice take
quiet breaths when its lungs need one (about every two sentences, or after
a long pause), never at the start. `.25-.4` is discreet; above .6 it is an
effect. On one item, `"breath": 0.4` places one before it and `0` forbids
one: before a long sentence, before a confession; never before every line.
The take lists them in `breaths`. If the user finds them disturbing, remove
them rather than lower them.

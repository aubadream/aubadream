# Speech markup: the JSON script, SSML 1.1, PLS 1.0

The voice speaks IPA. Give IPA directly, or text plus lexicons that hold
every word (a missing word is an error that lists them all: add them).
Write IPA with spaces between words, `ˈ` before a stressed syllable's
vowel, `ː` long, `,` a short pause. You cannot hear the take: its
`warnings` (also on stderr) name what is not said as meant, such as
symbols dropped, spelling written as IPA (`r`, `c`, `ch`, `y` in
English), a missing stress, settings that change nothing, a duration out
of reach, a crushed sung vowel. Fix each, or say why you meant it
(the `aubadream-voice` skill's references/warnings.md lists them all).

Outside English (`language` or `xml:lang` such as `fr-FR`), `p t k`
aspirate only when written `ʰ`; French stresses a breath group's last
vowel by itself.

## The JSON script (`say`)

```json
{"voice": "narrator", "language": "fr-FR",
 "voices": [{"name": "narrator", "extends": "bass", "delivery": {"rate": 0.9}}],
 "lexicon": [{"words": ["salut"], "ipa": "saly"}],
 "speech": [
   {"ipa": "bɔ̃ʒuʁ", "mark": "hello"},
   {"pause": 0.5},
   {"text": "salut", "voice": "female", "emphasis": "strong",
    "prosody": {"pitch_semitones": 2, "rate": 0.85, "volume_db": -3}}]}
```

An item: `ipa` (`/` splits sentences) or `text`; `voice`, `language`,
`role`; `prosody` {`pitch_hz`, `pitch_semitones`, `pitch_offset_hz`,
`range` (times the voice's), `range_hz`, `rate`, `duration` (s),
`volume_db`, `silent`, `contour` [{`at` 0-1, `semitones` or `hz` or
`offset_hz`}], `group` (items sharing contour and duration)}; `emphasis`
strong|moderate|none|reduced; `intonation` statement|question|flat;
`pause` (s after it); `breath` 0-1 (a breath in before it, 0 none); `mark`;
`end` sentence|paragraph. Items of one voice run together as one breath
until a sentence ends (`end`, or a `text` ending in `. ! ? …`) or a pause
of 0.3 s or more.

In any `ipa`, time single sounds: `a{x1.6}`, `a{200ms}`, `a{+3st}`,
`a{-3dB}`, `word*{x0.7}`, `,{500ms}`, `aˑ`. Hold with `a{3000ms}` (up to
30000) or a letter written three times or more (`mmmm`). Syllables must not be equal:
aubadream-voice's references/timing.md.

## SSML 1.1 (`ssml`)

```xml
<speak version="1.1" xmlns="http://www.w3.org/2001/10/synthesis" xml:lang="fr-FR">
  <lexicon uri="words.pls" xml:id="w"/>
  <lookup ref="w">
    <voice name="narrator"><p><s>Bonjour, <mark name="intro"/><emphasis level="moderate">toi</emphasis>.</s></p></voice>
    <break time="600ms"/>
    <voice gender="female"><prosody rate="85%" pitch="+2st" volume="-2dB">Tu viens ?</prosody></voice>
    <prosody contour="(0%,+0st) (50%,+7st) (100%,-3st)" duration="700ms"><phoneme alphabet="ipa" ph="mɛʁˈsi">merci</phoneme></prosody>
  </lookup>
</speak>
```

- Here `narrator` is a voice of the cast (`--cast`, `voices=`), the one
  the JSON script above declares, and `words.pls` the lexicon below.
- Elements: `speak`, `lexicon`, `lookup`, `voice`, `prosody`, `emphasis`,
  `break`, `phoneme`, `sub`, `p`, `s`, `token`, `w` (`role`), `lang`,
  `mark`. `audio` and `say-as` only say their content (warning): write
  numbers out with `<sub alias="vingt">20</sub>`.
- A document's `<lexicon>` works **only inside `<lookup ref>`**; its `uri`
  is a file beside the SSML. A lexicon given with `--lexicon`
  (`lexicons=`) works everywhere.
- `<voice name>` picks a preset or a voice of `--cast` (`voices=`);
  `gender`, `age`, `languages`, `variant` select among them.
- `prosody`: pitch `200Hz`, `+10%`, `-2st`, `+20Hz`, x-low..x-high; rate
  `80%`, slow, x-fast; volume `+6dB`, soft, loud, silent; range, contour,
  duration `2s` or `500ms`.
- An attribute the engine does not read, a `<voice name>` nobody has, a
  lexicon no `<lookup>` opens, a value clamped: each is a warning.

## PLS 1.0 lexicon

```xml
<?xml version="1.0" encoding="UTF-8"?>
<lexicon version="1.0" xmlns="http://www.w3.org/2005/01/pronunciation-lexicon" alphabet="ipa" xml:lang="fr-FR">
  <lexeme><grapheme>bonjour</grapheme><phoneme>bɔ̃ʒuʁ</phoneme></lexeme>
  <lexeme><grapheme>toi</grapheme><phoneme>twa</phoneme></lexeme>
  <lexeme><grapheme>tu</grapheme><phoneme>ty</phoneme></lexeme>
  <lexeme><grapheme>viens</grapheme><phoneme>vjɛ̃</phoneme></lexeme>
  <lexeme><grapheme>IA</grapheme><alias>i a</alias></lexeme>
</lexicon>
```

`xml:lang` limits a lexicon to its language. Several `grapheme`s share a
pronunciation; a lexeme may hold several words (`tout à fait`), several
`phoneme`s (`prefer="true"` wins) and a `role` (homographs, picked by
`<w role>`). Words match as written, then lowercase; `l'eau` is read from
`l'` and `eau`.

## CHIMERA's own commands

`aubadream-voice render speech out "ipa / ipa" [--body male|female|child]
[--artic f]` and `render notes melody.json out` (`bpm`, `notes` [[midi,
beats]], `syllables`) still render the three calibrated bodies; use `say`
and `sing` for anything else.

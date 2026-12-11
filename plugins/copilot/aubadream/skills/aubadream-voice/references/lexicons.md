# Lexicons: write each word's sounds once

Use a lexicon when the user gives plain text, repeats words, uses names, or
asks for PLS. An item with `text` and no `ipa` is read word by word from the
lexicons; the take's `words` then carry the written spelling, ready for
subtitles. There is no guessing: a missing word fails with the list
(`no pronunciation for: 12, amis`). Add them and run again.

## PLS 1.0

```xml
<?xml version="1.0" encoding="UTF-8"?>
<lexicon version="1.0" xmlns="http://www.w3.org/2005/01/pronunciation-lexicon" alphabet="ipa" xml:lang="fr-FR">
  <lexeme><grapheme>les amis</grapheme><phoneme>le zaˈmi</phoneme></lexeme>
  <lexeme><grapheme>sont</grapheme><phoneme>sɔ̃</phoneme></lexeme>
  <lexeme><grapheme>arrivés</grapheme><grapheme>arrivées</grapheme><phoneme>a.ʁiˈve</phoneme></lexeme>
  <lexeme><grapheme>à</grapheme><phoneme>a</phoneme></lexeme>
  <lexeme><grapheme>l'</grapheme><phoneme>l</phoneme></lexeme>
  <lexeme><grapheme>heure</grapheme><phoneme>ˈœʁ</phoneme></lexeme>
  <lexeme><grapheme>20</grapheme><alias>vingt</alias></lexeme>
  <lexeme><grapheme>vingt</grapheme><phoneme>ˈvɛ̃</phoneme></lexeme>
  <lexeme><grapheme>mes</grapheme><phoneme>me</phoneme></lexeme>
  <lexeme role="son"><grapheme>fils</grapheme><phoneme prefer="true">ˈfis</phoneme></lexeme>
  <lexeme role="thread"><grapheme>fils</grapheme><phoneme>ˈfil</phoneme></lexeme>
</lexicon>
```

```json
{"language": "fr-FR", "voice": "female", "speech": [
  {"text": "Les amis sont arrivés à l'heure."},
  {"text": "Mes fils.", "role": "son"},
  {"text": "Mes fils.", "role": "thread"},
  {"text": "20."}]}
```

```bash
aubadream-voice say line.json -o out/line --lexicon fr.pls
```

## What to put in it

- **Liaison and enchaînement**: a multi-word entry (`les amis`,
  `à tous`) is matched before its single words, and is one word in the
  take.
- **Elision**: `l'eau` is read from `l'` and `eau` when both are entries;
  an irregular one (`aujourd'hui`) gets its own.
- **Numbers, symbols, acronyms**: an `<alias>` rewrites them into words that
  are themselves entries.
- **Homographs**: one lexeme per `role`, chosen by the item's `role` or
  SSML `<w role>`; `prefer="true"` wins without a role.
- **Stress**: put `ˈ` in the entries of content words (English), or only on
  words that end French groups.
- Dots inside `<phoneme>` are removed (syllable dots are fine here).
- `xml:lang` limits a lexicon to its language (primary subtag).
- A spelling matches as written first, then lowercased.

## Without a file

In JSON: `"lexicon": [{"words": ["salut"], "ipa": "saˈly"}]`. In Python:
`ad.say([ad.Say(text="salut")], "out/x", lexicon={"salut": "saˈly"})`, or
`lexicons=["fr.pls"]`.

## In SSML

A document's own `<lexicon uri="en.pls" xml:id="w"/>` works only inside
`<lookup ref="w">`; `--lexicon` applies everywhere. One-off words:
`<phoneme alphabet="ipa" ph="ˌɔlˈweɪz">always</phoneme>`.

Punctuation in text: `. ! …` end a sentence, `?` ends it as a question,
`, ; :` pause about 0.3 s. `!` changes nothing else: shape exclamations
yourself ([intonation.md](intonation.md)).

Spec: W3C PLS 1.0, https://www.w3.org/TR/pronunciation-lexicon/.

# Intonation, contours and focus

Start with the planner: statement (fall) is the default, question needs
`"intonation": "question"` on an `ipa` item. Draw a `contour` only where
that is not enough.

## How a contour works

- It **replaces** the planner's pitch over the item (or its `group`).
- `at` is the fraction of the item's time, 0 to 1; `semitones` count from
  the item's baseline pitch. `range` does not scale a contour.
- The item's time includes its trailing comma or short pause: put the comma
  at the start of the next item (`", de ˈpwaʁ"`).
- Pitch takes about 60 ms to arrive, and final consonants take the end of
  the item: reach the target by .7 to .8 and hold it to 1.
- To aim at one vowel, take its time from `phonemes`:
  `at = (time - item start) / item length`.

## French list, continuation rises then the fall

Measured: +4.8 and +4.5 st on the first two nouns, about -4 on the last.

```json
{"language": "fr-FR", "voice": "female", "speech": [
  {"ipa": "de ˈpɔm", "prosody": {"contour": [{"at": 0, "semitones": 0}, {"at": 0.35, "semitones": 0}, {"at": 0.7, "semitones": 5}, {"at": 1, "semitones": 5}]}},
  {"ipa": ", de ˈpwaʁ", "prosody": {"contour": [{"at": 0, "semitones": 0}, {"at": 0.55, "semitones": 0}, {"at": 0.8, "semitones": 5}, {"at": 1, "semitones": 5}]}},
  {"ipa": ", e de ˈpʁyn", "prosody": {"contour": [{"at": 0, "semitones": 2}, {"at": 0.45, "semitones": 2}, {"at": 0.65, "semitones": 1}, {"at": 0.85, "semitones": -5}, {"at": 1, "semitones": -5}]}}]}
```

The same rise marks a non-final French group inside a sentence.

## Question with a bigger rise (surprise, disbelief)

Measured: the last vowel climbs to +8 st (the planner's question: +5).

```json
{"language": "en-US", "speech": [
  {"ipa": "ju ˌɹɪli ˈdɪd", "prosody": {"contour": [{"at": 0, "semitones": 1}, {"at": 0.5, "semitones": 0}, {"at": 0.62, "semitones": -1}, {"at": 0.8, "semitones": 8}, {"at": 1, "semitones": 9}]}}]}
```

## Exclamation: high peak on the accent, hard fall

```json
{"language": "fr-FR", "voice": "female", "speech": [
  {"ipa": "se maɲiˈfik", "prosody": {"rate": 1.05, "volume_db": 2, "contour": [{"at": 0, "semitones": 2}, {"at": 0.35, "semitones": 3}, {"at": 0.6, "semitones": 7}, {"at": 0.75, "semitones": 8}, {"at": 1, "semitones": -3}]}}]}
```

## Irony: it differs by language

- English sarcasm: lower, flatter, slower, noisier (Cheang & Pell 2008,
  doi 10.1016/j.specom.2007.11.003):
  `"prosody": {"rate": 0.8, "range": 0.5, "pitch_semitones": -2}`.
- French sarcasm: longer, higher, wider (Loevenbruck et al. 2013,
  isca-archive.org/interspeech_2013/lvenbruck13_interspeech.pdf):
  `"prosody": {"rate": 0.75, "range": 1.6, "pitch_semitones": 2}`.

Irony rests on context; say that prosody alone may not carry it.

## Focus: one word is the point

Split the sentence; the focus word gets the last `ˈ` and `emphasis`; the
rest is unmarked and flatter. Measured: the focus peaks near +4.5 st.

```json
{"language": "en-US", "speech": [
  {"ipa": "aɪ dɪdənt seɪ"},
  {"ipa": "ˈhi", "emphasis": "strong"},
  {"ipa": "stoʊl ɪt", "prosody": {"range": 0.5}}]}
```

For more contrast, a 0.15 s `pause` before the focus word.

## SSML

`<prosody contour="(0%,+0st) (60%,+1st) (80%,+7st) (100%,+7st)">` is the
same contour; punctuation `?` inside SSML text already asks a question.

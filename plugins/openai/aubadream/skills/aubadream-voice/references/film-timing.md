# Lines on film frames

The film and its folder: `aubadream-creator`. The clock: 24 fps, 10 frames
a beat, so a frame is 2000 samples at 48 kHz; at 144 BPM a song with
`bpm=144` shares the beats.

## Rules

- Date every line as an `EVENTS` entry of its shot; never retype times.
  Run `python -m aubadream events` and read `.aubadream/events.json`.
- A take opens with silence (0.11 s before the first sound): place the file
  at `event time - words[0].start` so the **word** lands on the frame.
- Leave 6 to 12 frames of picture before a line and after it; a line never
  crosses a cut by accident.
- Estimate a line before writing it: about 4.5 syllables a second at rate 1
  plus pauses (a comma .3 s, a sentence .7 s). 3 s of picture holds about 12 syllables comfortably.
- To fill an exact slot, use `prosody.duration`
  ([prosody.md](prosody.md)) = (frames out - frames in) / 24.

## Make the lines and their timing

`voice/lines.py`, run from the film folder:

```python
import json
from pathlib import Path
import aubadream as ad

LINES = {"line.hello": ("female", "bɔ̃ˈʒuʁ a ˈtus", "Bonjour à tous !"),  # event: voice, IPA, text
         "line.reply": ("male", "saˈly leˈa", "Salut, Léa.")}
events = json.loads(Path(".aubadream/events.json").read_text(encoding="utf-8"))["events"]
timing = {}
for e in events:
    if e["name"] not in LINES:
        continue
    voice, ipa, text = LINES[e["name"]]
    take = ad.say([ad.Say(ipa, text=text)], f"voice/{e['name']}", voice=voice,
                  language="fr-FR", artic=f"voice/{e['name']}.artic.json")
    start = e["time"] - take.words[0].start  # where the file begins in the film
    words = [[w.text, round((start + w.start) * ad.FPS), round((start + w.end) * ad.FPS)] for w in take.words]
    timing[e["name"]] = {"wav": str(take.path), "start": start, "words": words}
    print(e["name"], "frames", words[0][1], "to", words[-1][2], "warnings", take.warnings)
Path("voice/timing.json").write_text(json.dumps(timing, ensure_ascii=False), encoding="utf-8")
```

With events at frames 10 and 80 it printed `frames 10 to 36` and `80 to 98`.

## Subtitles and word-synced hits

- One item per subtitle line (`{"ipa", "text"}`) gives one `words` entry per
  line with the written text. A `text` item read from a lexicon gives one
  entry per written word (karaoke, word pops).
- `words[i]` frames in `timing.json` are the in and out frames. Show a
  caption 2 frames before its first word and keep it at least 24 frames.
- `mark` on an item names a point; its time is in `take.marks`.
- `phonemes` give the sounds: land a hit on a stressed vowel (`stress` 1,
  in the CLI's JSON take; `ad`'s phonemes carry no stress) or on a
  plosive's start (`kind` `stop`).
- Load `timing.json` in the shot's `setup()`, never in `frame(f)`. Events
  and these frames are film frames; a shot's own frame is film frame minus
  its `start` in `events.json`.

Captions' look and motion: `aubadream-motion`. The mouth:
[lipsync.md](lipsync.md). The sound under the picture:
[mixing.md](mixing.md).

# Lines on film frames

The film and its folder: `aubadream-creator`. The clock is the film's own:
`events.json` holds `clock.fps`, and a frame is `48000 / fps` samples at
48 kHz (2000 at the default 24 fps, 144 BPM, 10 frames a beat; 1600 at 30).
A song shares the beats when its `bpm` is the clock's. Never write 24 in a
script: read `fps` from the clock.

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
  ([prosody.md](prosody.md)) = (frames out - frames in) / fps.

## Make the lines and their timing

`voice/lines.py`, run from the film folder:

```python
import json
from pathlib import Path
import aubadream as ad

LINES = {"line.hello": ("female", "bɔ̃ˈʒuʁ a ˈtus", "Bonjour à tous !"),  # event: voice, IPA, text
         "line.reply": ("male", "saˈly leˈa", "Salut, Léa.")}
found = json.loads(Path(".aubadream/events.json").read_text(encoding="utf-8"))
events, fps = found["events"], found["clock"]["fps"]  # the film's frame rate, not 24 by habit
timing = {}
for e in events:
    if e["name"] not in LINES:
        continue
    voice, ipa, text = LINES[e["name"]]
    take = ad.say([ad.Say(ipa, text=text)], f"voice/{e['name']}", voice=voice,
                  language="fr-FR", artic=f"voice/{e['name']}.artic.json")
    start = e["time"] - take.words[0].start  # where the file begins in the film
    words = [[w.text, round((start + w.start) * fps), round((start + w.end) * fps)] for w in take.words]
    timing[e["name"]] = {"wav": str(take.path), "start": start, "words": words}
    print(e["name"], "frames", words[0][1], "to", words[-1][2], "warnings", take.warnings)
Path("voice/timing.json").write_text(json.dumps(timing, ensure_ascii=False), encoding="utf-8")
```

With events at frames 10 and 80 (24 fps) it printed `frames 10 to 36` and
`80 to 98`; at another fps the same words land on other frame numbers,
which is why `fps` comes from the clock.

## Subtitles and word-synced hits

- One item per subtitle line (`{"ipa", "text"}`) gives one `words` entry per
  line with the written text. A `text` item read from a lexicon gives one
  entry per written word (karaoke, word pops).
- Captions are `ad.type.captions` (aubadream-creator, `references/type.md`):
  it cuts the words into cues a reader follows, burns them and writes the
  SRT. From `timing.json`, one `ad.type.line(text, start, end)` a line, or
  `ad.type.Speech(tuple(ad.type.Word(w, a, b) for w, a, b in words))` for
  word times; from a take in hand, `ad.type.said(take, at, text=...)`.
- A take of another voice (Qwen3, a recording): `cues = ad.align(take,
  script, at=film_second, spelling="american")` hears it (Parakeet through
  audio.cpp, once, kept as `<take>.heard.json` while the WAV is the same)
  and gives every word AS WRITTEN its start and end on the film's clock,
  numbers heard as figures matched to the words ("fifty-two" ~ `52`).
  `cues.frame("needle")` (nth=2: the second) is the film frame to cut or
  hit on; `cues.frames(origin=shot_start)` feeds `ad.type.words()`,
  `cues.speech()` feeds `ad.type.captions`. Print `cues.report()` first:
  an `interpolated` word was not heard and is placed between its
  neighbours, an `ambiguous` one matched out of order; never cut on one
  of them without listening.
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

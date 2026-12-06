# Into the film, and other deliveries

Run in the film's folder, in its venv. The film engine, shots and render
profiles: load the `aubadream-creator` skill.

## Hits from the film, never retyped

Each shot declares `EVENTS = [(frame in the shot, "name", {params})]`.
`python -m aubadream events` writes `.aubadream/events.json`; the sound
reads it:

```python
import json
from pathlib import Path

found = json.loads(Path(".aubadream/events.json").read_text(encoding="utf-8"))
clock = found["clock"]
BARS = clock["frames"] // clock["bar"]
HITS = [(e["frame"], e["name"]) for e in found["events"]]
print(BARS, "bars,", clock["frames"] / clock["fps"], "s", HITS)
```

Pass `HITS` to `studio.produce(hits=)`, renaming each event to a sound
(whoosh, riser, impact, click, pop). An unmapped name is a change on screen
without sound: it is printed. When the picture moves, rerun `events`, then
the sound.

## Laying the sound under the picture

```bash
python -m aubadream events
python sound/cue.py
python -m aubadream render --audio out/cue.wav -o out/film.mp4
ffmpeg -hide_banner -nostats -i out/film.mp4 -af ebur128=peak=true -f null - 2>&1 | tail -13
```

`--audio` lays the file under a `preview` or `master` render as AAC,
48 kHz stereo, and cuts it at the video's end: the mix must be exactly
`clock frames / fps` long (2000 samples a frame) and already faded. Ask
the user before the long `master` render. Check the MP4 itself with the
last command: lossy encoding moves peaks; if it reads above -1 dBTP, mix
with a lower ceiling. Without FFmpeg, say the MP4's level was not
measured.

## Other files

| Wanted | Make it |
|---|---|
| sound alone | the WAV; MP3: `ffmpeg -i out/cue.wav -codec:a libmp3lame -q:a 2 out/cue.mp3` |
| for a DAW or a musician | `ad.Midi` -> `.mid` (notes, instruments, tempo; no sound): `aubadream-creator`, references/music.md |
| stems | `produce` returns the mix only: `place` each track's voice (`studio.PARTS[name].voice`, drums: `drums.drum`) into its own bus ([synth.md](synth.md)); such stems are dry, before the master's gain |
| the click | `python -m aubadream events` writes `.aubadream/click.mid` |
| a `music` library dream | `aubadream-creator`, references/music-dreams.md |

## A seamless loop

No intro, no final hit, no fade. The last bar leads back to the first (V
or a pickup). Render into a longer bus, run the effects on it, then fold
what rang past the end onto the start:

Write it with `Cue(loop=True)`: no intro, no final hit; the tail folds onto
the start. Check `master.seam(mix)`: above 1 there is a click. A pad that
swells from silence at beat 0 dips at every repeat: keep a loop's attacks
short. Hand the user the file played twice: `np.concatenate([out, out])`.

## Publishing

The server holds assets only: the sound is made here. Publishing a piece
as a dream (its `audio` holds recordings: MP3, WAV, FLAC or OGG) or an
animation (an MP4 carries its sound) goes through the `aubadream-creator`
skill, and only when the user asks.

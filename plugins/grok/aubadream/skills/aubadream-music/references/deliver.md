# Into the film, and other deliveries

Run in the film's folder, in its venv. The film engine, shots and render
profiles: load the `aubadream-creator` skill.

## Hits from the film, never retyped

Each shot declares `EVENTS = [(frame in the shot, "name", {params})]`.
`python -m aubadream events` writes `.aubadream/events.json`; `spot.lay`
reads it, gives every name its sound and stops on one it does not know:
[spotting.md](spotting.md), with the whole mix script. A short cue with a
sting or two can pass `studio.produce(hits=[(frame, "impact")])` instead.
One or the other: effects in the cue and in `spot.lay` sound twice.
When the picture moves, rerun `events`, then the sound.

## Laying the sound under the picture

```bash
python -m aubadream events
python sound/cue.py
python -m aubadream render --audio out/cue.wav -o out/film.mp4
ffmpeg -hide_banner -nostats -i out/film.mp4 -af ebur128=peak=true -f null - 2>&1 | tail -13
```

`--audio` lays the file under a `preview` render as AAC, 48 kHz stereo,
and cuts it at the video's end: the mix must be exactly `clock frames /
fps` long (`48000 / fps` samples a frame: 2000 at 24 fps) and already faded. Ask the user before
the long delivery, `python -m aubadream master --audio out/cue.wav`. Check the MP4 itself with the
last command: lossy encoding moves peaks; if it reads above -1 dBTP, mix
with a lower ceiling. Without FFmpeg, say the MP4's level was not
measured.

The mix declared instead of written: `aubadream.audio.mix`.

```python
from aubadream.audio import mix
final = mix.mix(mix.stem("voice", voice, priority=2),
                mix.stem("hits", track.mix(talk), priority=1, duck=4),   # gives way to the voice
                mix.stem("music", music, gain=-3, duck=9),               # to both
                target=-14, peak=-2.0)                                     # LUFS, dBTP ceiling
final.report()      # each stem's level and dip; NOT HELD when the ceiling was missed
```

A stem gives way by `duck` dB to every higher priority while it sounds; the
engine sums and masters to the target with the true peak at or under the
`peak` asked (AAC adds some: ask -2 for a film). `master.master(x,
peak=-2.0)` alone does the last step with the same ceiling.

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

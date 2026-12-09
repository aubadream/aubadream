# Music dreams (type `music`)

A `music` dream is a whole piece: its score, the sound its code
synthesizes (numpy, 48 kHz stereo) and a picture that plays it. Find one
with `aubadream dreams list --type music --no-code`; its attributes give
mood, tempo, key, meter, instrumentation and form. You hear it in its
recordings (the dream's `audio`: `aubadream storage objects get '<bucket>'
'<key>' --out audio/theme.flac`) and in its animation: `aubadream animations list
--dream <id>` (the MP4 carries the sound).

## Using one in a film

Read the module's docstring and its `music.settings` attribute first. The
themes made so far share this interface:

| Call | What |
|---|---|
| `audio(loop=False, solo=(), mute=())` | float32 `(samples, 2)` at `SR`; `loop=True` folds the tails back, a seamless bed; `solo` / `mute` take track names (`melody`, `percussion`...) |
| `wav(path, loop=False, solo=(), mute=())` | the same as a 16-bit WAV |
| `song()` | the same notes as `ad.Midi`; `.write(path)` writes the `.mid` ([music.md](music.md)) |
| `layer(t)` | the picture at `t` seconds, a `Shader` for `frame(f)` |
| `FRAMES`, `BPM`, `SONG.markers` | its length in frames (whole bars of 40), tempo, sections `(name, beat)` |

```python
class Shot:
    n = dream.FRAMES

    def frame(self, f):
        return over(ad.Screen(), dream.layer(f / ad.FPS))
```

A film's render has no sound until you give it one: write the WAV and
render with `python -m aubadream render --audio theme.wav` (preview or
master). Call `audio()` outside `frame(f)`: it takes seconds.

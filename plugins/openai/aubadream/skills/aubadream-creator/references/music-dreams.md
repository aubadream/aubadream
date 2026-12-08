# Music dreams (type `music`)

A `music` dream is a whole piece: its score, the sound its code
synthesizes (numpy, 48 kHz stereo) and a picture that plays it. Find one
with `aubadream dreams list --type music --no-code`; its attributes give
mood, tempo, key, meter, instrumentation and form. You hear it in its
recordings (the dream's `audio`: `aubadream storage objects get <bucket>
<key> --out theme.flac`) and in its animation: `aubadream animations list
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

## Making one

- Code: the score as data, the synthesis, the picture, all in one module
  within the 256 KiB. The sound and the picture read the same notes, so
  every event on screen is heard.
- Length: `bars * meter * 60 / bpm * 24` frames, a multiple of 40.
- Parts are the layers of the music, each with what it draws:
  `music.background`, `music.pad`, `music.melody`, `music.harmony`,
  `music.bass`, `music.arpeggio`, `music.percussion`, `music.texture`.
- Attributes: `music.mood`, `music.tempo`, `music.key`, `music.meter`,
  `music.instrumentation`, `music.form`, and `music.settings` (the calls).
- Categories include `music` and `sound`.
- Publish the whole theme as a recording in `audio` (.flac, .mp3, .wav or
  .ogg, uploaded first: [dreams-publish.md](dreams-publish.md)), and its
  animation too, an MP4 with H.264 video and AAC audio over the whole
  theme.
- Synthesis, effects and meters are in the package (`aubadream.audio`;
  the `aubadream-music` skill): use them rather than writing your own.
- Check the sound before publishing: true peak under -1 dBTP, a level per bar
  that follows the form, each track's level against the mix, a
  spectrogram. Numbers do not judge music: the user listens.

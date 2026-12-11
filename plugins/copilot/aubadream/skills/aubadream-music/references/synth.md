# The kit: aubadream.audio

Sound is arrays of floats in -1..1 at 48 kHz, stereo as `(samples, 2)`.
The synthesizer, the effects and the meters are in the `aubadream`
package: call them, never retype them. `python -m pydoc
aubadream.audio.<module>` documents each.

| Module | What |
|---|---|
| `studio` | `produce(song, Cue(...), hits, out)`: a whole cue in one call |
| `synth` | `SR`, `midi`, `hz`, `at(beat, bpm)`, `times`, `adsr`, `edges`, `sine`, `saw`, `square`, `noise`, `filt`, `sweep`, `pan`, `place` |
| `instruments` | `keys`, `pluck`, `pad`, `bass`, `bell`, `lead`: [instruments.md](instruments.md) |
| `drums` | `drum(name, velocity, seed)`, `PAN`, `GAIN`: [drums.md](drums.md) |
| `fx` | `reverb`, `delay`, `duck`, `limit`, `fade`: [effects.md](effects.md) |
| `sfx` | `whoosh`, `riser`, `impact`, `click`, `pop`, `ambience`, `FRAME`: [sfx.md](sfx.md) |
| `measure`, `master` | loudness, true peak, per bar levels, masking; the master and loops: [verify.md](verify.md), [loudness.md](loudness.md) |
| `pictures` | `piano_roll`, `spectrogram`: [pictures.md](pictures.md) |
| `checks` | `check(song, beats, tonic)`: [score-checks.md](score-checks.md) |
| `bed` | `read`, `under`: music under a voice: [mixing.md](mixing.md) |

## The score is data

```python
SONG = {"melody": [(0, 1, "F#5", 100), (1, .5, "A5", 86)],      # (beat, beats, pitch, velocity)
        "pad": [(0, 4, "F#3", 62), (0, 4, "A3", 62), (0, 4, "D4", 62)],
        "bass": [(0, 4, "D2", 110)],
        "drums": [(0, .25, "bass_drum_1", 112), (2, .25, "acoustic_snare", 100)]}
```

Track names choose the voice (`studio.PARTS`): `melody`, `pad`, `bass`,
`harmony`, `arpeggio`, `sparkle`, and `drums`.

## A voice of your own

A voice is `f(pitch, hold_seconds, velocity 0-1, seed)` returning mono or
stereo that starts and ends at zero. Give it to `produce` in `parts=`:

```python
from aubadream.audio import studio
from aubadream.audio.synth import adsr, hz, sine, Wave

def organ(pitch: str | int, hold: float, vel: float, seed: int) -> Wave:
    e = adsr(hold, .02, .2, 1, .08)
    y = sum(sine(hz(pitch) * k, len(e)) * g for k, g in ((1, .6), (2, .3), (3, .2), (4, .1)))
    return y * e * vel * .3

studio.produce(SONG, studio.Cue(bars=1, tonic="D"),
               parts={"harmony": studio.Part(organ, gain=.5, send=.35, program="drawbar_organ")})
```

| Envelope for | attack | decay | sustain | release (s) |
|---|---|---|---|---|
| pluck, keys | .002-.008 | .2-1.0 | 0-.2 | .08-.3 |
| bass | .004-.015 | .15-.4 | .5-.8 | .05-.12 |
| lead | .01-.04 | .2-.5 | .6-.8 | .08-.2 |
| pad, strings | .3-1.2 | .5-1 | .7-1 | .6-2 |
| bell | .002-.004 | 1-3 | 0 | .3 |
| hit, drum | .001-.003 | .02-.3 | 0 | .02 |

`place` refuses a voice that would click (it does not start and end at
zero): fix the envelope, never the guard.

Another tempo: call `ad.current()` in the film's folder first (`Cue` then
takes the film's), or pass `Cue(bpm=, fps=)` as its `events.json` says.

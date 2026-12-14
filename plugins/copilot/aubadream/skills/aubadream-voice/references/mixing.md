# Voice with music and effects

Music, effects, loudness mastering: `aubadream-music`. This is the voice's
side: level the lines, duck what plays under them, keep the film's length.
When the project already builds its sound with the `aubadream.audio`
package, use its `bed.under(music, voice)` (it ducks each line by what it
needs) as `aubadream-music` says; the script below needs only numpy and
scipy.

## Levels

- Takes differ by character: set each line to one level by the RMS of what
  sounds (-18 dBFS here), not by peak.
- While someone speaks, keep the voice well above the bed: 15 dB is a firm
  default. WCAG 2.2 criterion 1.4.7 (AAA) asks 20 dB for speech over
  background (w3.org/WAI/WCAG22/Understanding/low-or-no-background-audio):
  below, bed -27 and duck 14 reaches it (-26 measured 19.3 dB). Sung
  vocals are music: mix them with the arrangement.
- Duck early (about .2 s before the first word), release slowly (.35 s
  after the last), per line, not per word, or the bed pumps.
- Thin the bed between 1 and 4 kHz under speech rather than only lowering.
- Delivery loudness (integrated, true peak -1 dBTP): web about -14 LUFS,
  European broadcast -23 (EBU R 128). The levels above are for balance, not
  delivery: the mix is `aubadream.audio.master.master(mix, -14.0)` at the
  end (the recipe below), which keeps the gaps between voice and bed.

## Mix (after `voice/lines.py`, [film-timing.md](film-timing.md))

`voice/mix.py`; `out/cue.wav` (the score's output, 48 kHz) is optional:

```python
import json
from pathlib import Path
import numpy as np
from scipy.io import wavfile
from aubadream.audio import master

SR = 48000
clock = json.loads(Path(".aubadream/events.json").read_text(encoding="utf-8"))["clock"]
FPS = clock["fps"]  # the film's own, never 24 by habit
N = round(clock["frames"] / FPS * SR)  # exactly the film's length

def read(path):
    rate, x = wavfile.read(path)
    assert rate == SR, f"{path}: {rate} Hz"
    x = x / 32768 if x.dtype == np.int16 else x.astype(float)
    return x if x.ndim == 2 else np.stack([x, x], axis=1)

def sounding_db(x):  # RMS of the 50 ms blocks that sound
    p = np.square(x[: len(x) // 2400 * 2400]).reshape(-1, 2400, 2).mean(axis=(1, 2))
    return 10 * np.log10(p[p > p.max() / 100].mean())

def lay(bus, x, at):  # add x into bus from sample at, cut at both ends
    a, b = max(at, 0), min(at + len(x), len(bus))
    bus[a:b] += x[a - at : b - at]

voice, talking = np.zeros((N, 2)), np.zeros(N)
for line in json.loads(Path("voice/timing.json").read_text(encoding="utf-8")).values():
    x = read(line["wav"])
    lay(voice, x * 10 ** ((-18 - sounding_db(x)) / 20), round(line["start"] * SR))
    first, last = line["words"][0][1], line["words"][-1][2]
    talking[max(int((first / FPS - .2) * SR), 0) : int((last / FPS + .35) * SR)] = 1
music = np.zeros((N, 2))
if Path("out/cue.wav").exists():
    m = read("out/cue.wav")
    lay(music, m * 10 ** ((-24 - sounding_db(m)) / 20), 0)  # bed 6 dB under the voice
ramp = int(.25 * SR)
duck = np.convolve(talking, np.ones(ramp) / ramp, mode="same")
music *= 10 ** (-12 * duck / 20)[:, None]  # 12 dB more while someone talks
on = talking > 0
gap = float(10 * np.log10(np.mean(voice[on] ** 2) / max(np.mean(music[on] ** 2), 1e-12)))
mix = master.master(voice + music, -14.0)  # -14 LUFS integrated, true peak under -1 dBTP
Path("out").mkdir(exist_ok=True)
wavfile.write("out/mix.wav", SR, np.round(mix * 32767).astype(np.int16))
print("voice over music while talking, dB:", round(gap, 1))
```

With a steady chord bed the gap measured 15.5 dB. Without the master step
the same recipe lands near -20 LUFS (a peak limit alone does not level a
mix): measure the result (`python -m aubadream.audio out/mix.wav`).

## Under the picture

```bash
python -m aubadream events
python voice/lines.py
python voice/mix.py
python -m aubadream render --audio out/mix.wav -o out/film.mp4
ffmpeg -hide_banner -nostats -i out/film.mp4 -af ebur128=peak=true -f null -
```

The last line prints integrated loudness and true peak of the MP4.

## Other uses

An MP3 of one take: `take.mp3()` in recent versions of the package, else
`ffmpeg -i out/line.wav -codec:a libmp3lame -q:a 2 out/line.mp3`. The
engine writes mono 48 kHz; stereo width, reverb and effects are your mix's
work. `--float` writes 32-bit float WAV.

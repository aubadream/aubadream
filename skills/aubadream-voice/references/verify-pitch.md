# Pitch table and picture

Save as `voice/pitch.py` in the project (numpy, scipy, opencv: in the
aubadream venv). Keep the take's JSON when you render
(`... > out/q.take.json`).

```bash
aubadream-voice say q.json -o out/q > out/q.take.json
python voice/pitch.py out/q.take.json 200 out/q.png
```

The number is the voice's `delivery.pitch` (`aubadream-voice voices <name>`).

```python
import json, sys
import cv2
import numpy as np
from scipy.io import wavfile

take = json.load(open(sys.argv[1], encoding="utf-8-sig"))
base = float(sys.argv[2])
rate, x = wavfile.read(take["file"])
x, n = x / 32768, int(.04 * rate)

def semitones(t):  # pitch at t against base, by autocorrelation; None if unvoiced
    a = x[max(int(t * rate) - n // 2, 0):][:n]
    if len(a) < n or a.std() < .003:
        return None
    ac = np.fft.irfft(np.abs(np.fft.rfft(a - a.mean(), 4 * n)) ** 2)
    lo, hi = int(rate / (base * 2.2)), int(rate / (base * .6))
    ac = ac[:hi + 2] / ac[0] / (1 - np.arange(hi + 2) / n)
    peaks = [k for k in range(lo, hi) if ac[k - 1] <= ac[k] >= ac[k + 1]]
    if not peaks or max(ac[k] for k in peaks) < .5:
        return None
    best = max(ac[k] for k in peaks)
    return 12 * np.log2(rate / next(k for k in peaks if ac[k] > .9 * best) / base)

img = np.full((420, 1200, 3), 255, np.uint8)
px = lambda t: int(t / take["duration"] * 1199)
for s in range(-12, 13, 3):  # grid: 12 px a semitone, base in the middle
    cv2.line(img, (0, 210 - 12 * s), (1199, 210 - 12 * s), (220,) * 3 if s else (140,) * 3)
    cv2.putText(img, f"{s:+d}", (2, 208 - 12 * s), 0, .35, (110,) * 3)
for t in np.arange(0, take["duration"], .01):
    if (s := semitones(t)) is not None:
        cv2.circle(img, (px(t), int(210 - 12 * s)), 2, (180, 60, 0), -1)
for p in take["phonemes"]:
    cv2.putText(img, p["ipa"].encode("ascii", "replace").decode(), (px(p["start"]), 412), 0, .35, (0, 0, 0))
    found = [s for t in np.arange(p["start"] + .015, p["end"] - .01, .01) if (s := semitones(t)) is not None]
    if p["kind"] == "vowel" and found:
        k = max(1, len(found) // 3)
        a, b, c = (np.median(v) for v in (found[:k], found, found[-k:]))
        print(f"{p['start']:6.2f} {p['ipa']:3} {p['end'] - p['start']:.2f}s stress {p.get('stress', 0)}  {a:+5.1f} {b:+5.1f} {c:+5.1f} st")
for w in take["words"]:
    cv2.line(img, (px(w["start"]), 20), (px(w["start"]), 395), (0, 150, 0))
cv2.imwrite(sys.argv[3], img)
```

Each vowel line: start, sound, length, stress, pitch at its beginning,
middle and end. For `ty vø œ̃ kaˈfe , u œ̃ ˈte` as a question on `female`
it ended:

```text
  1.28 e   0.26s stress 1   +4.1  +5.0  +5.1 st
```

In the PNG: dots are pitch, green lines word starts, letters along the
bottom the sounds (non-ASCII ones print as `?`). Lower `.003` for very quiet
takes. Songs: pass the note's frequency as base and read each note's offset.

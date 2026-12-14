# Mouths that follow the voice

Ask for the tracks (`--artic`, `artic=`): 17 articulators at 100 Hz, from
the same physical model that made the sound, coarticulation included (lips
round before the "u" arrives). Prefer them to a phoneme table.

| Key | Measured on the female voice | Drawn mouth |
|---|---|---|
| `lipAp` | -0.2 closed (p b m) to 1.9 open (a) | opening; below 0 = lips shut |
| `lipProt` | 0 to 1.35 (o, u, y, ʃ) | rounded, pushed forward |
| `lipWidth` | .2 (o) to 1 (i, a) | wide or narrow |
| `labiodental` | 0 to 1 (f, v) | lower lip under the teeth |
| `jaw` | .3 (u, p, s) to 1.6 (a) | chin drop |
| `ttY`, `ttCurl` | tongue tip height | l, θ, ɹ seen inside the mouth |

## Timing

- Lead the sound by **1 to 2 frames**: read the track at `(f + lead) / ad.FPS` (the film's frame rate, 24 by default).
  Real lips often move before the voice (about 100-300 ms; Chandrasekaran
  et al. 2009, pubmed.ncbi.nlm.nih.gov/19609344, though others find the lead
  varies); animators commonly advance mouths a frame or two.
- Never lose a closure: take the **minimum** `lipAp` across the frame.
- Hold a readable shape 2 frames; in fast speech keep closures, f/v and the
  stressed vowels, drop the rest.
- On a long sung vowel, hold open and let the jaw follow the loudness.

## In a shot (run on a film; EVENTS and setup are both required)

```python
import json
from pathlib import Path
import numpy as np
import aubadream as ad

LEAD = 1


class Shot:
    n = 4 * ad.BAR
    EVENTS = [(10, "line.hello", {}), (80, "line.reply", {})]

    def setup(self) -> None:
        timing = Path("voice/timing.json")
        self.mouth = [("rest", 0.0)] * self.n  # (shape, opening 0-1) per frame
        if not timing.exists():
            return
        start = json.loads(timing.read_text(encoding="utf-8"))["line.hello"]["start"]
        a = json.loads(Path("voice/line.hello.artic.json").read_text())
        rows = np.array(a["frames"])
        ap, prot, lab, wid = (rows[:, a["keys"].index(k)] for k in ("lipAp", "lipProt", "labiodental", "lipWidth"))
        for f in range(self.n):  # this shot starts at film frame 0
            t = (f + LEAD) / ad.FPS - start
            i, j = (round((t + d / ad.FPS) * a["rate"]) for d in (-.5, .5))
            if j <= 0 or i >= len(rows):
                continue
            s = slice(max(i, 0), min(j, len(rows)))
            opening = float(np.clip(ap[s].mean() / 1.9, 0, 1))
            if ap[s].min() < 0:
                self.mouth[f] = ("closed", 0.0)
            elif lab[s].max() > .6:
                self.mouth[f] = ("teeth-on-lip", opening)
            elif prot[s].mean() > .7:
                self.mouth[f] = ("round", opening)
            else:
                shape = "open" if opening > .65 else "wide" if wid[s].mean() > .8 else "mid"
                self.mouth[f] = (shape, opening)

    def frame(self, f: int) -> ad.Screen:
        shape, opening = self.mouth[f]  # draw the mouth from these two
        return ad.Screen()
```

In a plain script, `take.mouth().at(seconds)` returns the same keys.

## Notes

- One take per character: a take's track covers every voice in it; use
  `words[i].voice` to know whose mouth moves if you share one.
- The track's zero is the file's start, not the line's first sound.
- Between lines keep a closed or relaxed mouth, not the track's last pose.
- Check on a contact sheet of every frame of one word, then drawing the
  face: `aubadream-animation`.

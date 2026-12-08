# Verifying motion you cannot see

You see stills, never motion. So you check in four ways, and you still do
not declare success: the user watches the render.

## 1. Strips

```bash
python -m aubadream look <shot>:0-80:10           # an event per bar? each differs from its neighbour
python -m aubadream look <shot>:0-80:4            # the poses and their order
python -m aubadream look <shot>:20-32:1 --width 480   # every frame around a fast action
python -m aubadream still <shot> 26               # one key at full size
```

Open every PNG. Compare neighbours: what moved, by how much, in which
direction? Anything you did not plan (a jump, a hole, a flash, a limb
elsewhere) is a bug. Look for the broken drawing first: a limb off its
joint, a piece drawn in the wrong order, a hand copied.

Twos: neighbouring odd frames are identical; that is expected, not a
freeze.

## 2. Numbers of the picture and the joints

In a scratch script run from the film folder:

```python
import math

import numpy as np
import aubadream as ad

s = ad.shot("hello")                                     # imported, checked, set up once
hand = [s.rig.at(s.rig.alive(f, s.motion, ("hello",), blinking=False), "hand_right", 960, 1000, 1.0)
        for f in range(s.n)]
print([round(math.dist(a, b)) for a, b in zip(hand, hand[1:])])   # the spacing chart of the hand

prev = ad.frame("hello", 0).astype(np.int16)
for f in range(2, s.n, 2):                                # every drawing on twos
    cur = ad.frame("hello", f).astype(np.int16)
    print(f, int((np.abs(cur - prev).max(axis=2) > 24).sum()), end="; ")
    prev = cur
```

Read the spacing chart: slow out, fast middle, slow in; no lone spike you
did not want; no long run of zeros (a dead stretch) and no perfectly equal
steps (a machine). Pixel counts near zero for a bar: nothing happens.
Track the head for a walk's bob, a planted paw for slides.

## 3. Feet: `python -m aubadream.anatomy motion`

Write heel and toe per frame, y up, ground 0, for a side view facing
right:

```python
import json
from pathlib import Path

import aubadream as ad

X, Y, SCALE = 700.0, 960.0, 0.8
s = ad.shot("jump")
rig = s.rig
sole = {}
for side in ("right", "left"):
    pts = rig.hulls["side"][rig.spec.name(f"foot_{side}")]
    sole[f"heel_{side[0]}"] = (side, max(pts, key=lambda p: p[1] - p[0]))   # most down-and-back
    sole[f"toe_{side[0]}"] = (side, max(pts, key=lambda p: p[1] + p[0]))    # most down-and-forward
frames = []
for f in range(40):
    row = {}
    for name, (side, rest) in sole.items():
        x, y = rig.at(s.pose(f), f"foot_{side}", *s.anchor(f), SCALE, rest=rest)   # your pose and anchor
        row[name] = [x, Y - y]
    frames.append(row)
Path("feet.json").write_text(json.dumps({"frames": frames}), encoding="utf-8")
print(rig.height["side"] * rig.k * SCALE)                                    # the stature to pass
```

```bash
python -m aubadream.anatomy motion feet.json --stature 472 --airborne
```

Omit `--airborne` for a walk (a walk always has a foot down). It prints
floating frames, planted feet sliding (over 0.4 % of the stature a frame)
or sinking. The walk of [walk-run.md](walk-run.md) finds none; at another
`STEP` it may list the trailing toe as it peels off (or a heel as it
arrives), still within the 1 % that counts as planted, while the foot
carrying the weight stays put. `"angles"` per joint (`pose.turns`) finds
joints that never move.

## 4. Proportions and the rig

`python -m aubadream.anatomy table`, `masks`, `sheet` for a human figure
(aubadream-creator, `anatomy.md`); `python -m aubadream.rig pose side.sit`
in a dream's folder for one pose.

## Then tell the user

Show the preview render. Name what you verified and the weakest points
you see (a stiff hand, a small face, an even spacing). Never "the
animation looks great": the owner judges it.

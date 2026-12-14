# Worked example: she notices us and waves

A complete 2-bar shot with a being of one soft skin (`aubadream.body`,
[creator's soft-body.md](../../aubadream-creator/references/soft-body.md)):
no joint, ring or seam in any drawing, nothing to download. Save as
`shots/hello.py` in a film folder, then `python -m aubadream look
hello:0-80:4` and stills at 14, 22, 26, 36, 70.

## Exposure sheet

| Frames | Action | Principle |
|---|---|---|
| 0-8 | stands, weight on one leg | hold |
| 10 | eyes widen, brows up, mouth opens | eyes lead |
| 8-18 | head lifts and turns to us | head follows, eased |
| 18-22 | chest bends, arm swings back | anticipation |
| 22-26 | arm flies up past the pose | fast, overshoot |
| 26-30 | settles into the wave, smiles | settle |
| 36, 42, 48, 54 | forearm out, in, out, in | counter motion |
| 56-60 | blink | on twos |
| 66-76 | arm falls back to rest | ease |
| all | the hair swings from the motion | secondary |

## The shot

```python
import math

import aubadream as ad
from aubadream import body

SIZE, GROUND, X = 1300, 1030, 960
SHADOW = """float d = length((p - c) / vec2(150.0, 22.0));
float a = 0.22 * smoothstep(1.0, 0.55, d);
return vec4(0.0, 0.0, 0.0, a);"""


def wall():
    import numpy as np

    back = np.empty((ad.H, ad.W, 3), np.float32)
    back[:] = ad.rgb("#efe6d8")
    back[GROUND - 40:] = ad.rgb("#d9cbb0")
    return back


class Shot:
    n = 2 * ad.BAR
    EVENTS: list[ad.Event] = [(8, "notice", {}), (26, "wave", {}), (66, "drop", {})]

    def setup(self) -> None:
        self.back = ad.cache("wall", wall)
        build = body.Build()
        sk = body.Skel(build)
        kit = body.shirt(1) + body.trousers(2) + body.boots(3, .3) + body.hair(sk, "bob")
        fig = kit.figure(build, body.Look(colors={"upper": "#c2452f"}))

        stand = body.stand(sk, "R")
        seen = body.stand(sk, "R")
        seen.look(nod=-4, turn=8)
        dip = body.stand(sk, "R")
        dip.set("sh_R", flex=-25, abd=12).set("el_R", flex=35)
        dip.spine(bend=6)
        dip.look(nod=3)

        def wave(elbow: float, out: float = 80.0) -> body.Pose:
            p = body.stand(sk, "R")
            p.set("sh_R", abd=out, twist=85).set("el_R", flex=elbow)  # twisted out: the forearm up
            p.hand("R", "open")
            p.look(tilt=-5)
            return p

        up, down, over = wave(100), wave(65), wave(90, 96)
        line = body.Timeline(sk, [(0, stand), (8, stand), (18, seen), (22, dip), (26, over), (30, up), (36, down),
                                  (42, up), (48, down), (54, up), (66, up), (76, stand), (80, stand)])

        def pose(f: int) -> body.Resolved:
            blink = body.track([(56, 0), (58, 1), (60, 0)], f) if 56 <= f <= 60 else 0.0
            eyes, brows, mouth = ("wide", "raised", "o") if 10 <= f < 26 else ("open", "neutral", "smile")
            if f < 10:
                mouth = "rest"
            return body.express(line.at(f), eyes=eyes, brows=brows, mouth=mouth, blink=blink)

        sim = body.ChainSim(fig.chains)
        drawn = body.frames(fig, pose, self.n, SIZE, lambda f: 15.0, step=2, chains=sim)
        self.cels = [(ad.cache(f"wave{f}", lambda p=piece: ad.piece(p)), x, y)
                     for f, (piece, x, y) in enumerate(drawn) if f % 2 == 0]

    def frame(self, f: int) -> ad.Screen:
        plate, x, y = self.cels[f // 2]
        im = ad.Screen()
        im.layer(self.back)
        im.layer(ad.Shader(SHADOW, c=(float(X), float(GROUND))))
        im.layer(plate.at(X - SIZE / 2 + x, GROUND - body.ground_px(SIZE) + y))
        return im
```

## What to check

- A raised arm: nothing sticks out under it, the hand stays clear of the face.
- Each hand has a thumb and four fingers, open while waving.
- The weakness to say to the user: the face is plain at this size; a closer
  framing or a painted face (`body.Look`) would carry the acting.

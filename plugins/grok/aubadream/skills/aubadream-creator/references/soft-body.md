# A being: one soft skin over muscles and bones

A living being (a person, an animal, a creature) is a skeleton, muscles
hung on its bones and **one soft skin** over all: no joint, ring, plate or
seam ever shows. So it is never drawn as a cut-out of jointed pieces: not
`ad.Rig.draw`, not plates turned about pivots, not capsules drawn one by
one. `ad.Rig` ([rigs.md](rigs.md)) is for what really is built of pieces: a
lamp arm, a crane, a robot, a vehicle, or a jointed puppet the user asks
for.

A person is built with `aubadream.body`, nothing to download: every muscle,
garment and hair in one smooth union, ray-marched on the GPU.

## Build, dress, colour

```python
from aubadream import body

build = body.Build(legs=1.02, muscle=1.1)   # factors, 1.0 a real adult
sk = body.Skel(build)                       # the wardrobe is cut on it
kit = body.shirt(1) + body.trousers(2) + body.boots(3, .3) + body.hair(sk, "short")
fig = kit.figure(build, body.Look(colors={"upper": "#c2452f"}))
```

Proportions are measured, not guessed ([anatomy.md](anatomy.md)): a child is
`Build(scale=.64, head=1.3, legs=.84)`, a giant `Build(scale=1.2, muscle=1.5,
fat=1.5)`. Clothes, hair, hats and your own style:
[soft-body-look.md](soft-body-look.md). All names: `python -m pydoc
aubadream.body`.

## Pose

```python
p = body.stand(sk, "R")                      # weight on one leg
p.set("sh_L", flex=30, abd=20); p.set("el_L", flex=60)   # degrees
p.look(nod=5, turn=-20, tilt=3); p.spine(bend=10, turn=-8)
p.touch(sk, "R", "chin", off=(-10, 36, 8), hint=(-.8, 1, -.2))  # last
res = body.solve(fig.sk, p)
res = body.express(res, eyes="wide", brows="raised", mouth="o", jaw=10)
```

Units: y down, ground 960, x toward the being's left, z its front, an adult
830 tall. L and R are the being's own; angles stay inside a person's ranges
(joints: `pelvis spine_l spine_t neck head`, `clav_ sh_ el_ wr_ hip_ kn_ an_
ball_` + L or R). Also: `reach(side, point, hint)` a wrist anywhere,
`plant(side, x, z)` a sole flat on the ground, `hand(side, "fist")` (open
relaxed point grip palm pinch), `mix(other, t)`.

`touch` puts the middle of the palm on a landmark of the body as posed so far
(chin mouth nose cheek ear eye forehead temple neck chest heart belly waist
hip thigh knee shoulder back belt pocket). For fingers on a chin aim lower
(`off`), and always give a `hint` (the elbow bends toward it): without one an
elbow can go where nobody's would.

## Draw in setup(), lay in frame(f)

A walk crossing the frame, the planted foot still:

```python
import numpy as np

import aubadream as ad
from aubadream import body
from aubadream.comp import over

SIZE, CYCLE, SPEED, GROUND, START = 900, 28, 18.0, 990, 420


def wall() -> np.ndarray:
    back = np.empty((ad.H, ad.W, 3), np.float32)
    back[:] = ad.rgb("#eee5d4")
    back[940:] = ad.rgb("#d6c6a8")
    return back


class Shot:
    n = 2 * ad.BAR
    EVENTS: list[ad.Event] = []

    def setup(self) -> None:
        self.back = ad.cache("wall", wall)
        sk = body.Skel(body.Build())
        kit = body.shirt(1) + body.trousers(2) + body.boots(3, .3) + body.hair(sk, "short")
        fig = kit.figure(body.Build())

        def pose(f: int) -> body.Resolved:
            return body.solve(fig.sk, body.walk(fig.sk, f / CYCLE, speed=SPEED, cycle=CYCLE))

        # every drawing at once, on twos; yaw 90: profile, facing right
        sim = body.ChainSim(fig.chains)  # hair and cloth that swing
        drawn = body.frames(fig, pose, self.n, SIZE, lambda f: 90.0, step=2, chains=sim)
        self.cels = [(ad.cache(f"walk{f}", lambda p=piece: ad.piece(p)), x, y)
                     for f, (piece, x, y) in enumerate(drawn) if f % 2 == 0]

    def frame(self, f: int) -> ad.Screen:
        plate, x, y = self.cels[f // 2]
        travel = SPEED * body.unit_px(SIZE) * (f - f % 2)  # as far as the stance foot slides back
        return over(ad.Screen(), self.back,
                    plate.at(START + travel - SIZE / 2 + x, GROUND - body.ground_px(SIZE) + y))
```

`frames` cuts each drawing to the body and gives where it sat. One drawing is
`body.picture(fig, res, size, yaw, pitch)` (yaw 0 faces us, 90 right, -90
left, 180 back). Both work in `setup()` only. A contact shadow under the
feet keeps the being on its ground.

## Acting

```python
line = body.Timeline(sk, [(12, rest), (24, think), (44, think), (54, point)])
res = body.express(line.at(f), mouth="m", gaze=(-.6, -.4), blink=0)
```

`rest`, `think`, `point` are poses, blended joint by joint, the hands' curls
with them. A move takes the frames between its keys;
`body.track([(0, 0), (20, 40)], f)` keys a number (a view that turns).
`frames(..., push_at=f -> (x, y, z))` gives hair the body's acceleration so
it lags. The animation craft's frames, eases, lags and arm paths hold: key
them as poses of this body.

Look at a raised arm from 0 to 170 degrees before using it: nothing may
stick out under it (a line runs from the upper arm to the flank) and the
shoulder rises with it (`p.set("clav_R", up=15)`). Hands: the row of
fingers no wider than the palm, the middle finger about two thirds of it.

`aubadream.body` builds people. An animal or a creature needs its own bones
and muscles in one union of its own, and no seam there either.

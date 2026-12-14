# Speed and impact

The verbs: `from aubadream.kit import smear, speedlines, impact, flash,
shake, shockwave, trails` (`python -m pydoc aubadream.kit`; aubadream-creator,
`kit.md`). They are accents: one frame too many and they read as a bug.

## A hit, frame by frame (contact at HIT)

| Frame | What |
|---|---|
| HIT-12..HIT-6 | anticipation: wind back, slow |
| HIT-6..HIT-1 | acceleration: `ad.ease_in`, spacing growing |
| HIT-2..HIT-1 | smear or doubles, speed lines toward the point |
| HIT, HIT+1 | impact frames, contact squash |
| HIT+2..HIT+4 | flash fading; shockwave starts; shake decays over 8-12 f |
| HIT+5..HIT+11 | stretch back, overshoot, settle; dust leaves ([elements.md](elements.md)) |

A heavier hit holds the contact drawing 2-4 f (hit stop) before the
recoil.

## Smears (1-2 frames, on ones)

For a shape you own (a ball, a blade, a prop), a smear drawing made in
`setup()`, motion given as (dx, dy) in the movement's direction; the trail
is drawn behind. `grow=True` makes room for the trail and keeps the centre
(`.pose` lands the same; an `.at` top-left moves back by |dx|, |dy|).
Without it the trail is cut at the layer's edges (a layer smaller than the
screen warns). For speed on a whole moving shape, prefer the shot's motion
blur and `ad.Strokes` trails ([strokes-blur.md](strokes-blur.md)).

```python
self.streak = ad.cache("streak", lambda: smear(dot(90, "#c8452f"), 0.0, 180.0, n=24, grow=True))   # moving down
...
im.layer((self.streak if HIT - 2 <= f < HIT else self.ball).pose(600, y))
```

(`dot(r, color)` is any setup painter of a disc centred on its layer.)

## Doubles on a rig

A bone is never stretched. For a fast arm, draw ghosts of the arm alone
from the previous frames, before the figure:

```python
arm = set(self.rig.chain("arm_right", "hand_right"))
hidden = {b: "none" for b in self.rig.spec.bones if b not in arm}
for back, k in ((2, 0.2), (1, 0.4)):
    self.rig.draw(im, self.pose(f - back).swapped(hidden), x, y, SCALE, k=k)
```

On the fast frames only (1-2).

## Impact frames and flash

Anime's impact frames: 1-3 frames of stark two-tone, often inverted.
`impact` plugs into the finish:

```python
return ad.finish(im, f, **impact(f, HIT, frames=2), **flash(f, HIT + 2, frames=3, k=0.6))
```

One finish call per frame. Keep flashes short and few: repeated flashing
is a seizure risk (WCAG: no more than three a second).

## Speed lines

`speedlines(x, y, f, n=120, inner=420, density=0.25)` converge on (x, y)
leaving a clear radius `inner`; they boil on twos. Show them 4-12 f
around the action, aimed at where it goes. Straight parallel lines
behind a runner: a few long thin shapes moving fast on ones.

## Shake and shockwave

```python
dx, dy = shake(f, HIT, amp=18, decay=4)      # offsets: move the objects or the ground
im = add(im, shockwave(f, HIT, 600, 860))    # a ring of light, added: lost on a light ground
# on a light ground, lay a dark ring over instead:
# im = over(im, shockwave(f, HIT, 600, 860, color="#1b1512"))
```

Shake the objects by default. A heavy hit that moves the whole world may
kick the camera: `shaken(cam, f, HIT)` (aubadream-motion owns the camera).

## Ghost trails

`trails(im, f, lambda t: self.ball.pose(x_of(t), y_of(t)), n=4, step=1)`
lays fainter past positions: for energy balls, light, fast spins. Not on a
character's whole body.

Sources: sakuga practice of impact frames of 1-3 frames and smears of 1-2
(particlefx.studio guide; arhfoundation.org "Impact frames").

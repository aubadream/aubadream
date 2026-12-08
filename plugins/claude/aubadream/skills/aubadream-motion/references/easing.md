# Easing and duration: which curve for which intent

Nothing real starts or stops instantly. The curve says what the object is:
heavy, eager, snappy, tired. Custom curves and springs: [curves.md](curves.md).

## One move: `ad.kf`, or `tween`

`ad.kf(f, [(f0, a), (f1, b)], ease)` works with every ease; `overshoot`
and the curves of [curves.md](curves.md) pass the key and come back. For
staggered pieces a one-move helper at the film's root reads well:

```python
# tween.py
from aubadream.keys import snap


def tween(f, f0, f1, a, b, ease=snap):
    """a until f0, eased to b at f1, then b. Safe with eases that overshoot."""
    if f <= f0:
        return a
    if f >= f1:
        return b
    return a + (b - a) * ease((f - f0) / (f1 - f0))
```

`ad.kf` is right for several keys under one ease, holds and hand-set
sheets. Tuples with `tween`: once per component.

## The kit's eases (`aubadream.keys`)

Value reached at 20 / 50 / 80 % of the time:

| Ease | 20 / 50 / 80 % | Character |
|---|---|---|
| `linear` | .20 / .50 / .80 | mechanical: counters, constant drift, rotation |
| `ease_in` | .04 / .25 / .64 | leaves, falls, accelerates into a hit |
| `ease_out` | .36 / .75 / .96 | gentle arrival |
| `smooth` | .10 / .50 / .90 | from rest to rest: moves, morphs |
| `snap` | .59 / .94 / 1.0 | decisive arrival: the default entrance |
| `overshoot` | .71 / 1.09 / 1.05 | pop, playful: passes by 10 % and returns |

## Intent to curve to frames (24 fps; 1 frame = 42 ms)

| Intent | Curve | Frames |
|---|---|---|
| element enters (default) | `snap` | 6 to 12 |
| element leaves | `ease_in` | 4 to 8 (exits shorter than entries) |
| moves from A to B, both on screen | `smooth` | 8 to 14 |
| large move, full frame, push | `smooth` or `glide` | 10 to 16 |
| playful pop, sticker, button | `overshoot` | 8 to 12 |
| settles like a physical thing | `spring(0.55, 1.5)` | 12 to 18 |
| slam, drop, impact | `ease_in` into contact | 4 to 6, then recoil |
| opacity | `linear` or `ease_out` | 3 to 6 |
| colour change | `linear` | 4 to 8 |
| shape morph | `smooth` | 8 to 16 |
| bar grows, line draws | `snap` | 10 to 16 |
| counter rolls | `ease_out` | 12 to 24 |
| ambient drift behind a hold | `linear` | the whole shot, slow |
| camera move, only if asked | `smooth` | a bar or more |

Text has its own limits: entry 6 to 14 frames, still 24+
(aubadream-creator, `references/timing.md`).

## From web and app standards

Material 3 tokens (github.com/material-components/material-web,
`tokens/.../_md-sys-motion.scss`) run 50 to 1000 ms. In frames: 100 ms = 2,
200 = 5, 300 = 7, 400 = 10, 500 = 12, 700 = 17. Its rule of thumb carries
over: small changes short, large surfaces longer; **decelerate** on enter,
**accelerate** on exit, **standard** for moves that stay on screen.

## Size, distance, weight

- Bigger or farther travel: more frames, but never in proportion. 100 px:
  6 f; 500 px: 10 f; across the frame: 14 f.
- Heavy things: longer ease in, little overshoot, a short shake on landing.
  Light things: fast start, long soft settle.
- A fast move over more than about 120 px in one frame strobes: add
  `trails` or a smear drawing (aubadream-creator, `references/kit.md`).
- Never `linear` for something that starts or stops in view. Never the
  same curve and length on everything: vary by role.
- A move under 4 frames reads as a cut; over 16 reads as slow, except one
  big move of a bar.

## Anticipation and settle

A strong move starts with a small move the other way (about 10 to 20 % of
the distance, 3 to 6 frames), then goes, then overshoots or squashes, then
settles ([choreography.md](choreography.md)).

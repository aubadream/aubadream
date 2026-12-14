# Curves: cubic bezier and spring

An ease is any function `t (0..1) -> value`, 0 at 0 and 1 at 1. The kit makes
both of these; pass them to `ad.tween`, `ad.kf` or `ad.path`
([easing.md](easing.md)).

```python
enter = ad.bezier(0.05, 0.7, 0.1, 1.0)   # Material 3 emphasized decelerate
leave = ad.bezier(0.3, 0.0, 0.8, 0.15)   # Material 3 emphasized accelerate
move = ad.bezier(0.2, 0.0, 0.0, 1.0)     # Material 3 standard
glide = ad.bezier(0.65, 0.0, 0.35, 1.0)  # ease in and out, cubic
expo = ad.bezier(0.16, 1.0, 0.3, 1.0)    # ease out, exponential
back = ad.bezier(0.34, 1.56, 0.64, 1.0)  # ease out with overshoot

y = ad.tween(f, 10, 24, 900.0, 420.0, ease=ad.spring(0.55, 1.5))
```

`ad.bezier(x1, y1, x2, y2)` is CSS `cubic-bezier`; `ad.spring(zeta, cycles)`
a damped spring from 0 to 1 that lands exactly on the last frame (`zeta` 1:
no overshoot; 0.4: bouncy; `cycles`: swings within the move). Material
values: material-web motion tokens; the cubic, exponential and back values
are the common easings.net set.

## What they do

| Curve | Value at 20 / 50 / 80 % | Peak | Use |
|---|---|---|---|
| `enter` | .78 / .95 / .99 | 1 | premium UI entrance: lands 90 % in a third of the time |
| `leave` | .02 / .15 / .48 | 1 | exit that gathers speed |
| `move` | .50 / .88 / .98 | 1 | repositioning |
| `glide` | .04 / .50 / .96 | 1 | cinematic from rest to rest |
| `expo` | .75 / .97 / 1.0 | 1 | very fast reveal, long tail |
| `back` | .70 / 1.09 / 1.04 | 1.10 | pop |
| `ad.spring(0.4, 2)` | bouncy | 1.25 | toy, jelly, a sticker slapped |
| `ad.spring(0.55, 1.5)` | one clear overshoot | 1.13 | default physical settle |
| `ad.spring(0.7, 1)` | barely | 1.04 | soft weight |

With long tails (`enter`, `expo`) the visible move is over early: give them
2 to 4 more frames than `snap`.

## Springs with memory

The ease is a fixed curve for a move whose target is known. For a follower of
a moving target (a tag trailing a pointer, a pendulum), use `ad.settle` with
`ad.spring(state, target)` (aubadream-creator, `references/kit-setup.md`):
`frame(f)` stays pure.

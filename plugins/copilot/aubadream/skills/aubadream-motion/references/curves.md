# Curves the kit lacks: cubic bezier and spring

An ease is any function `t (0..1) -> value`, 0 at 0 and 1 at 1. Put this at
the film's root and pass the result to `tween` ([easing.md](easing.md)).

```python
# curves.py
import math


def bezier(x1, y1, x2, y2):
    """CSS cubic-bezier(x1, y1, x2, y2) as an ease."""
    def at(u, a, b):
        return 3 * (1 - u) ** 2 * u * a + 3 * (1 - u) * u * u * b + u**3

    def ease(t):
        if t <= 0.0 or t >= 1.0:
            return min(max(t, 0.0), 1.0)
        lo, hi = 0.0, 1.0
        for _ in range(30):
            mid = (lo + hi) / 2
            lo, hi = (mid, hi) if at(mid, x1, x2) < t else (lo, mid)
        return at((lo + hi) / 2, y1, y2)

    return ease


def spring(zeta=0.55, cycles=1.5):
    """A damped spring from 0 to 1. zeta 1: no overshoot; 0.4: bouncy.
    cycles: oscillations within the move."""
    w = 2 * math.pi * cycles

    def raw(t):
        if zeta >= 1.0:
            return 1 - math.exp(-w * t) * (1 + w * t)
        wd = w * math.sqrt(1 - zeta * zeta)
        swing = math.cos(wd * t) + zeta * w / wd * math.sin(wd * t)
        return 1 - math.exp(-zeta * w * t) * swing

    end = raw(1.0)

    def ease(t):
        if t <= 0.0 or t >= 1.0:
            return min(max(t, 0.0), 1.0)
        return raw(t) + (1 - end) * t  # no jump on the last frame

    return ease


enter = bezier(0.05, 0.7, 0.1, 1.0)   # Material 3 emphasized decelerate
leave = bezier(0.3, 0.0, 0.8, 0.15)   # Material 3 emphasized accelerate
move = bezier(0.2, 0.0, 0.0, 1.0)     # Material 3 standard
glide = bezier(0.65, 0.0, 0.35, 1.0)  # ease in and out, cubic
expo = bezier(0.16, 1.0, 0.3, 1.0)    # ease out, exponential
back = bezier(0.34, 1.56, 0.64, 1.0)  # ease out with overshoot
```

Material values: material-web motion tokens. The cubic, exponential and
back values are the common easings.net set.

## What they do

| Curve | Value at 20 / 50 / 80 % | Peak | Use |
|---|---|---|---|
| `enter` | .78 / .95 / .99 | 1 | premium UI entrance: lands 90 % in a third of the time |
| `leave` | .02 / .15 / .48 | 1 | exit that gathers speed |
| `move` | .50 / .88 / .98 | 1 | repositioning |
| `glide` | .04 / .50 / .96 | 1 | cinematic from rest to rest |
| `expo` | .75 / .97 / 1.0 | 1 | very fast reveal, long tail |
| `back` | .70 / 1.09 / 1.04 | 1.10 | pop |
| `spring(0.4, 2)` | bouncy | 1.25 | toy, jelly, a sticker slapped |
| `spring(0.55, 1.5)` | one clear overshoot | 1.13 | default physical settle |
| `spring(0.7, 1)` | barely | 1.04 | soft weight |

With long tails (`enter`, `expo`) the visible move is over early: give them
2 to 4 more frames than `snap`.

## Springs with memory

`spring()` above is a fixed curve for a move whose target is known. For a
follower of a moving target (a tag trailing a pointer, a pendulum), use the
kit's `ad.settle` with `ad.spring` (aubadream-creator,
`references/kit-setup.md`): `frame(f)` stays pure.

# Timing and spacing

Timing is how many frames a move takes. Spacing is how far it goes on
each of them. Spacing is what reads as weight, force and life; equal
steps everywhere read as a machine.

## Spacing charts of the kit's eases

A move of 0 to 100 in 8 frames (`ad.kf(f, [(0, 0.), (8, 100.)], ease)`):
position per frame.

| Ease | f0..f8 | Reads as |
|---|---|---|
| `ad.linear` | 0 12 25 38 50 62 75 88 100 | machine, conveyor; cycles' belts only |
| `ad.ease_in` | 0 2 6 14 25 39 56 77 100 | falling, charging into a hit (t*t: free fall) |
| `ad.ease_out` | 0 23 44 61 75 86 94 98 100 | thrown, arriving, rising to an apex |
| `ad.smooth` | 0 4 16 32 50 68 84 96 100 | the default between two held poses |
| `ad.snap` | 0 41 68 85 94 98 100 100 100 | a pop, a take, a startle |

Favouring: a drawing close to one key and far from the other "favours" it.
`ease_out` favours the end (many drawings near it); `ease_in` the start.

## Overshoot: an ease or a key

`ad.overshoot` passes its target (up to 1.099 at t 0.6) and comes back, in
every segment it eases. For anticipation and a settle in your own sizes,
key them:

```python
x = ad.kf(f, [(0, 400.0), (6, 380.0), (14, 920.0), (18, 890.0), (22, 900.0)], ad.smooth)
#            rest      anticipation  overshoot     back         at rest
```

On a rig, `rig.key(f, keys, ad.overshoot)` passes the pose too (turns
extrapolate). An explicit overshoot pose is clearer:
`over = rest.lerp(target, 1.1)`.

## Ones, twos, threes

| Hold each drawing | Use |
|---|---|
| 1 frame (ones) | travel across the screen, camera-locked walks, fast action, falls, smears, impacts, simulations |
| 2 (twos, `ad.ons(f, 2)`) | default for acting, gestures, hand-drawn feel |
| 3 (threes, `ad.ons(f, 3)`) | anime acting, talking mouths, slow subtle moves |
| 4+ | holds, limited style ([limited.md](limited.md)) |

- Key on even frames when on twos, so no key falls between drawings.
- A fast move on twos strobes: switch to ones for those frames:
  `g = f if 20 <= f < 28 else ad.ons(f, 2)`.
- A walk that travels: one `f` for pose and travel (`rig.walk(g, ...)`);
  a pose on twos with travel on ones slides the planted foot.

## Hand-set sheets

For exact timing, say each frame:

```python
sy = {20: .55, 21: .55, 22: .8, 23: 1.15, 24: 1.1, 25: .95}.get(f, 1.0)   # a contact squash
eye = {56: "half", 58: "closed", 60: "half"}.get(ad.ons(f, 2))
```

## Springs: settle with weight

For what follows something else (a hanging tag, an antenna, a held prop),
`ad.settle`. Start it at rest on the target of its first frame:

```python
def target(t: float) -> float:
    return ad.kf(t, [(0, 400.0), (10, 900.0)])

def step(s: ad.Spring, t: int, dt: float) -> ad.Spring:
    return ad.spring(s, target(t), k=120, damping=9, dt=dt)

x = ad.settle(f, lambda t: ad.Spring.rest(target(t)), step).x
```

For a target that jumps at once (the step above takes 10 f):

| Feel | k, damping | Peak (% of the jump) | Within 3 % after |
|---|---|---|---|
| snappy UI-like | 300, 18 | 106 % at f4 | 6 f |
| hair, ears | 120, 9 | 121 % at f6 | 15 f |
| cloth, tail | 80, 6 | 131 % at f8 | 20 f |
| heavy, no bounce | 40, 12 | none | 21 f |
| jelly | 200, 6 | 149 % at f5 | 22 f |
| antenna | 400, 8 | 156 % at f3 | 18 f |

`settle` restarts 26 frames back: a spring slower than that (low k, low
damping) needs `warm=60` or an `ad.bake`.

## Rhythm

Vary: slow anticipation, fast action, a stop, a long settle. Two moves of
the same length and size in a row read as mechanical (cycles excepted).
Land accents on beats (`f % ad.BEAT == 0`) and date them in `EVENTS`
(their sounds: the aubadream-music skill).

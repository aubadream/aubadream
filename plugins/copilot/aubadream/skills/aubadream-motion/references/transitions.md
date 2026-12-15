# Transitions: which one, when

**The cut is the default**: 0 frames, on a bar. A transition is a sentence
of its own; use one when it says something, and at most one or two kinds in
a film.

| Say | Transition | Frames |
|---|---|---|
| next fact, same world | cut | 0 |
| these two are alike | match cut: same shape, place or motion | 0 |
| energy, speed | whip or zoom | 4 to 10 |
| next item in a series | push or slide | 6 to 14 |
| a designed reveal | slats, wipe, iris, morph | 6 to 24 |
| time passed | show it passing: a hand on a dial, the light crossing the room, the same thing grown or worn | a shot of its own |
| a chapter ends, a new place | a designed transition that carries one object over | 8 to 24 |

**No flash, no cross dissolve, no fade through black or white**, to change
shot or to end: the user reads them as the cheap way
([short-way.md](short-way.md)). `check` faults them and `master` refuses the
film. A film whose brief asks for one says so in the shot that receives it:
`meant = [(first, end)]` covering its frames.

On footage the whip, zoom, spin, punch and match cut are declared between
clips and blur by their own motion: aubadream-creator `references/edit.md`.

Durations: aubadream-creator `references/timing.md`. A transition made as
an animation of its own is one bar: never two.

## Between two live shots: the engine's transitions

2D or 3D, both shots keep moving. Name the transition between them in
`film.py`:

```python
# film.py
FILM = ad.film("a", ad.transition("Cube", 16), "b", "c")
```

It plays over the first 16 frames of `b` while `a` goes on (`a.frame(f)` is
asked `f = n, n + 1, ...`: it must still draw, holding its last drawing).
Length, bars and `EVENTS` do not change; give the incoming shot an event for
its sound. Built in: `DirectionalWipe`, `Directional` (a push),
`CircleOpen`, `CrossZoom`, `Swap`, `Cube`, `Doorway`, and `Fade`, a
dissolve: refused as above. So are `CrossZoom` and any `glsl=` that is a plain
mix of the two pictures: `check` reads them as dissolves, `meant` where asked for. Parameters by name
(`ad.transition("DirectionalWipe", 12, direction=(1.0, 0.0))`), `ease=`
(smooth by default). Any transition of gl-transitions that takes numbers
only (not a texture), or your own written to its spec, as `glsl=` (`vec4 transition(vec2 uv)`, `getFromColor`,
`getToColor`, `progress`, `ratio`).

## Inside one shot

For paintings of your own, put both in a module at the film's root (say
`art.py`) and let the **incoming** shot draw the old one during its first
frames. Share plates with the same cache key. Start the change so it
**lands on the beat**; give it an `EVENTS` entry.

In the snippets, `self.a`, `self.b` are full-frame plates; `tween` is
`ad.tween`, `glide` is `ad.bezier(0.65, 0.0, 0.35, 1.0)`, `smooth` comes
from `aubadream.keys`.

```python
# in frame(f): push, B shoves A out to the left, 10 frames
x = tween(f, 0, 10, 0.0, 1.0, glide)
im = ad.Screen()
if x < 1.0:
    im.layer(self.a.at(-ad.W * x, 0))
if x > 0.0:
    im.layer(self.b.at(ad.W * (1 - x), 0))
```

```python
# in setup(): slats cut from the painting page_b() returns (H x W x 4)
art = page_b()
self.slats = [ad.cache(f"slat-{i}", lambda i=i: art[i * 180:(i + 1) * 180]) for i in range(6)]
```

```python
# in frame(f): six slats from alternating sides over A, 2 frames apart
im = over(self.a)
for i, slat in enumerate(self.slats):
    if f > 2 * i:
        s = tween(f, 2 * i, 2 * i + 8, 1.0, 0.0)
        im.layer(slat.at((1 if i % 2 == 0 else -1) * ad.W * s, 180 * i))
```

```python
# in frame(f): a colour band sweeps across; the swap hides under it at 6
x = tween(f, 0, 12, -2200.0, 2200.0, smooth)
im = over(self.a if f < 6 else self.b)
im = over(im, ad.Shader("return vec4(col, 1.0);", rect=(x - 200, 0, 2320, 1080), col="#ffb454"))
```

```python
# in setup(): whip pan, smeared drawings of A and B (H x W x 4 layers)
self.wa = ad.cache("whip-a", lambda: smear(page_a(), -260, 0, n=40))
self.wb = ad.cache("whip-b", lambda: smear(page_b(), -260, 0, n=40))
```

```python
# in frame(f): 8 frames of blur, then B sharp
x = tween(f, 0, 8, 0.0, 1.0, glide)
if x < 0.98:
    im = ad.Screen()
    im.layer(self.wa.at(-ad.W * x, 0)).layer(self.wb.at(ad.W * (1 - x), 0))
else:
    im = over(self.b)
```

`smear(layer, dx, dy, n)` is `aubadream.kit.smear`, in `setup()` only:
`(dx, dy)` is the direction of motion (negative `dx`: moving left); a small
`n` shows as stacked ghosts.

## Checks

Look at **every** frame of a transition (`look shot:0-16:1`): no black
hole, no gap at an edge, both pictures readable at the ends, nothing
popping on the last frame. Never fade to black between two ideas.

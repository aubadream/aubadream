# Strokes, dots and motion blur for animation

Drawn lines, dots and the camera's shutter are the engine's: never write a
renderer, a trail pass or a blur of your own (aubadream-creator,
`engine.md`). Here is what each is for in animation, with the API names.

## `ad.Strokes`: lines that grow, trail or swing

Built in `setup()`, laid in `frame(f)`, drawn as far as `reveal` 0..1:

```python
self.arc = ad.Strokes()
self.arc.line(ad.bezier((300, 800), (500, 200), (900, 150), (1300, 700)), 6, "#f2e8d0",
              alpha=.8, taper=(0.0, .6))            # thin to a point at its tail
im.layer(self.arc.show(ad.tween(f, 20, 28)))        # grows with the ball
```

| For | How |
|---|---|
| speed lines, a swoosh behind a swing | a tapered stroke (`taper=(0, .5)`), revealed with the move, 2-6 f, then gone |
| the arc of a throw or a jump | the closed-form path as points; `show(reveal)` follows the object, a faint path 6-10 f behind |
| a line that draws itself (a scribble, a path) | `reveal` from `ad.tween`; `when=(a, b)` gives each stroke its own window |
| a stroke made of what moves (a tail, a rope, a ribbon) | built in `frame(f)` from the points you compute (the chain's positions); it is sent for that frame |

`show(reveal, dx=, dy=, scale=, angle=, pivot=, width=)` also moves, scales
and turns the whole set about its middle (`pivot` to change it): a ring
that swells is `scale`, not a new stroke. Strokes of one colour merge (no
bead at the joints). A hand-drawn feel is boiling: rebuild the set on twos
(`ad.ons(f, 2)`), not one smooth line on ones.

## `ad.Points`: dust, sparks, embers, drops

```python
self.dust = ad.Points()
self.dust.dots(xy, r=radii, color="#d9cbb0", alpha=.7, soft=.5)    # xy: n x 2, in setup()
im.layer(self.dust.show(ad.tween(f, 0, 14)))                      # appear in turn, or `at=` each
```

Puffs, sparks and splash drops ([elements.md](elements.md)) are `Points`:
radii, `alpha` and `at` one for all or one each; `soft` 0 a hard disc, 1 a
halo; `mode="add"` on the layer for light. Particles whose places you
compute (`aubadream.matter.debris`) are built inside `frame(f)`: the set is
sent for that frame. `show(dx=, dy=, size=, alpha=)` moves the whole set,
scales radii, fades it: one call for a puff that grows and thins.

## Motion blur: the shot's shutter

```python
class Shot:
    shutter = .5                       # the share of a frame the shutter is open (0: off)
    def samples(self, f: int) -> int:  # instants averaged; default 8
        return 8 if 20 <= f < 44 else 1
    def frame(self, f: float) -> ad.Screen: ...
```

A film camera's shutter is `.5`. `frame(f)` is then asked at several `f`
from `f` forward (a float; `int(f)` is the frame): keys, eases, `ad.tween`
and rigs take it. **What you hold on twos must not blur into the frame
before**: read a drawing sheet or a list at `ad.ons(f, 2)` (an int), a
`bake` at `int(f)`.

- Blur what crosses more than about 40 px a frame (a throw, a whip, a fall):
  the eye reads speed from it. A walk, an acting hold and a face stay
  sharp: `samples` 1 there, so the frame costs nothing.
- Blur replaces a smear on a moving whole; a **smear drawing** is still the
  look of anime on ones: 1-2 frames ([effects.md](effects.md)). Never both
  on the same frame.
- Cost: `samples` times the frame. Choose the frames, not the whole shot.
- Check by looking: `look <shot>:20-30:1` and see the trail follow the
  motion and stop where it stops (no blur on the held contact frame).

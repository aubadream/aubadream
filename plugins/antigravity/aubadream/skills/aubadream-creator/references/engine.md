# Staying in the engine: what films used to build by hand

Drawing each frame on the CPU, lines and dots, motion blur, 2D shapes. Do
not write your own renderer, post pass or blur for these. A new finish
setting (shake, split, fade, bars): [kit.md](kit.md); `ad.tween`,
`ad.bezier`, `ad.spring`: [kit-setup.md](kit-setup.md).

## `draw(f, cel)`: a frame drawn by the CPU

For what a shader, strokes or plates do not do: a drawing that changes shape
on every frame (a morph, cairo gradients along a path, a live diagram).

```python
class Shot:
    def draw(self, f: int, cel: ad.Cel) -> None:      # each frame, on the CPU
        cel.ctx.arc(960, 540, 40 + 3 * f, 0, 6.2832)
        cel.paint("#f2c49b").shade("#c98b6b", 14, -10).ink(4)

    def frame(self, f: int) -> ad.Screen:             # optional with draw
        im = over(self.sky, self.hills)
        im.layer(ad.drawn())                          # the drawing goes here
        return glow(im, 960, 540, 300, "#ff9a4a")     # not called: on top
```

`cel` is the `Cel` of [kit-setup.md](kit-setup.md), in stage pixels, cleared
each time, at the frame's own resolution: a zoomed `view` or the 9:16 window
stays sharp. Painting verbs work here; `ad.cache` and `cel.plate()` do not
(make plates in `setup()`, and cairo objects you reuse).

**It costs CPU time, and says so**: `still` and `look` print
`<shot>.draw(f): N ms a drawing`, `render` and `master` too (`draw_ms` in
`render.json`). Redrawing a ground every frame is the mistake to catch: what
does not change is a plate.

## `ad.Strokes`, `ad.Points`: lines and dots on the GPU

Built in `setup()`, laid in `frame(f)`, drawn as far as `reveal` (0..1):

```python
self.web = ad.Strokes()
self.web.line(ad.bezier((200, 800), (600, 100), (1300, 900), (1700, 300)), 8, "#f2e8d0", taper=(.2, .2))
self.stars = ad.Points().dots(xy, r=3.0, color="#cfe0ff", soft=.6)   # xy: n x 2
# frame(f):
im.layer(self.web.show(ad.tween(f, 6, 40)))
im.layer(self.stars.show(dy=f * .5), mode="add")
```

| Call | Does |
|---|---|
| `strokes.line(points, width, color, alpha=1, when=None, taper=(0, 0), closed=False)` | a stroke through points (`ad.bezier`, `ink.spl` make curves); `taper`: the shares of its length thinning to a point at each end |
| `points.dot(x, y, r, color, alpha, at, soft)` / `.dots(xy, ...)` | dots; `r`, `alpha`, `at` one or one each, `color` one or a list; `soft` 0 a disc, 1 a halo |
| `.show(reveal=1, dx, dy, scale, angle, pivot, width or size)` | the set as far as `reveal`, moved about its middle |

Without `when=`, strokes are drawn one after another, each as long as it is
(as a hand would); `when=(0, 1)` draws them together. Dots appear in turn, or
at their `at=`. Strokes of one colour in a row merge (no bead at joints, a
half-transparent line stays even). A set made inside `frame(f)` (particles
whose places you compute) is sent for that frame; one made in `setup()`
cannot change in `frame(f)`.

## Motion blur: `shutter`

```python
class Shot:
    shutter = 0.5                       # the share of a frame it is open (0: off)
    def samples(self, f: int) -> int:   # instants averaged; default 8
        return 8 if 20 <= f < 44 else 1  # pay only while something is fast

    def frame(self, f: float) -> ad.Screen: ...
```

`frame(f)` (and `draw`) is asked at instants from `f` forward, so `f` is a
float and `int(f)` is always the frame. Keys, eases, `ad.kf`, `ad.tween`,
rigs and `settle` take it; **a sheet or a list index does not**: read it at
`ad.ons(f, k)` (`self.eyes[ad.ons(f, 2)]`, `{59: .85}.get(ad.ons(f, 1), 1)`)
and a `bake` at `int(f)`. A `finish()` of the frame applies to the average.
Cost: `samples` times the frame. Blur what moves over about 40 px a frame.

## 2D shapes in a shader: `ad.SHAPES`, lists

`ad.Shader(body, defs=ad.SHAPES, ...)` (or `ad.SHAPES + yours`) gives
`sdCircle sdBox sdRBox sdEllipse sdSeg sdTaper sdTri sdTrap sdStar sdArc`,
`smin rot over`, `cov(d)`, `fill(colour, d)`, `stroke(colour, d, width)`,
`glowf(d, r)`, `noise2 fbm2 hash22 luma` (`python -m pydoc aubadream.shapes`).

A **list** uniform is a `vec4` array of up to 256, with `name_n` set:
numbers, tuples of up to 4, colours.

```python
BODY = """vec4 o = vec4(0.0);
for (int i = 0; i < balls_n; i++) o = over(fill(tones[i].rgb, sdCircle(p - balls[i].xy, balls[i].z)), o);
return o;"""
ad.Shader(BODY, defs=ad.SHAPES, balls=[(300, 540, 70), (600, 500, 90)], tones=["#e4572e", "#29335c"])
```

## The package computes in Go

Filters, loudness, the hall, WAVs (`aubadream.audio`: `synth.filt`,
`measure`, `fx`, `bed`, `play.save_wav`), rigs and bodies, resizes, blurs
and masks (`aubadream.image`, `paint`, `comp`) run in the package's Go
engine. A film calls them; it does not rebuild them with scipy, cv2 or numpy
loops of its own.

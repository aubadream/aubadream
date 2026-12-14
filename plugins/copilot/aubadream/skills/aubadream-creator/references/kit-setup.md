# The kit in setup(): plates, drawings, time, simulations

`setup()` runs once per process, before any frame. numpy is allowed here
and only here. Arrays are float32, 0..1: an image is H x W x 3, a layer
H x W x 4 premultiplied (colour already multiplied by alpha), a mask H x W.

## Send it to the GPU once

| Verb | Does |
|---|---|
| `ad.cache(key, make)` | runs `make()` (an image or layer array), keeps it on disk under `.aubadream/cache/`, returns a `Plate`. Keyed by `key` and a fingerprint of what the shot being set up is drawn from (`film.py`, its file, every module it imports, the film's data): changing that code repaints, editing another shot or a module it never imports does not; the three newest paintings of a key stay on disk, older ones are deleted. Two shots using one key and the same modules share one plate: name what is drawn (`"title-bg"`) |
| `ad.store(key, make)` | the same for any float32 array that is not a picture (a height map's data, baked positions) |
| `Plate.of(array)` | an array as a plate, uncached |
| `ad.piece(rgba)` | a dream's piece as its `draw_<part>(size)` returns it (straight RGBA uint8) made the kit's premultiplied layer: `ad.cache("hairs", lambda: ad.piece(hero.draw_hairs(900)))` |
| `cel.plate()` | a `Cel` (below) lifted and sent |

Pattern: `self.sky = ad.cache("sky", lambda: gradient([...]))`; frames of
an exposure sheet: a list of plates, one chosen per frame.

## Ink: drawing lines (`aubadream.ink`)

`Cel(box=(x, y, w, h), ss=2)` is a transparent sheet drawn by pycairo at
twice its size, so lines are antialiased like a scan; `cel.ctx` is the
cairo context in frame pixels (any cairo path works).

| Verb | Does |
|---|---|
| `cel.path(points, closed=True)` | adds a polyline to the current path |
| `cel.paint(color, alpha=1)` | flat cel paint inside the path (the path stays) |
| `cel.shade(color, dx, dy)` | the two-tone shadow inside the path |
| `cel.ink(width=3, color)` | inks the path's outline, then clears it |
| `cel.line(points, width, color, taper=(.25, .35))` | a brush stroke, thinning at both ends |
| `cel.layer()` / `cel.plate()` | the sheet as a layer array / as a plate |
| `spl(points, closed=False, step=2)` | a smooth curve through control points |
| `contours(mask, level=.5)` | the outlines of a mask as point lists |

Paint, then shade, then ink, on the same path.

## Paint: fills, grounds, tone (`aubadream.paint`)

| Verb | Does |
|---|---|
| `gradient(stops, angle=90)` | linear gradient through `[(0..1, colour), ...]` |
| `radial(x, y, r, stops)` | radial gradient from (x, y) |
| `bucket(lines, x, y, color, closing=0)` | fills the region the ink lines enclose around (x, y) |
| `wash(mask, color, seed=0, grain=.35, edge=.5)` | watercolour inside a mask, darker at the rim |
| `rim(layer, dx, dy, color, width=6)` | rim light on the side of a light behind |
| `shadow(layer, dx, dy, color, k=.45, soft=8)` | a cast shadow |
| `trame(tone, cell=7, angle=45)` | screentone dots growing with tone |
| `hatch(tone, spacing=6, angle=30)` | hatching thickening with tone |

Helpers (`aubadream.image`): `rgb`, `plate(color)` (a solid image),
`blank()` (a transparent layer), `layer_of(color, alpha)`, `fade(layer, k)`,
`alpha(layer)`, `opaque(layer)`. `aubadream.comp.blur(im, r)` and
`grade(im, ...)` work on arrays here.

Noise (`aubadream.noise`, the engine's, on every core): `fbm(scale=200, octaves=5, seed=0, t=0)`
(H x W, about 0..1) and `ridged(...)` (crests: lightning, veins, cracks).
The same seed and `t` give the same field.

## Time: keys and the clock

| Verb | Does |
|---|---|
| `ad.kf(f, [(frame, value), ...], ease=linear)` | interpolates between keys; values may be tuples (`(x, y)`); the ease shapes every segment, `overshoot` passing each key |
| `ad.tween(f, start, end, a=0, b=1, ease=snap)` | one move: `a` until `start`, eased to `b` at `end`; numbers or tuples |
| eases | `linear`, `ease_in`, `ease_out`, `smooth`, `snap` (most of the move at once), `overshoot` |
| `ad.bezier(x1, y1, x2, y2)` / `ad.spring(zeta=.55, cycles=1.5)` | a CSS cubic-bezier ease / a damped spring's ease (0.4 bouncy, 1 none) |
| `ad.bezier(p0, p1, p2, p3, n=48)` | points along a curve (2 or more controls), for `ad.Strokes` and `Cel`; `at=u`: one point |
| `ad.ons(f, k=2)` | the frame held k frames: animate on twos |
| `ad.phase(f, period)` | 0..1 in a cycle (a walk, a flicker) |
| `ad.SCORE` | `Score(bpm=144, beat=10, meter=4)`: `.bars(n)`, `.beats(n)` in frames, `.seconds(f)`, `.position(f)` (bar, beat, frame), `.on_beat(f)` |
| `ad.BEAT`, `ad.BAR`, `ad.FPS`, `ad.W`, `ad.H` | 10, 40, 24, 1920, 1080 unless `film.py` sets them ([video.md](video.md)) |

A hand-set sheet for exact timing: `{59: .85, 60: .62, 61: .22}.get(f, 1.0)`.
Another tempo: `ad.film(..., score=ad.Score(bpm=120, beat=12))`; fps =
bpm x beat / 60 must be whole. `ad.BAR` and the rest follow that score:
`n = k * ad.BAR`.

## Simulations, still pure in f (`aubadream.sim`, `aubadream.matter`)

| Verb | Use for |
|---|---|
| `ad.settle(f, rest, step, warm=26)` | what forgets its past (a spring after a target, hair, a flag): restarts at rest 26 frames back and steps to f |
| `ad.bake(key, n, start, step)` | what must remember (cloth, water): every state from 0 to n - 1, computed once and cached; index it with f |
| `ad.spring(s, target, k=120, damping=10)` | one step of a damped spring (`ad.Spring`); for a known target, the ease above |
| `matter.cloth_rest`, `cloth_step` | a hanging cloth (Verlet), for `bake` |
| `matter.water_rest`, `drop`, `water_step` | a height-field water surface |
| `matter.debris(f, at, x, y, n=40, ...)` | fragments thrown at frame `at`, closed form: positions at f |

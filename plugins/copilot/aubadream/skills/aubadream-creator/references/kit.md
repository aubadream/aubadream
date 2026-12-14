# The kit in frame(f): the verbs by intent

Everything here runs on the GPU and takes `f`. Signatures and examples:
`python -m pydoc aubadream.<module>`. Colours are `"#ff9a4a"`, `"#fa4"`
or `(r, g, b)` floats 0..1.

Imports: `import aubadream as ad` gives `ad.World`, `ad.Camera`,
`ad.Ellipsoid`, `ad.rotation`, `ad.Screen`, `ad.Plate`, `ad.Shader`,
`ad.finish`, `ad.cache`, `ad.kf`, `ad.ons`, `ad.settle`, `ad.bake` and the
clock. The verbs live in their modules: `from aubadream.comp import over,
add, glow`, `from aubadream.kit import speedlines, impact`,
`from aubadream.keys import smooth`. CPU drawing, strokes, dots, motion
blur, 2D shapes: [engine.md](engine.md).

## A flat 2D frame (most shots)

Start from a cached plate (`self.sky`, painted in setup) and lay layers on
it with the `comp` verbs; the first verb turns the base (a plate, posed or
not, or a shader) into the frame's `Screen`. With no plate, `im =
ad.Screen()` starts a transparent screen (black once finished): lay
shaders on it with `over(im, ...)`.

Careful with names: `screen()` (a comp verb, the blend) is not `ad.Screen`
(the frame); `paint.shadow` and `paint.rim` are numpy (setup only), in
`frame(f)` use `im.shadow` and `im.rim`.

| Verb (`aubadream.comp`) | Does |
|---|---|
| `over(base, *layers)` | each layer over the base, in order (premultiplied over) |
| `screen(base, layer, k=1)` | light added the way film does, never past white |
| `add(base, layer, k=1)` | light added linearly: fire, sparks, beams |
| `multiply(base, layer)` | shadow laid down where the layer covers |
| `glow(base, x, y, r, color, k=1)` | a light at (x, y) pixels: hot core, long soft falloff of radius r |

Layers are:

| Layer (`aubadream.layers`) | What |
|---|---|
| `Plate` | a texture sent once (from `ad.cache` in setup): full frame |
| `plate.at(x, y, scale=1)` | the plate with its top-left at (x, y) pixels: a cel, a sprite, a drawing of the exposure sheet |
| `plate.pose(x, y, scale=1, sx=1, sy=1, angle=0, pivot=(.5, .5))` | the plate posed by its pivot (a fraction of the plate, `(.5, 1)` its bottom centre), which lands on (x, y): scaled, stretched by `sx`, `sy` (squash and stretch: `sx = 1 / sy`), turned `angle` degrees clockwise, all about the pivot; an arm about its shoulder, a ball squashing on its contact |
| `ad.Rig(module, size, views)` | a rigged dream (a machine, an object; a being is one skin, [soft-body.md](soft-body.md)): `rig.draw(im, pose, x, y, scale, flip)` with poses from `rig.key` / `rig.pose` ([rigs.md](rigs.md)) |
| `aubadream.body` | a being, one soft skin: drawn in `setup()`, its plates laid here ([soft-body.md](soft-body.md)) |
| `Shader(snippet, rect=None, defs="", **uniforms)` | a procedural layer: `snippet` is the GLSL body of `vec4 layer(vec2 p)`, `p` in pixels (y down), premultiplied RGBA out; `defs` is GLSL declared before it (functions, structs: a material sampled three times for its normal, a voronoi); `f` is always defined; uniforms are floats, ints, tuples (vec2 to vec4), `"#hex"` colours (vec3), lists (`vec4` arrays) and plates (`sampler2D`: `texture(t, vec2(u, 1.0 - v))`, u right, v down; in a loop or a ray march use `textureLod`); `hash(vec2)`, `hash3(vec3)`, `noise(vec3)` and `fbm(vec3)` are predefined; 2D distances with `defs=ad.SHAPES`. An array declared in `defs` at file scope (2 to 16 elements, `Pose PZ[4];`) read with a variable index is kept in registers by the engine; one inside a function, or written by member (`PZ[b].x = ...`), goes to video memory and is copied at every read: a march can run 3x slower |
| `ad.Strokes`, `ad.Points`, `ad.drawn()` | lines, dots, the CPU's drawing of this frame ([engine.md](engine.md)) |

On a `Screen` directly: `im.layer(item, mode="over", k=1, soft=0)` (`soft`
blurs by mip level: 1 is half resolution), `im.shadow(item, dx, dy,
color, k=.45, soft=3)`, `im.rim(item, dx, dy, color)`.

## Words

`ad.type.text`, `letters`, `type_on`, `captions`: made in `setup()`,
`.draw(im, f)` in `frame(f)`. Never your own text class: [type.md](type.md).

## The world: 2.5D and 3D

Build a `World()` in `frame(f)`, then shoot it through one `Camera`.

| Verb (`aubadream.world.World`) | Does |
|---|---|
| `.card(plate, at, size, tilt=0, turn=0, lit=False)` | a plate standing at `at` (its bottom centre, metres), `size` (w, h) metres; `tilt` 0 stands, 1 lies flat away from the camera; `turn` degrees about z; keeps its painted light unless `lit` |
| `.field(plate, height, at, size, tilt=1, relief=0, turn=0, apron=0)` | a card lifted by a 1-channel height plate (0..1) by `relief` metres; flat by default (a land); `apron` metres of flat ground before its hinge, for a camera that tips down onto it |
| `.model(*parts)` | solid parts, each an `ad.Ellipsoid(center, radii, turn=rotation(...), color, dark)`, cel-shaded and inked where they meet |
| `.backdrop(plate)` | a painting fixed to the screen behind everything (a sky; placed by `ad.ground` to reach past the stage) |
| `.shoot(cam, shade=1, ink=0, sun=..., ink_color=..., ink_width=1.5, onto=None)` | draws the world into a new `Screen` (or over `onto`); `shade` 0 flat paint to 1 two-tone cel; `ink` 0 to 1 lines on depth breaks and between parts |

`ad.Camera(target=(x, y, z), height=10, lens=1, fov=40, pitch=0, yaw=0,
roll=0)`: `height` is the metres the frame spans at the target; `lens` 0
is orthographic (a flat painting), 1 perspective, and between them the
target's plane keeps its size (a dolly zoom); `pitch` tips the camera
down, degrees. `ad.rotation(yaw, pitch, roll)` turns a model's part.
`cam.px(points)` gives world points' pixels; `cam.plane(x, y)` the world
point under a pixel.

A camera move is two framings and the frames between them (when and how:
`aubadream-motion`, `references/camera.md`):
`ad.Camera.look(eye, target, fov)`; `from aubadream.cam import path`, then
`path(f, [(24, close), (72, wide)])` (eased, settles); `a.toward(b, t)`.

Ray-marched 3D from distance functions, with its collision check:
`from aubadream import sdf` ([3d.md](3d.md)).

The knobs to drive with keys, for a shot that goes 2D -> 2.5D -> 3D:
`lens` (flat to deep), the cards' `tilt`, the fields' `relief`, `shade`
and `ink`. Lay screen layers after the shoot (`over(im, ...)`).

## Effects (`aubadream.kit`)

| Verb | Does |
|---|---|
| `speedlines(x, y, f, n=180, inner=280, color, density=.5, hold=2)` | manga focus lines toward (x, y): a Shader, lay it with `over` |
| `shockwave(f, at, x, y, speed=60, width=26, color)` | a ring of light leaving (x, y) at frame `at`: lay it with `add` |
| `impact(f, at, frames=4, level=.45)` | impact frames (two tones): `ad.finish(im, f, **impact(f, 42))`; it counts as 2 flashes: never more than 3 in a second |
| `flash(f, at, frames=3, k=1, color)` | a flash fading over frames: spread into `ad.finish` too |
| `shake(f, at, amp=24, decay=8)` / `shaken(cam, f, at, ...)` | a decaying shake: an (dx, dy) offset, or the camera kicked |
| `trails(im, f, draw, n=5, step=1, k=.55)` | `draw(f)` laid with n fainter ghosts behind |
| `smear(layer, dx, dy, n=8, grow=False)` | a smear drawing, made in setup; the layer's size unless `grow` (room for the trail, centre kept) |

## The finish (`ad.finish`)

`ad.finish(im, f, bloom=0, vig=0, grain=0, paper="#000000", threshold=.7,
lift=(0,0,0), gain=(1,1,1), gamma=1, impact=0, invert=False, flash=0,
flash_color="#ffffff", dark, light, saturation=1, aberration=0, bars=0,
fade=0, fade_color="#000000", shake=(0,0))` returns the finished screen: end
`frame(f)` with `return ad.finish(im, f, ...)`. It is the last pass,
called once per frame: paper under what is transparent, bloom, impact
frames, flash, grade (lift, gain, gamma), vignette, grain; then what moves
the picture: `shake` (`shake=shake(f, at=42)`, words move too, edges
mirrored), `aberration` (pixels of red-blue split at the corners),
`saturation` (0 grey), `fade` (0..1 toward `fade_color`), `bars` (each black
bar's share of the height, `.11`). A shot's `finish` dict covers bloom, vig,
grain, threshold, gamma, saturation, aberration, bars, fade and shake.

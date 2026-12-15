# The film folder and the Shot contract

A film is a folder, in a venv where the `aubadream` package is installed
(3.12+; it pins numpy, scipy, opencv, pycairo and moderngl; its engine is
compiled into the wheel). Run
every command from that folder.

The user installs the package, from PyPI ([install.md](install.md)). If
`python -c "import aubadream"` fails, ask the user where the venv is, or
send them to the install page; install nothing yourself, and do not write a
film without it.
`ad.version()` is its version, the `aubadream_version` a dream runs with.

The package documents itself, a working shot included: read it before
writing one.

```bash
python -m pydoc aubadream          # the contract, the clock, a full Shot
python -m pydoc aubadream.shot     # the class Shot, field by field
```

## Layout

| Path | What |
|---|---|
| `film.py` | `FILM = ad.film("g1", "g2", ...)`: the shots in order on the score (without it: every shot, sorted); `ad.transition(...)` between two names; `ad.slate("g3", bars=2, what=...)` for one not written yet ([directing.md](directing.md)); also `width`, `height`, `fps`, `density`, `quality` ([video.md](video.md)) |
| `shots/<name>.py` | one class named `Shot` each, no base class |
| `dreams/__init__.py` | empty: makes `dreams` importable |
| `dreams/<name>.py` | a library dream, downloaded, read and adapted: the film's own code ([recipes.md](recipes.md)); shots `from dreams import <name>`; its kits beside it |
| `.aubadream/` | written by the package: cache, stills, sheets, renders, events. Never edit it |

Shot names are file stems (`g1`, `intro`); the commands take them.

## Transitions

`ad.film("a", ad.transition("Cube", 16), "b")` mixes the two live shots,
2D or 3D, over the first 16 frames of `b` while `a` goes on past its end
(`frame(f)` of `a` must still draw for `f >= n`). The film keeps its length,
bars and events. Names, parameters and your own GLSL: `aubadream-motion`,
`references/transitions.md`. A build that renders one shot at a time must
keep the whole film in `film.py`, or the transition is lost.

Footage cut on the music, its cuts free of the bars and its whips, spins,
zooms and matched cuts declared: `ad.edit`, [edit.md](edit.md). A
`shots/<name>.py` holding only `EDIT = ad.edit(...)` is that edit as a shot
(no class to copy `n`, `EVENTS`, `tall` into); `Shot = EDIT.shot(over=...,
finish=...)` adds a fixed layer and a finish.

What stays put across a transition (a badge, a logo, a caption bar) is the
shot's `over(self, f)`, never a mask: it draws on a new `ad.Screen`, laid
after the finish and after the transition's mix. Under a transition the
incoming shot's `over` is laid (the outgoing one's while the incoming has
none).

## A library animation

An animation's `code` is a shot written against its dream as a module
named `dream` (`import dream`). In a film, its dream is one of
`dreams/`: adapt the shot into `shots/<name>.py` and write
`from dreams import <name> as dream` in place of `import dream`.

## A Shot

| Member | Required | What |
|---|---|---|
| `n` | yes | frames, whole bars: `2 * ad.BAR` (80) is two bars (whole beats or any frames on `ad.Score(grid="beat")`, for cut footage: [edit.md](edit.md)) |
| `frame(self, f: int) -> ad.Screen` | yes | frame `f` (0 to n - 1) on the GPU; may also return a `Plate` shown alone |
| `setup(self) -> None` | yes (may `pass`) | runs once per process before any frame: paint plates with numpy and `ad.cache` them |
| `EVENTS` | yes (may be `[]`) | `[(frame, "name", {params}), ...]` dated in the shot's frames, for the sound |
| `view` | no | the film's 2D camera: an `ad.View` or `view(self, f)` ([view.md](view.md)) |
| `tall` | no | the still 9:16 window: an `ad.View`, or `{0: View, frame: View}` with its cuts ([view.md](view.md)) |
| `finish` | no | `dict(bloom=.3, vig=.2)`: `bloom`, `vig`, `grain`, `threshold`, `gamma`, `saturation`, `aberration`, `bars`, `fade`, `shake`, applied after `frame(f)`. For paper, grade, impact or flash, call `ad.finish(im, f, ...)` at the end of `frame(f)` instead (once: a second call raises) |
| `over(self, f) -> ad.Screen` | no | the fixed layer: laid over the finished picture and any transition, untouched by the finish (a badge, a logo) |
| `draw(self, f, cel)` | no | the frame drawn on the CPU, its cost printed; `frame(f)` is then optional ([engine.md](engine.md)) |
| `shutter`, `samples` | no | motion blur: `f` then falls between frames ([engine.md](engine.md)) |
| `holds`, `keep` | no | for `check`: `[(first, end)]` where stillness is meant; boxes `{name: (x, y, w, h)}` (or `keep(self, f)`) that stay in the safe zone ([look-render.md](look-render.md)) |

The shot's module imports `aubadream as ad` and the verbs it needs
(`from aubadream.comp import over, glow`). A wrong shot is refused when the
film loads, with what to change (`n` not whole bars, a frame of the wrong
shape, an event out of range).

## The rules that make it work

- **The score is the clock.** By default 144 BPM, `ad.BEAT` = 10 frames, `ad.BAR` = 40,
  24 fps, `ad.SCORE`. Cut on bars, hit on beats (`f % ad.BEAT == 0`), date
  events in frames. A film of 8 bars of 40 frames is 320 frames, 13.3 s.
  Another frame rate or tempo: [video.md](video.md).
- **frame(f) is pure.** It depends on `f` alone: no state carried from the
  previous frame, frames drawn in any order and in parallel. A simulation
  goes through `ad.settle` (rebuilt from 26 frames earlier) or `ad.bake`
  (computed once, cached): [kit-setup.md](kit-setup.md).
- **numpy in setup() only.** Inside `frame(f)`, every pixel verb of the
  kit raises: paint drawings in `setup()`, pick one per frame
  (`self.cels[ad.ons(f) % 4].at(x, y)`), write procedural layers as
  shaders. Python per frame should stay under 1 ms.
- **Animate with keys**: `ad.kf(f, [(0, a), (40, b)], ease=smooth)`, hand-set
  dicts per frame for timing that must be exact, `ad.ons(f, 2)` to animate
  on twos.
- **Three spaces.** World in metres (z up, y into the picture), camera
  (orthographic to perspective), screen in pixels (`ad.W`, `ad.H`, y down:
  1920 x 1080 unless `film.py` sets another size).
- **2D -> 2.5D -> 3D in one shot**: drive the lens, the cards' tilt, the
  fields' relief, shade and ink with keys ([kit.md](kit.md)). Solid 3D
  (characters, rooms, light and shadow): [3d.md](3d.md).
- **One Screen per frame**; `World.shoot(cam, onto=im)` shoots the world
  over a painted screen.
- **Shots make no sound.** Declare `EVENTS`, run `python -m aubadream
  events` ([look-render.md](look-render.md)); the sound script gives each
  name its sound ([craft.md](craft.md)).

## Building a film, step by step

`python -m aubadream new <folder> a1:2 a2:4` starts the folder with every
shot a slate ([directing.md](directing.md)).

1. Plan on paper: shots, bars each (1 or 2), what each shows, which
   dream it imitates, and each shot's beat sheet: an event at least every
   bar, dated on the beat ([taste.md](taste.md)). A shot with fewer
   events than bars is rewritten before it is coded.
2. Create the folder with `new`, and write each shot's line in `what`.
3. Fetch the dreams, then write one shot; `python -m aubadream info`
   checks the clock and the shots.
4. `still` at the key frames, open the PNGs, fix; then `look` the whole
   shot to judge the motion, and `look <shot>:0-<n>:20` for its tempo
   (each frame differs from its neighbour). Only then the next shot.
5. `look` with no argument shows every shot: check the cuts.
6. `events`, the voice if any, then `render` (preview), then `master`.

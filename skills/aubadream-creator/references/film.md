# The film folder and the Shot contract

A film is a folder, in a venv where the `aubadream` package is installed
(3.12+; it pins numpy, scipy, opencv, pycairo, numba and moderngl). Run
every command from that folder.

Where Aubadream was installed, its wheel is in `~/.aubadream/python/`:
`python -m pip install ~/.aubadream/python/aubadream-*.whl` in the film's
venv. After an `aubadream update`, a venv keeps its old package until you
run that again with `--upgrade`. Else `python -m pip install aubadream`
(PyPI): on Linux x86-64 and ARM64 that alone is complete (cairo, a software
OpenGL, FFmpeg, and `aubadream` and `aubadream-voice` in the venv's `bin`);
install no system package for it. If `python -c "import aubadream"` still
fails, ask the user where the package or the venv is; do not write a film
without it.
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
| `film.py` | `FILM = ad.film("g1", "g2", ...)`: the shots in order on the score (without it: every shot, sorted); `ad.transition(...)` between two names; also `width`, `height`, `fps`, `density`, `quality` ([video.md](video.md)) |
| `shots/<name>.py` | one class named `Shot` each, no base class |
| `dreams/__init__.py` | empty: makes `dreams` importable |
| `dreams/<name>.py` | a library dream's code ([recipes.md](recipes.md)); shots `from dreams import <name>` |
| `.aubadream/` | written by the package: cache, stills, sheets, renders, events. Never edit it |

Shot names are file stems (`g1`, `intro`); the commands take them.

## Transitions

`ad.film("a", ad.transition("Cube", 16), "b")` mixes the two live shots,
2D or 3D, over the first 16 frames of `b` while `a` goes on past its end
(`frame(f)` of `a` must still draw for `f >= n`). The film keeps its length,
bars and events. Names, parameters and your own GLSL: `aubadream-motion`,
`references/transitions.md`. A build that renders one shot at a time must
keep the whole film in `film.py`, or the transition is lost.

## A Shot

| Member | Required | What |
|---|---|---|
| `n` | yes | frames, whole bars: `2 * ad.BAR` (80) is two bars |
| `frame(self, f: int) -> ad.Screen` | yes | frame `f` (0 to n - 1) on the GPU; may also return a `Plate` shown alone |
| `setup(self) -> None` | yes (may `pass`) | runs once per process before any frame: paint plates with numpy and `ad.cache` them |
| `EVENTS` | yes (may be `[]`) | `[(frame, "name", {params}), ...]` dated in the shot's frames, for the sound |
| `finish` | no | `dict(bloom=.3, vig=.2)`: only `bloom`, `vig`, `grain`, `threshold`, `gamma`, applied after `frame(f)`. For paper, grade, impact or flash, call `ad.finish(im, f, ...)` at the end of `frame(f)` instead (once: a second call raises) |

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
- **The sound is not written in Python.** Declare `EVENTS`, then run
  `python -m aubadream events` ([look-render.md](look-render.md)).

## Building a film, step by step

1. Plan on paper: shots, bars each (1 or 2), what each shows, which
   dream it imitates, and each shot's beat sheet: an event at least every
   bar, dated on the beat ([taste.md](taste.md)). A shot with fewer
   events than bars is rewritten before it is coded.
2. Create the folder: `film.py`, `shots/`, `dreams/__init__.py`.
3. Fetch the dreams, then write one shot; `python -m aubadream info`
   checks the clock and the shots.
4. `still` at the key frames, open the PNGs, fix; then `look` the whole
   shot to judge the motion, and `look <shot>:0-<n>:20` for its tempo
   (each frame differs from its neighbour). Only then the next shot.
5. `look` with no argument shows every shot: check the cuts.
6. `events`, the voice if any, then `render` (preview), then the master.

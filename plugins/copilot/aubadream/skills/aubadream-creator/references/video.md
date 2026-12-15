# The picture: size, frame rate, density, quality

`film.py` sets them; nothing else does. All are optional.

```python
import aubadream as ad
FILM = ad.film("g1", "g2", width=1080, height=1920, fps=30, density=2, quality=80)
```

| Setting | Default | What |
|---|---|---|
| `width`, `height` | 1920, 1080 | the frame in pixels: even numbers, 16 or more. `ad.W`, `ad.H` read them and every coordinate of a shot is in them |
| `fps` | 24 | whole frames per second. The score follows (below) |
| `density` | 1 | supersampling, 1 to 4: drawn that many times wider and taller, then averaged back to `width` x `height`. Output size unchanged |
| `quality` | each profile's | 0 to 100, for `preview` and `master` |

`python -m aubadream info` prints what is in effect (`clock`, `video`).

## Size

- Call `ad.film(...)` before anything reads `ad.W`, `ad.H` or `ad.BAR`:
  at the top of `film.py`. Shots are imported after it.
- Compose from `ad.W`, `ad.H`, never from 1920 and 1080: `(ad.W / 2, ad.H * .8)`.
  Widths, radii and font sizes are pixels too: they do not grow with the
  frame. Scale them by `ad.H / 1080` when one film serves several sizes.
- Whole-frame paintings (`gradient`, `fbm`, `blank`, `Cel()`) take the
  film's size. A plate painted at another size is stretched over the frame
  when laid without `.at` or `.pose`.
- `python -m aubadream.rig` and a film without `film.py` use the defaults.

## Frame rate and score

A beat is whole frames, so `fps=` alone picks the whole BPM nearest 144
that fits:

| fps | 24 | 25 | 30 | 50 | 60 |
|---|---|---|---|---|---|
| BPM | 144 | 150 | 150 | 150 | 144 |
| frames a beat | 10 | 10 | 12 | 20 | 25 |
| frames a bar | 40 | 40 | 48 | 80 | 100 |

For another tempo give a score instead of `fps`:
`score=ad.Score.at(30, bpm=120)` (a BPM that is not whole frames is
refused). `ad.FPS`, `ad.BPM`, `ad.BEAT`, `ad.BAR`, `ad.SCORE` follow.

Timing tables are written in frames at 24 fps: multiply their frames by
`ad.FPS / 24`, and keys, eases and `n` likewise. `ad.settle`, `ad.bake`,
`ad.spring` and `matter.debris` already step by the film's frame.

A sound script run in the film's folder calls `ad.current()` first: then
`studio.Cue`, `sfx.FRAME` and the `bpm=` defaults of `aubadream.audio` are
the film's. Elsewhere read `clock` in `events.json`.

## Density

Raise it when thin lines, small text, turned plates or shader edges
shimmer. It smooths what the GPU draws; a plate keeps the pixels `setup()`
painted. 2 is usually enough; cost grows with its square. For a sharper,
bigger video raise `width` and `height`, not `density`.

## Quality

0 to 100 maps to H.265's CRF (QP for Vulkan) 51 to 0: 70 is about CRF 15,
50 about 26. Without it, `preview` is QP 22 and `master` CRF 16. Above 90
files grow fast; below 40 grain and fine detail vanish. `intermediate` and
`lossless` ignore it.

## A 16:9 film adapted to 9:16

`--format 9x16` with a still `tall = ad.View(cx, cy, width)` per shot
([view.md](view.md)). The window onto the 16:9 picture never moves inside a
scene: no pan, no follow, no zoom added to show what the wide frame showed.
Moving it that way is unwatchable on a phone.

- Per scene choose the zoom and the position, then hold them. Change them
  only where the film itself cuts.
- Action that crosses the picture: widen the one still window until it holds
  it, or stack still pieces one above the other. Losing the edges is fine.
- The film's own camera moves stay as they are.

A cut shorter than the film (a Short under 3 minutes): `ad.variant(frames,
target=179 * fps, squeeze=[ad.squeeze(a, b, most=2, name=...)],
keep=[ad.keep(a, b, "the answer"), ad.keep(cues.frame("needle"))])`. The
engine shares the frames to lose among the squeezes (1x at both ends,
fastest in the middle), never touches what is kept, and refuses an
impossible target saying where. In a shot: `frame(f)` draws
`V.src(f)`, `n = V.frames`, `EVENTS = V.events(FILM_EVENTS)`. For the whole
film, declare it in `film.py` instead, the shots untouched:
`ad.film(..., variants={"short": lambda n: ad.variant(n, target=..., ...)})`
(`n`: the film's frames), then `python -m aubadream master --variant short
--audio short.wav`, the mix made from `FILM.variant("short").events(...)`
([master.md](master.md)); the film's own master keeps its frames.

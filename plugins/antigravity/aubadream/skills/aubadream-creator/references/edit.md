# Footage cut on the music: `ad.edit`

Real video (a file in the film's folder) cut to the score, declared: no
decoding, framing or transition code of yours. The engine streams each clip
(FFmpeg at the film's rate, scaled to the size it is seen at) into one 8-bit
texture, so an edit of a whole section costs one frame a clip in memory.

```python
import aubadream as ad

EDIT = ad.edit(
    ad.clip("footage/hands.mp4", at=2.0, beats=1.5, scale=ad.ramp(1.0, 1.08)),
    ad.whip("left"),
    ad.clip("footage/window.mp4", at=0.5, beats=0.5, push=2, anchor=(0.4, 0.5)),
    ad.group(
        ad.clip("footage/eye.mp4", at=1.0, beats=0.75, mark=(0.60, 0.35, 0.26)),
        ad.clip("footage/lens.mp4", at=3.0, beats=0.75, mark=(0.66, 0.50, 0.44)),
        match=ad.ramp((960, 540, 0.30), (960, 540, 0.42)), rotate=ad.ramp(0, 20),
    ),
    ad.zoom(3.0),
    ad.clip("footage/sky.mp4", at=4.0, beats=4, speed=0.5),
    level=0.36,
)

class Shot:
    n = EDIT.n                 # whole beats on a grid="beat" score, or pad the edit to bars
    EVENTS = EDIT.events()     # a "cut" at each cut, each move's kind where it starts
    tall = EDIT.tall           # the edit's own 9:16 framing, a window a clip

    def setup(self) -> None:
        pass

    def frame(self, f: int) -> ad.Screen:
        return EDIT.frame(f)   # or: im = ad.Screen(); over(im, *EDIT.layers(f)); then grade, words
```

When the edit is the whole shot, write no class: a `shots/<name>.py` with
only `EDIT = ...` is that shot, and `Shot = EDIT.shot(over=badge,
finish=dict(vig=.2))` adds a fixed layer (a Screen laid over the finish and
the transitions, film.md) and a finish. The engine compiles the edit
(`engine/lib/edit`): `info` shows its cuts and clips.

## Time

- A clip lasts `beats=` (any fraction: 0.5, 0.75, 1/3) or `frames=`. Each cut
  falls where the beats before it add up, rounded once: half beats of 7.5
  frames alternate 7 and 8, never drift.
- `push=2`: this clip's cut comes 2 frames early (editors cut a hair before
  the beat); negative: late.
- A shot need not be whole bars: `ad.Score(bpm=100, beat=15, grid="beat")`
  (or `"frame"`); slates then take `bars=1.5`. Keep `"bar"` for drawn films.
  One shot may hold a whole section's edit; its cuts are free inside it.

## Framing, and values across cuts

- Without `mark`: the picture covers the frame, the source point `anchor`
  (fractions, y down) at the centre; `scale`, `rotate` (degrees clockwise),
  `move` (pixels) about it.
- `mark=(x, y, r)`: a circle of the source (centre in fractions, r a share of
  its height) lands on the enclosing group's `match=(x, y, r)` in stage
  pixels: a matched cut (iris, lens, cup, clock) is two marks, nothing drawn.
- A value is a number, `ad.ramp(a, b, ease=)` across the span, or
  `ad.keyed((frame, v), ..., (-1, v))` on its frames (-1 its last).
- `ad.group(*clips, scale=, rotate=, move=, pivot=, match=)`: its values run on
  the group's frames, on across every cut inside it (a push or a turn shared
  by four clips; a matched circle that grows through a montage). Groups nest;
  the edit itself is one (`ad.edit(..., rotate=...)`).
- `level=0.36` evens every clip's first-frame light (fast cuts never strobe);
  `balance=0.6` (with level) takes each first frame's colour cast that far
  toward grey; `gain=` per clip; `mirror=True` flips one.

## Tracking

- `track=(x, y)`: a point of the clip's first frame (fractions, pick texture:
  an eye, a knuckle, a logo, never a flat wall) followed by the engine
  through the clip. The anchor (the track itself when no anchor is given) or
  the mark moves with it: the subject is held still. `follow=0.5` takes out
  half its motion; `follow=0` only measures.
- `EDIT.tracked(f, "name")`: where that point is on the stage at f (x, y),
  for words or a shape pinned to it; None when it is not on screen.
- `ad.track(source, (x, y), at=, frames=, speed=)`: the point alone,
  `.at(k)` in source fractions. A point lost is held and said on stderr:
  pick another, or cut before it.
- `region=(x, y, w, h[, degrees])`: a box of skin, a label, a screen in the
  first frame, followed as a surface that moves, turns and changes size.
  `EDIT.region(f, "name")` gives it on the stage at f: `centre`, `corners`,
  `size` (pixels), `rotation` (degrees clockwise) and `scale` against the
  first frame, `confidence` (under 0.3: lost, the pose held and said on
  stderr with the frames). Draw a patch or a label at `centre`, sized by
  `size`, turned by `rotation`; None when the clip is not on screen.
- `hold=` (0..1) lets the region drive the clip's framing: the picture moves
  so the region stays where it first is on the stage (1: nailed; 0.5: half
  its travel). `steady=True` also undoes its turn and scale. The picture
  then slides past its edges, folded back by `edge="mirror"`: give the clip
  `scale=` enough to cover the region's travel times `hold`, and look at the
  ends. Not with a `track` that the clip follows (`follow=0` keeps it measured).

## Grade

- `tone=ad.tone(exposure=, contrast=, saturation=, temperature=, tint=,
  lift=, gamma=, gain=)` on a clip, a group (every clip inside) or the edit
  (all): stops and shifts add outward, factors multiply. Grade cameras
  together per clip, then the film's look on the edit.

## 9:16

`tall = EDIT.tall` gives one window per clip, held from its cut (never moving
inside one), centred on the clip's `tall=(x, y)` source point, else its region's centre, its track,
mark or anchor, kept inside the stage; a clip entered by a dissolve keeps the
window it dissolves from. Each clip is decoded sharp for the window's zoom.
Set `tall=` where the subject is off the anchor; size values per format
with `ad.pick(wide, tall)` (a matched circle is far bigger in a phone's width).
`check --format 9x16` measures that windows change only on cuts.

## Moves (between two clips)

| Move | What |
|---|---|
| `ad.whip("left", frames=8)` | flies out left, the next flies in from the right |
| `ad.spin(90, frames=10)` | a turn through the cut |
| `ad.zoom(2.5, frames=8)` | the outgoing grows, the incoming lands big and settles |
| `ad.punch(0.12, frames=6)` | an impact: the incoming lands bigger, settles |
| `ad.dissolve(12)` | not motion, the cheap way in most films (aubadream-motion `transitions.md`) |
| `ad.Move("drift", before=10, after=6, out=(dx, dy, scale, deg), into=(...), blend=2)` | your own |

Every move turns about the clip's mark (else the centre) and blurs by its own
speed: the blur is measured from how far the frame's corners travel within
the shutter (`shutter=0.5`, up to 32 taps). `edge="mirror"` (default) folds
the picture back where a move would leave the source; under a slow move a
picture smaller than the frame shows that fold: keep matched marks big
enough to cover, or `edge="black"`.

## Mistakes

- A move longer than its clip is cut by the next cut (as an editor's is); a
  dissolve must fit on both sides.
- Paths are from the film's folder; `at` + the clip's length past the
  video's end holds its last frame (said once on stderr).
- `look` at frame-by-frame sheets around each move before judging it.

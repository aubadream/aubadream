# Camera language

In a flat shot the camera is `ad.View` (`aubadream-creator`,
`references/view.md`): the same language, `ad.path` between two views. The
9:16 window (`tall`) is the exception: it never moves.

Do not forbid camera moves: make them well. Two
framings of one room cut one after the other, where one camera should pull
out, is the mistake; so is a camera that floats for no reason.

## Move, cut or hold

| You want to say | Do |
|---|---|
| these two framings are one place (a detail, then its room) | **move**: pull out or push in |
| look closer: a realisation, a feeling | **move**: push in on the face or the thing |
| follow something that travels | **move**: pan or truck with it |
| there is more just outside the frame | **move**: reveal it |
| another place, another time, another point of view | **cut** (or a transition: [transitions.md](transitions.md)) |
| the action itself is the interest | **hold**: a still camera is a choice |

## A move done well

- **One reason, one move at a time.** Name it in the shot's docstring.
- **It starts at rest, eases, and settles** (`path` does by default), then
  holds 12 frames or more before the cut.
- **It is felt**: the framing's height changes by 1.3 times or more, or the
  angle by 10 degrees or more. A 5 % creep reads as drift, not as intent.
- **No aimless motion**: no float, no wobble, no slow zoom on a static card,
  no handheld shake except on an impact. Something in the scene still acts.
- **It goes around things**, never through them (3D:
  `python -m aubadream check` finds a camera inside a solid).
- **What must be read is read at rest**: the move ends before the text or the
  face matters.
- Start and land on beats, and date both in `EVENTS` for the sound.

| Move | Frames | Meaning |
|---|---|---|
| push in | 24 to 48 | focus, realisation |
| pull out, big reveal | 48 to 96 | context, scale, loneliness |
| pan or truck to another subject | 16 to 32 | "and this" |
| orbit, up to 45 degrees | 48 to 96 | the volume, importance |
| crane up or down | 32 to 64 | an opening, an ending |
| dolly zoom (`lens` 0 to 1) | 24 to 48 | vertigo, a drawing opening into depth |
| whip | 4 to 10 | energy: a transition |

## How

Two framings and the frames between them. It works the same for
`ad.World` (`w.shoot(cam)`) and 3D (`sdf.shoot(scene, cam)`).

```python
from aubadream.cam import Camera, path
from aubadream.keys import overshoot

CLOCK = Camera.look(eye=(-0.5, -0.9, 0.9), target=(-0.9, 0.0, 0.75), fov=34)
ROOM = Camera.look(eye=(0.9, -2.9, 1.7), target=(0.0, 0.0, 0.9), fov=36)
```

```python
# in frame(f): hold on the clock, pull out to the room, settle
cam = path(f, [(24, CLOCK), (72, ROOM)])
```

- `Camera.look(eye, target, fov)`: where the camera is and what it sees
  (metres, x right, y into the picture, z up).
- `path(f, keys, ease=smooth)`: still before the first key and after the
  last. The height changes by equal ratios, angles turn the short way.
- Several keys stop at each one: for one continuous move use two keys, or an
  orbit written by hand (`Camera(target, height, yaw=ad.kf(...))`).
- `here.toward(there, t)`: your own curve (an `overshoot` that settles).
- A flat 2D painting: `plate.pose(x, y, scale=ad.kf(f, keys, smooth),
  pivot=...)`, painted at the largest scale it will be shown.

## Shot sizes (choose per shot, vary between neighbours)

| Size | Shows | Says | Typical use |
|---|---|---|---|
| extreme wide | the place; subject tiny | scale, solitude | opening a place |
| wide / full | whole subject and surroundings | geography, action | where is everyone |
| medium | about waist up, or an object with its table | relation, doing | most actions |
| close-up | face, or the object filling the frame | feeling, importance | reactions, the point |
| extreme close-up / insert | eyes, a detail, a button | look at exactly this | a clue, a trigger |

Reference: bhphotovideo.com "Filmmaking 101: Camera Shot Types". Grammar:
open wide to place, move closer as stakes rise, release wide at the end.

## Angles

| Angle | Reads as | With `ad.Camera` |
|---|---|---|
| eye level | neutral | `pitch=0`, target at the subject's eyes |
| high, looking down | weak, mapped, overview | `pitch` 20 to 60 |
| low, looking up | power, awe | negative `pitch`, target high |
| top down | pattern, plan | `pitch` 90 (use 89) |
| dutch (tilted) | unease; rare | `roll` 5 to 15 |

Lens: `lens=0` flat like a poster; a small `fov` (20 to 30) calm and
compressed; a large one (50 and more) tense and deep.

## Continuity between shots

- **180 degree line**: draw the line between two characters (or along the
  direction of travel). Keep every camera on one side: who is left stays
  left; movement left to right stays left to right.
- **30 degree rule**: two shots of the same subject differ by at least 30
  degrees of angle, or clearly in size; less reads as a jump.
- **Eyeline match**: if a character looks right and up, the next shot shows
  the thing low left looking back, or placed where the eyes pointed.
- **Lead room**: more space in front of a gaze or a movement than behind.
- Crossing the line needs a neutral shot on the axis, or a visible move.

Source: backstage.com/magazine/article/continuity-editing-guide-75720.

## Check a move

`look` a frame every 8 across the move (`look s1:24-72:8`): the framing
changes steadily, the subject never leaves it, no edge of a card or hole in
the set appears, and the last frame is a good picture on its own.

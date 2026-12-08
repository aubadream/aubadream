# Camera language

## The owner's rule: the camera is still

Keep the camera still unless the user asks for camera moves. The owner,
2026-12-04: "stop moving the cameras of your animations, it is strange".
Events come from the **scene**: something enters, lights, falls, opens,
counts, changes colour. No slow zoom on a static card, no drifting pan to
fake life, no handheld wobble. A **cut** to another framing is not a camera
move and stays encouraged. An asked move has one reason and one direction,
and settles.

Say in your report that the camera is still; offer a move only as a choice.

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
| top down | pattern, plan | `pitch` 90 (use 89) with flat cards |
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

## A new framing with a still camera

Cut between fixed cameras:

```python
# in frame(f): wide for a bar, then a close-up from the next bar
close = f >= ad.BAR
cam = ad.Camera(target=(1.5, 0.0, -2.0) if close else (0.0, 0.0, 0.0),
                height=4.5 if close else 10.8, lens=1.0, fov=30.0)
```

In a flat 2D shot, re-pose the painting about the detail (paint it at 2
times its shown size, or it goes soft):

```python
# in frame(f): punch in on the point (px, py) of a full-frame painting, on a bar
zoom = 1.0 if f < ad.BAR else 2.2
px, py = (0.5, 0.5) if f < ad.BAR else (0.68, 0.42)
im = over(ad.Screen(), self.art.pose(960, 540, scale=zoom, pivot=(px, py)))
```

## If the user asks for a move

| Move | Meaning | How |
|---|---|---|
| push in | realisation, focus | `height` 10 to 15 % smaller over 1 to 2 bars, `smooth` |
| pull out | context, ending, loneliness | the reverse |
| pan / truck | follow, discover | move `target` x; cards give parallax ([parallax.md](parallax.md)) |
| dolly zoom | vertigo, 2D opening into depth | `lens` 0 to 1 |
| whip | energy, a transition | 4 to 10 frames ([transitions.md](transitions.md)) |

One move at a time, motivated by something in the scene, starting and
ending at rest, and finished before anything must be read.

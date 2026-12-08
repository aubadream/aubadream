# Acting: eyes, face, hands

The eye goes to the eyes. A body moving under a frozen face is a doll.

## The order of a reaction

| Frame | What |
|---|---|
| 0 | the cause appears |
| 4-6 | **eyes** move to it (a dart, 1-2 f, no in-betweens) |
| 6-8 | brows react |
| 8-14 | **head** follows, a small dip on the way |
| 10-18 | chest, then arms |
| 14-24 | hands and fingers, then hair and cloth settle |
| then | a hold of 8-20 f: let the thought land, then decide |

In life the eyes start a gaze shift about 20-40 ms before the head
(PMC2605952): one frame. Lead 3-6 frames in animation so it reads.

## Blinks

Real blinks last about 0.3 s, closing about twice as fast as opening
(0.10 s down, 0.21 s up), 12-20 a minute (PubMed 17598124; PMC10466800).

| Frames | Eye |
|---|---|
| 1 | `half` |
| 2 | `closed` |
| 2-3 | `half` |

- Every 3-5 s, uneven; never both characters on the same frame.
- Blink on a head turn, a change of thought, before a surprise. A stare
  with no blink for a whole shot only when the stare is the point.
- `rig.act`, `rig.walk` and `rig.alive` blink by themselves. Each rig
  with eyes built in a shot's `setup()` has its own beat (the first closes
  at frame 23, the second at 17). One rig drawn as two beings:

```python
a = self.rig.act(f, KEYS_A)
b = self.rig.act(f, KEYS_B, seed=3)          # walk and alive take seed too
```

- A blink on your frame: `blinking=False` on `alive`, then swap the eyes
  `half`, `closed`, `half`.

## Eyes that look

Saccades jump: 20-200 ms by size (1-5 f), then hold on the target. Eyes
never glide slowly unless following something moving. A rig with only
`open/half/closed` cannot dart: use its extra drawings if it has them
(`wide`, gaze variants), turn the head 3-6 degrees on 2 f, or build the
face from the body kit, whose pupils take `look_x`, `look_y`
(aubadream-creator, `body-kit.md`).

## Brows and mouth

| Feeling | Brows | Eyes | Mouth | Body |
|---|---|---|---|---|
| surprise | raised, snap up | wide | `o` | back, hands open |
| joy | raised | open or happy | `smile`, `a` laughing | up, wide, bounce |
| anger | angry, down | open | `frown`, `a` | forward, fists |
| sadness | sad | half | `frown` | curl, head down |
| thought | one raised | half, away | `m` | hand to chin, head tilt |
| effort | angry | squeezed | clenched | everything into the load |

Brows change 2-4 f before the mouth. A face changes with every beat of
action; hold a face at least 8 f.

## Hands

- Shape follows intent: relaxed hanging, `open` offering, `palm` to the
  viewer for a stop or a shrug, `point`, `fist`.
- Hands drag the forearm by 2-3 f; fingers open last.
- A pointing arm, head and eyes aim at the same target; the other hand
  does something else, never a mirror.
- A shrug: shoulders up (one higher), forearms open, palms to us, head
  tilts, brows up, mouth down; then all drops, hands last.

## Big takes

A take: hold (6 f), squash down (4), snap up and past (2-3, on ones), a
shaking settle (8-12). Eyes lead. On a rig: crouch and recoil with joint
turns, change drawings on the snap; never swell the body.

## Listening is acting

The other character reacts 4-8 f after the speaker's accent: a nod, a
glance, a blink. Nobody freezes while another talks.

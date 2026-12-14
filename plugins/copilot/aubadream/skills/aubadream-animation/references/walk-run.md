# Walk, run, idle

## Walk: speeds (frames per step, 24 fps)

From Richard Williams's timing guide (*The Animator's Survival Kit*, as
tabled at animation.monmouth.edu/instruct/animation/walk-cycle): 8 a
slow run or cartoon walk, **12 the natural brisk walk**, 16 a stroll, 20
elderly or tired, 24 a slow step. Cycle = two steps.

## The four poses of each step (cycle of 24)

| Frame | Pose | Body | Feet | Arms |
|---|---|---|---|---|
| 0 | contact | middle height | front heel strikes, back toe on ground, widest | opposite to legs, widest |
| 3 | down | lowest, knee bends under weight, head dips | front foot flat, back foot lifting | swinging |
| 6 | passing | rising, on one straight leg | free leg passes, knee bent | near the body |
| 9 | up | highest | push off the toe, free leg reaches | opposite swing |
| 12 | contact, other foot | the mirror | | |

The head bobs twice a cycle; the shoulders counter the hips; the
forearms lag the upper arms; hair bounces once per step.

## A walk that travels, on the mannequin

The mannequin is a jointed doll: it teaches the timing. A being in a film
walks as one soft skin (aubadream-creator, `soft-body.md`, `body.walk`).

```python
import aubadream as ad
import aubadream.rig.mannequin as dream

NAMES = ("contact", "down", "passing", "up")
STEP = 3                                                    # frames a pose: 12 a step
WALK = [(STEP * i, f"side.walk_{1 + i // 4}_{NAMES[i % 4]}") for i in range(8)]
WALK += [(8 * STEP, "side.walk_1_contact")]                 # the cycle's end like its start

class Shot:
    n = 2 * ad.BAR
    EVENTS: list[ad.Event] = [(f, "step", {}) for f in range(0, 80, 4 * STEP)]

    def setup(self) -> None:
        self.rig = ad.Rig(dream, size=800, views=["side"])
        self.paper = ad.Shader("return vec4(c * (p.y > 1000.0 ? 0.85 : 1.0), 1.0);", c="#efe6d8")

    def frame(self, f: int) -> ad.Screen:
        pose, x = self.rig.walk(f, WALK, ad.linear, period=8 * STEP, x0=250, scale=0.8)
        return self.rig.draw(ad.Screen().layer(self.paper), pose, x, y=1000, scale=0.8)
```

`rig.walk` moves the body by what the planted foot pushes back: never
move it at a guessed speed. With the library poses it covers about 0.8
rest heights per cycle (0.4 a step, like a person), whatever the `STEP`.
`ease=ad.linear`; the keys already hold the spacing. `scale` is passed to
both `walk` and `draw`. Facing left: `flip=True` in both.

Walk on the spot with a moving ground: `rig.walk` with `x0=0`, draw the
figure at a fixed `x`, shift the ground by `-x`.

## Character walks

| Mood | Change |
|---|---|
| happy | STEP 3, bounce up higher (turn knees on `up`), arms wide, head up |
| tired, sad | STEP 5, `side.sad` spine mixed in with `lerp`, little arm swing, head low |
| sneaking | STEP 6-8, deep knees, high lift, hold on passing |
| heavy | STEP 5, deeper down, slow up, a `shake` on each contact |

## Run

Poses per step: contact, down, push, flight (both feet off the ground).
Body leans forward, elbows bent near 90, bigger swings. Frames per step: 8
(`STEP = 2`) a run, 12 a jog, 4-6 a sprint on ones.

```python
KINDS = ("contact", "down", "push", "flight")
RUN = [(2 * i, f"side.run_{1 + i // 4}_{KINDS[i % 4]}") for i in range(8)] + [(16, "side.run_1_contact")]
```

`rig.walk` carries the flight: with no foot down, and on the landing
frame, the body keeps the mean speed of the stance it left. The mannequin
covers about 0.85 rest heights a step (4 m/s at `STEP = 2`, 3 at 3).
Check with `python -m aubadream.anatomy motion ... --airborne`
([verify.md](verify.md)).

## Idle

Never a statue; never a metronome.

| Layer | Values |
|---|---|
| breath | resting adults breathe 12-20 times a minute: a cycle of 72-120 f. Shoulders 1-3 degrees, torso and head 1-2, as a sine |
| blink | every 3-5 s, uneven ([acting.md](acting.md)) |
| weight shift | every 2-4 s, 12-16 f: hips to one leg, shoulders counter |
| glance | eyes then head to something, hold 1-2 s, back |
| fidget | one small action every 2 bars (scratch, adjust, tap) |

```python
b = math.sin(2 * math.pi * f / 80)                   # one breath in 80 frames
pose = pose.turned({"shoulder_right": -2 * b, "shoulder_left": 2 * b, "torso": 1.2 * b, "head": -1.2 * b})
```

A loop of `n` frames: every period divides `n`.

# Jump, fall, throw, turn: on the one-skin body

A being is one soft skin over muscles and bones (aubadream-creator,
`soft-body.md`): jump, throw and turn are written as poses of
`aubadream.body`, keyed with `body.Timeline`, drawn in `setup()`, never as
a jointed cut-out. Frames, eases, anticipation and lags: the other
references; here are the numbers and the traps of these three actions.

## Gravity, in frames

Everything falls at the same rate, whatever it weighs: `frames = fps *
sqrt(2 h / 9.81)` (24 fps below; use `ad.FPS`).

| Fall of | 0.25 m | 0.5 m | 1 m | 2 m | 3 m | 5 m |
|---|---|---|---|---|---|---|
| frames | 5 | 8 | 11 | 15 | 19 | 24 |

A jump of height h flies twice that: 0.25 m 11 f, 0.5 m 15 f, 1 m 22 f.
Adults' standing jumps of 34-38 cm fly 0.52-0.55 s, 13 f (Linthorne,
*Am. J. Physics*, 2001). Rising spacing is `ad.ease_out`, falling is
`ad.ease_in`: a parabola `4 u (1 - u)` for u 0..1.

A 1.7 m adult (`Build()`) is 830 model units: `M = 830 / 1.7 * build.scale`
units a metre, and `M * SIZE / 1216` pixels a metre in a picture of side
`SIZE` (about `0.4 * SIZE`).

## Standing jump (2 bars at most)

Key poses, each a `Pose` (angles in degrees, `+flex` bends forward; the
drawings show the shapes: crouch, long push, tuck, deep landing):

| Frame | Pose | Note |
|---|---|---|
| 0-3 | `stand` | |
| 3-10 | `crouch`: hips 75, knees 115, ankles +22, spine 28, arms back | anticipation, 6-10 f; head nods |
| 14 | `push`: legs straight, ankles -45 (toes), arms up 165 | takeoff, body long, 3-4 f |
| 14-28 | `air`: hips 35, knees 70, arms 150, at 20 | flight 14 f |
| 28-31 | to `land`: hips 85, knees 125, spine 32 | contact; deepest 3-4 f after |
| 31-40 | to `stand` | recover, overshoot up a little |

```python
def legs(p: body.Pose, hip: float, knee: float, ankle: float) -> body.Pose:
    for s in "LR":
        p.set(f"hip_{s}", flex=hip).set(f"kn_{s}", flex=knee).set(f"an_{s}", dorsi=ankle)
    return p

crouch = legs(body.stand(sk), 75, 115, 22)
crouch.spine(bend=28).look(nod=-12)
line = body.Timeline(sk, [(0, stand), (10, crouch), (14, push), (20, air), (28, air), (31, land), (40, stand)])
```

**The body does not leave the ground in the pose**: a pose is grounded (the
lowest sole on the floor, `Pose.ground`) and a `move(dy)` up is cancelled
by it. Draw every pose grounded and lift the **picture** on the screen: the
canvas has little room over the head, and a lifted figure would be cut.
Hips ride a parabola; the shadow stays on the floor and thins with height:

```python
def lift_px(f: int) -> float:              # 0.45 m jump, 14 f of flight from OFF
    u = (f - OFF) / AIR
    return 0.45 * M * SIZE / 1216 * 4 * u * (1 - u) if 0 <= u <= 1 else 0.0
# frame(f): plate.at(X - SIZE / 2 + x, GROUND - body.ground_px(SIZE) + y - lift_px(f))
```

Draw all frames at once in `setup()` (`body.frames`, `step=1` for the
flight and landing, 2 elsewhere); `frames(push_at=...)` gives hair and cloth
the body's acceleration, so they lag the takeoff and flap on the landing.
Heavier landing: deeper, longer, a `shake`, dust ([elements.md](elements.md)).
A forward jump adds travel to `x`, steady in the air, none on the ground.

## Overhand throw

A pitcher's windup takes about 1.5 s, the arm's acceleration about 50 ms
(1 frame!), the follow-through about 350 ms (8 f) (*Am. J. Sports Med.*
1985, PubMed 4025673). Animate that contrast.

| Frame | Pose | Hand |
|---|---|---|
| 0-4 | stand, ball in hand | |
| 4-14 | wind-up: weight back, spine turned away, front leg stepping | behind and above the shoulder, **elbow bent** |
| 14-18 | hold, deepen 4 degrees | |
| 20 | breakdown over the top | high, over the head |
| 21 | **release**, ball leaves | in front, arm straight |
| 21-29 | follow-through across the body, trunk folds | low, across |
| 29-39 | recover | stand |

Send the hand to a point beside the shoulder: the elbow and the shoulder
follow, so the arm cocks and snaps through; the elbow bends toward `hint`:

```python
def throw(dz: float, dy: float, lean: float, turn: float, hint: tuple[float, float, float]) -> body.Pose:
    p = body.stand(sk, "L").spine(bend=lean, turn=turn)   # weight on the front leg
    p.look(turn=-.6 * turn)                               # the head keeps its eyes on the target
    base = body.solve(sk, p)
    p.reach("R", body.aim(base, "R", "shoulder", (0, dy, dz)), hint=hint, hand=True)
    return p.hand("R", "grip")

cock = throw(-190, -150, -8, -40, (0, 1, -1))   # dz toward the front, dy down, in units
top, release, follow = throw(70, -230, 8, 20, (0, 1, -.3)), throw(300, -170, 22, 30, (0, 1, 0)), throw(150, 220, 38, 45, (0, -1, 0))
```

Keep the cock inside about 70 % of the arm's length so the elbow is bent;
a target at full length gives a stiff arm out. Spine turn, hips and the
step lead the arm by 2-4 f. Look at the arm at 10, 20, 21, 25, 29 at full
size before anything else.

The ball is not part of the skin: a disc over the figure. In hand it sits
on the palm, `res.at("wr_R", sk.J["hd_R"])`, projected to the screen; from
the release it flies in closed form:

```python
from aubadream.body.march import project_xy

def palm(res: body.Resolved) -> tuple[float, float]:         # in setup(): stage pixels, facing right (yaw 90)
    cx, cy = project_xy(res.at("wr_R", sk.J["hd_R"]), 90.0, 0.0)
    return X - SIZE / 2 + float(cx) * SIZE / 1216, GROUND - body.ground_px(SIZE) + float(cy) * SIZE / 1216

t, ppm = f - RELEASE, M * SIZE / 1216                        # frames since, pixels per metre
vx, vy, g = 7.0 * ppm / ad.FPS, -3.0 * ppm / ad.FPS, 9.81 * ppm / ad.FPS**2
x, y = hx + vx * t, hy + vy * t + 0.5 * g * t * t            # (hx, hy): the palm at RELEASE
```

Lay it with an `ad.Shader` disc at `(x, y)` (a small `smoothstep` circle).

**Catch**: the mirror: the hands reach out 6-8 f early, give way 4-6 f on
contact (the ball and hand travel together), the torso recoils.

## Turn

One skin turns for real: no cuts, no views. The picture's `yaw` runs (0
faces us, 90 right, -90 left, 180 back) and the pose turns with it:

```python
yaw = body.track([(0, 90), (12, 90), (30, 0)], f)          # facing right, then to us, eased
```

The head leads (`p.look(turn=...)` 4-6 f ahead of the yaw), then the
shoulders, then the hips; the feet move last. Keep each sole where it was
on the floor until it steps: `p.plant(side, x, z, yaw=...)` with the foot's
own turn. Dip the knees from 6 to 12, rise past upright, settle; a blink
at the start. A fast turn: 8 f, one step; hair and cloth (`ChainSim`) swing
on past the stop. Drawing every frame is `body.frames(..., lambda f: yaw_at(f))`.
Never swap drawings, never stretch the picture to fake a turn.

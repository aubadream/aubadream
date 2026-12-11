# Jump, fall, throw, turn

## Gravity, in frames

Everything falls at the same rate, whatever it weighs (24 fps, 9.81 m/s2):
frames = 24 * sqrt(2 h / 9.81).

| Fall of | 0.25 m | 0.5 m | 1 m | 2 m | 3 m | 5 m |
|---|---|---|---|---|---|---|
| frames | 5 | 8 | 11 | 15 | 19 | 24 |

A jump of height h flies twice that: 0.25 m 11 f, 0.5 m 15 f, 1 m 22 f.
Adults' standing jumps of 34-38 cm fly 0.52-0.55 s, 13 f (Linthorne,
*Am. J. Physics*, 2001). Rising spacing is `ad.ease_out`, falling is
`ad.ease_in`: a parabola `4 u (1 - u)` for u 0..1. Pixels per metre: the
figure's height on screen over its height in metres.

## Standing jump (2 bars at most)

| Frame | Pose (library, side) | Note |
|---|---|---|
| 0-3 | `stand` | |
| 3-10 | to `jump_crouch` | anticipation: arms back, 6-10 f |
| 14 | `reach_up` | takeoff, body long, 3-4 f push |
| 14-28 | `jump_air` at 20, `reach_up` at 26 | flight 14 f; hips on a parabola |
| 28-31 | to `land` | contact, deepest 3-4 f after touching |
| 31-40 | to `stand` | recover, overshoot up a little |

Heavier landing: deeper, longer, a `shake`, dust ([elements.md](elements.md)).

The figure flies by its anchor, feet pinned on the ground (`self.pose(f)`
is the keyed pose, `.grounded("foot_right", "foot_left")`, then
`self.rig.planted(it, "side.stand")`):

```python
def anchor(self, f: int) -> tuple[float, float]:
    """On the spot (the pose is planted); in flight the hips ride a parabola."""
    if OFF <= f < OFF + AIR:
        u = (f - OFF) / AIR
        lift = 0.45 / 1.7 * self.height_px() * 4 * u * (1 - u)       # a 0.45 m jump, a 1.7 m figure
        hips = [self.rig.at(self.pose(k), "pelvis", X, Y, SCALE)[1] for k in (OFF, f)]
        return X, Y - lift - (hips[1] - hips[0])
    return X, Y
```

`height_px()` is `self.rig.height["side"] * self.rig.k * SCALE`.

## Overhand throw

A pitcher's windup takes about 1.5 s, the arm's acceleration about 50 ms
(1 frame!), the follow-through about 350 ms (8 f) (*Am. J. Sports Med.*
1985, PubMed 4025673). Animate that contrast.

| Frame | Pose | torso, upper arm, elbow bend |
|---|---|---|
| 0-4 | stand, ball in hand | |
| 4-14 | wind-up: weight back, front foot stepping | 190, -140, 90 |
| 14-18 | hold, deepen 4 degrees | |
| 20 | breakdown over the top | 178, 185, 100 |
| 21 | **release**, ball leaves | 164, 130, 20 |
| 21-29 | follow-through across the body | 145, 40, 30 |
| 29-39 | recover | stand |

Write them with `rig.aimed(stand, {"torso": t, "arm_right_upper": u,
"arm_right_lower": u + bend, ...legs})`: the arm passes over the top by
itself between 14 and 21. The ball: held at
`rig.at(pose, "hand_right_middle_1", ...)` up to the release, then
closed form from the release frame:

```python
t, m = f - RELEASE, self.height_px() / 1.7                   # frames since, pixels per metre
vx, vy, g = 7.0 * m / ad.FPS, -3.0 * m / ad.FPS, 9.81 * m / ad.FPS**2
im.layer(self.ball.pose(hx + vx * t, hy + vy * t + 0.5 * g * t * t))
```

**Catch**: the mirror: the hands reach out 6-8 f early, give way 4-6 f on
contact (the ball and hand travel together), recoil the torso.

## Turn

Views are separate drawings: a turn is a series of cuts, hidden by a
blink and a dip. Facing left to right, 1 bar:

| Frame | View, flip |
|---|---|
| 0-11 | side, left (eyes half at 11) |
| 12-14 | three_quarter, left; eyes closed 12-16 |
| 15-17 | front |
| 18-20 | three_quarter, right |
| 21- | side, right |

Each view held 3 f. Dip the knees from 6 to 12, rise past upright at 26,
settle at 30; head leads the dip. A fast turn: skip front, 2 f a view, or
a smear. Never blend views, never stretch the drawing to fake a turn.

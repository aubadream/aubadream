# Four legs

Draw a living animal as **one soft skin**: [quadruped-skin.md](quadruped-skin.md)
(a whole walking dog). The rig below is for built things (a toy, a robot) and
for the timing.

## Build: the hind leg is not the front leg

- Front: shoulder, upper arm down and **back** to the elbow, forearm
  straight down to the wrist, then paw or hoof. Folds the foot back.
- Hind: thigh down and **forward** to the knee (against the belly), shank
  down and **back** to the hock (the heel, high), long foot bone down. A
  Z. Dogs, cats, horses stand on their toes.
- Far legs behind the body, near legs in front; each a mirror, not a copy.

## Footfalls

Phase = fraction of the cycle when each foot lands. LH left hind, LF left
front, RH, RF. Facing right, the **near** side is the right side.

| Gait | Order and phases | On the ground (duty) | Air |
|---|---|---|---|
| walk | LH 0, LF .25, RH .5, RF .75 (4 even beats, lateral) | 0.6-0.7 | never |
| trot | LH+RF 0, RH+LF .5 (diagonal pairs) | 0.3-0.55 | between pairs |
| pace | LH+LF 0, RH+RF .5 (same side; camels) | about half | yes |
| canter, right lead | LH, then RH+LF together, then RF, air | about 0.3 | once |
| gallop, transverse (horses) | LH, RH, LF, RF, air | to 0.2 | once, legs gathered |
| gallop, rotary (dogs, deer) | RH, LH, air (stretched), LF, RF, air (gathered) | short | twice |

Sources: PMC10451235 (2023) for horse gaits and duty; Wikipedia "Lead (leg)" and Veterian Key "Locomotion and athletic
performance" for dogs' rotary patterns.

Walk cycle default 24 f; trot 16 f; gallop 12-16 f, on ones. The head and
neck counter the front legs; the back flexes in a gallop (dog, cat) and
barely in a horse; the tail follows, tip last.

## A free rig walks only if you move it

`rig.walk` travels on the humanoid template's feet; a `free` rig's feet
are not known, so it stays at `x0` (by design: its gaits differ). Compute
the paws and move the anchor: a planted paw slides back, relative to the body, at exactly the
speed the body advances. Per leg, a target path and a two-bone reach:

```python
CYCLE, DUTY, STRIDE, LIFT = 24, 0.65, 100.0, 34.0     # frames, ground share, drawing units
PHASE = {"hind_far": 0.0, "front_far": 0.25, "hind_near": 0.5, "front_near": 0.75}
BEND = {"front": -1.0, "hind": 1.0}                   # elbow points back, knee points forward

def paw_path(t: float) -> tuple[float, float]:
    """Cycle phase (0 = touchdown) -> offset from rest (x forward, y down)."""
    if t < DUTY:
        return STRIDE / 2 - STRIDE * t / DUTY, 0.0
    u = (t - DUTY) / (1 - DUTY)
    return -STRIDE / 2 + STRIDE * u * u * (3 - 2 * u), -LIFT * math.sin(math.pi * u)

def reach(dx: float, dy: float, l1: float, l2: float, bend: float) -> tuple[float, float]:
    """Directions (0 down, 90 forward) of two bones ending at (dx, dy) from their joint."""
    d = max(abs(l1 - l2) + 0.01, min(math.hypot(dx, dy), l1 + l2 - 0.01))
    up = math.atan2(dx, dy) + bend * math.acos((l1 * l1 + d * d - l2 * l2) / (2 * l1 * d))
    low = math.atan2(dx - l1 * math.sin(up), dy - l1 * math.cos(up))
    return math.degrees(up), math.degrees(low)
```

In the shot, bones named as your rig names them (here `<leg>_upper`,
`_lower`, `_paw`); in `setup()`, `self.pivot = {b.partition(".")[2]: p
for b, p in self.rig.spec.views["side"].pivots.items()}`:

```python
t = f / CYCLE
bob = 9.0 + 5.0 * math.cos(4 * math.pi * t)            # body low enough to reach; two bobs a cycle
dirs: dict[str, float] = {}
for leg, offset in PHASE.items():
    a, b, c = (self.pivot[f"{leg}_{p}"] for p in ("upper", "lower", "paw"))
    dx, dy = paw_path((t - offset) % 1.0)
    dirs[f"{leg}_upper"], dirs[f"{leg}_lower"] = reach(
        c[0] - a[0] + dx, c[1] - a[1] + dy - bob, math.dist(a, b), math.dist(b, c), BEND[leg.split("_")[0]])
    dirs[f"{leg}_paw"] = (58.0 if leg.startswith("front") else 14.0) - 1.6 * max(-dy, 0.0)  # folds in swing
view = self.rig.spec.views["side"]
pose = self.rig.aimed(self.rig.pose("side.rest"), dirs).grounded().moved(0.0, bob / self.rig.height["side"])
# anchor: x = x0 + STRIDE / (DUTY * CYCLE) * self.rig.k * scale * f
```

A leg drawn nearly straight cannot reach the stride's ends: lower the
body (`bob`) or shorten `STRIDE`, else the paw slides. Check a planted
paw's `rig.at` stays put ([verify.md](verify.md)). For trot or gallop,
change `PHASE`, `DUTY`, `CYCLE`; add a body arc in the air.

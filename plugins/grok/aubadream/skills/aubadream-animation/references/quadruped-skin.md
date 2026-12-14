# Four legs in one soft skin

A living animal is never a cut-out of jointed pieces: every bone is a
tapered capsule of **one** smooth union in one shader, so there is one
contour and no seam at any joint. The far legs are a second, darker layer
behind. Only eyes and nose are drawn apart. Gaits and footfalls:
[quadruped.md](quadruped.md); the same union draws a bird or a fish
([bird-fish.md](bird-fish.md)).

A walking dog, side view, `shots/dog.py`:

```python
import math

import aubadream as ad

CYCLE, DUTY, STRIDE, LIFT, GROUND = 24, 0.65, 130.0, 55.0, 880.0
PHASE = {("hind", 1): 0.0, ("front", 1): 0.25, ("hind", 0): 0.5, ("front", 0): 0.75}  # 1: the far side
ROOT = {"front": (1080.0, 650.0), "hind": (780.0, 660.0)}
BONES = {"front": (112.0, 118.0), "hind": (120.0, 128.0)}
BEND = {"front": -1.0, "hind": 1.0}  # the elbow points back, the knee forward
FOOT = 30.0  # the ankle's height over the ground

SKIN = """float d = 1e5;
for (int i = 0; i < bones_n; i++)
    d = smin(d, sdTaper(p, bones[i].xy, bones[i].zw, radii[i].x, radii[i].y), 26.0);
return over(fill(col, d), fill(ink, d - 6.0));"""


def paw(t: float) -> tuple[float, float]:
    """Cycle phase (0 = touchdown) -> offset from rest (x forward, y down)."""
    if t < DUTY:
        return STRIDE / 2 - STRIDE * t / DUTY, 0.0
    u = (t - DUTY) / (1 - DUTY)
    return -STRIDE / 2 + STRIDE * u * u * (3 - 2 * u), -LIFT * math.sin(math.pi * u)


def knee(a: tuple[float, float], b: tuple[float, float], one: float, two: float, bend: float) -> tuple[float, float]:
    """Where two bones from a reaching b meet."""
    d = max(abs(one - two) + 0.01, min(math.dist(a, b), one + two - 0.01))
    at = math.atan2(b[0] - a[0], b[1] - a[1]) + bend * math.acos((one * one + d * d - two * two) / (2 * one * d))
    return a[0] + one * math.sin(at), a[1] + one * math.cos(at)


type Bone = tuple[tuple[float, float, float, float], tuple[float, float]]


def bone(a: tuple[float, float], b: tuple[float, float], ra: float, rb: float) -> Bone:
    return (a[0], a[1], b[0], b[1]), (ra, rb)


def leg(kind: str, far: int, f: float, bob: float) -> list[Bone]:
    dx, dy = paw((f / CYCLE - PHASE[kind, far]) % 1.0)
    root = (ROOT[kind][0] - 36 * far, ROOT[kind][1] + bob)
    ankle = (ROOT[kind][0] - 36 * far + dx, GROUND - FOOT + dy)
    mid = knee(root, ankle, *BONES[kind], BEND[kind])
    toe = (ankle[0] + 34, ankle[1] + 16 + 0.3 * -dy)
    top = 60.0 if kind == "hind" else 46.0
    return [bone(root, mid, top, 24.0), bone(mid, ankle, 23.0, 15.0), bone(ankle, toe, 17.0, 14.0)]


def layer(bones: list[Bone], color: str) -> ad.Shader:
    return ad.Shader(SKIN, defs=ad.SHAPES, bones=[b for b, _ in bones], radii=[r for _, r in bones], col=color,
                     ink="#2a1c14")


class Shot:
    n = 2 * ad.BAR
    EVENTS: list[ad.Event] = [(0, "walk", {})]

    def setup(self) -> None:
        self.ground = ad.Shader("return vec4(c * (p.y > 896.0 ? 0.86 : 1.0), 1.0);", c="#e8eadf")

    def frame(self, f: int) -> ad.Screen:
        bob = 8.0 * math.cos(4 * math.pi * f / CYCLE)  # two bobs a cycle
        nod = 6.0 * math.cos(4 * math.pi * f / CYCLE - 1.0)
        wag = 30.0 * math.sin(2 * math.pi * f / 12)
        hip, chest = (800.0, 640.0 + bob), (1060.0, 630.0 + bob)
        head = (1225.0, 505.0 + bob + nod)
        body = [bone(hip, chest, 78.0, 100.0), bone(chest, head, 72.0, 46.0), bone(head, (head[0] + 8, head[1] - 4), 68.0, 66.0),
                bone((head[0] + 30, head[1] + 14), (head[0] + 122, head[1] + 34), 40.0, 24.0),
                bone((head[0] - 30, head[1] - 46), (head[0] - 56, head[1] - 118), 28.0, 7.0),
                bone((hip[0] - 40, hip[1] - 30), (hip[0] - 150, hip[1] - 120 + wag), 30.0, 9.0)]
        im = ad.Screen().layer(self.ground)
        im.layer(layer(leg("hind", 1, f, bob) + leg("front", 1, f, bob), "#9c6a3c"))
        near = body + leg("hind", 0, f, bob) + leg("front", 0, f, bob)
        im.layer(layer(near, "#c98b4e"))
        eye = (head[0] + 34, head[1] - 16)
        dot = "return fill(col, sdCircle(p - c, r));"
        im.layer(ad.Shader(dot, defs=ad.SHAPES, c=eye, r=9.0, col="#2a1c14"))
        im.layer(ad.Shader(dot, defs=ad.SHAPES, c=(head[0] + 128, head[1] + 28), r=15.0, col="#2a1c14"))
        return im
```

## Make it your animal

- Proportions first: the chest deeper than the belly, the neck thick at its
  root, the ankle high (they stand on their toes). Change `BONES`, `ROOT`,
  the capsules' radii.
- `smin`'s width (26) is the softness of the skin: more melts the legs into
  the body, less shows creases.
- A tail, an ear, a tongue are more capsules in the same list, swung by `f`.
- Past about 60 capsules, split far and near as here; a list holds 256.

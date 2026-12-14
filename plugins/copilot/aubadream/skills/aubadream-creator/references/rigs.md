# Rigged dreams: what is built of pieces

A dream with a `rig` (`aubadream dreams get <id>`: `rig.template`,
`rig.views`, `rig.bones`, `rig.poses`) is a cut-out puppet: pieces turned
about pivots. That suits what really is built of pieces: a lamp, a machine,
a robot, a vehicle, an umbrella, or a jointed puppet the user asks for.

**Never a living being.** A person, an animal or a creature is one soft
skin over muscles and bones, no joint showing: build a person with
`aubadream.body` ([soft-body.md](soft-body.md)). A rigged being in the
library is a model to read (sheets, proportions, colours, poses), not a
drawing to put on screen. Its pose library (`ad.Rig`) and the soft body's
poses (`body.Pose`) are different things: neither reads the other.

A rig is drawn in four views (front, three_quarter, side facing right,
back), with alternate drawings and the poses it can take. Its `images`
hold the model sheets, the turnaround and a pose sheet per view: look at
them first.

## In a film

1. Download its code, read it and adapt it ([recipes.md](recipes.md)): the
   module `dreams/thing.py`, `from dreams import thing`.
2. In `setup()`: `self.thing = ad.Rig(thing, size=900, views=["front"])`:
   every drawing of those views, once, on the GPU.
3. In `frame(f)`: a pose, then `self.thing.draw(im, pose, x, y, scale,
   flip)`; (x, y) is where the ground under its root lands.

An umbrella that opens, fills and flips:

```python
import aubadream as ad
from dreams import thing

KEYS = [(0, "front.closed"), (10, "front.half"), (20, "front.open"), (50, "front.filled"), (60, "front.flipped")]


class Shot:
    n = 2 * ad.BAR
    EVENTS: list[ad.Event] = []

    def setup(self) -> None:
        self.thing = ad.Rig(thing, size=900, views=["front"])

    def frame(self, f: int) -> ad.Screen:
        return self.thing.draw(ad.Screen(), self.thing.key(f, KEYS, ad.smooth), x=960, y=1000)
```

## Poses

`rig.poses("side")` lists them. `rig.pose("front.open")` is one;
`rig.key(f, [(frame, pose or name)], ease)` blends between keys (drawings
swap at the middle; two views never blend: a turn is a cut). Two raised
limbs, one each side of the top, blend over it; from below horizontal to up
on the far side, through down (key a breakdown on top for the other way).
`turned` degrees are kept as asked: 360 spins. Joints stay in the rig's
ranges. A pose of a dream's own may lay bones flat (`"flat"`); the rig
check refuses a sole drawn sloping. Never scale, stretch or warp a bone,
never move its parts as flat plates: the drawing breaks.

On a pose:

| Verb | Does |
|---|---|
| `pose.turned({"head": -8})` | bones turned further about their joints, degrees clockwise |
| `pose.swapped({"mouth": "o"})` | drawings by name; `"none"` hides a bone |
| `pose.take(other, bones)` | those bones from another pose (the keys read late: drag) |
| `pose.moved(dx, dy)` | the root shifted, in rest heights; a grounded pose cancels `dy` |
| `pose.grounded(...)`, `pose.fronted(...)` | what stands on the ground; what is drawn over the rest |
| `rig.aimed(pose, {"chain_1": 0})` | bones pointing in absolute directions (0 down: hanging) |
| `rig.walk(f, keys, ease, period, x0, scale, flip)` | the pose and the x of a walker that travels without sliding |
| `rig.act(f, keys, ease)` | `rig.key` with life: loose parts swing from the motion, eyes blink |
| `rig.planted(pose, like, *feet)`; `plant=True` on `key`, `act` | the root slides so the feet (middle, or the one named) stay where `like`, or the first key, has them |
| `rig.clamped(pose)` | the joints held at the end of their range (`draw` warns of those you turned or aimed) |
| `rig.at(pose, "handle", x, y, scale)` | where a bone lands on screen (a thing held) |

Bones are named after their part (`panel_left`); directions: 0 down, 90
forward, 180 up. Facing left is `flip=True`. Each rig with eyes built in a
shot blinks on its own beat; one rig drawn twice takes `seed=` on `walk`,
`act`, `alive`.

In a folder with the dream's code as `dream.py`: `python -m aubadream.rig
pose front.open` renders one pose, `poses front` a sheet of a view's
poses, `check` runs the rig's check.

# Rigged dreams: characters, animals, entities, objects

Since 2026-12-03 the library's beings and objects are made to be
animated: a dream with a `rig` (`aubadream dreams get <id>`: `rig.template`,
`rig.views`, `rig.bones`, `rig.poses`) is a cut-out puppet, cut at every
joint (a hand is a palm and its fingers), drawn in four views (front,
three_quarter, side facing right, back), with alternate drawings (blinks,
brows, a mouth chart, a fist, a pointing hand) and the poses it can take.
Its `images` hold the model sheets, the turnaround, the drawings and a
pose sheet per view: look at them first.

## In a film

1. Download its code as `hero`, read it and adapt it
   ([recipes.md](recipes.md)): the module `dreams/hero.py`,
   `from dreams import hero`.
2. In `setup()`: `self.hero = ad.Rig(hero, size=1100, views=["side"])`:
   every drawing of those views, once, on the GPU.
3. In `frame(f)`: a pose, then `self.hero.draw(im, pose, x, y, scale,
   flip)`; (x, y) is where the ground under its hips lands.

```python
import aubadream as ad
from dreams import hero

WALK = [(0, "side.walk_1_contact"), (3, "side.walk_1_down"), (6, "side.walk_1_passing"), (9, "side.walk_1_up"),
        (12, "side.walk_2_contact"), (15, "side.walk_2_down"), (18, "side.walk_2_passing"), (21, "side.walk_2_up"),
        (24, "side.walk_1_contact")]

class Shot:
    n = 2 * ad.BAR
    EVENTS: list[ad.Event] = []
    def setup(self) -> None:
        self.hero = ad.Rig(hero, size=1100, views=["side"])
    def frame(self, f: int) -> ad.Screen:
        p, x = self.hero.walk(f, WALK, period=24, x0=300, scale=0.8)             # a step every 12 frames, no sliding
        p = p.take(self.hero.key((f - 3) % 24, WALK), self.hero.chain("hairs"))  # the hair drags
        return self.hero.draw(ad.Screen(), p, x, y=1000, scale=0.8)
```

## Poses

`rig.poses("side")` lists them: the template's library (a humanoid's
walk and run cycles, sit, crouch, kneel, jump, land, wave, point, cheer,
think, talk, surprised, angry, sad, bow... in each view) and the dream's
own. `rig.pose("front.wave_up")` is one; `rig.key(f, [(frame, pose or
name)], ease)` blends between keys (drawings swap at the middle; two views
never blend: a turn is a cut). Two raised limbs, one each side of the top,
blend over it; from below horizontal to up on the far side, through down
(key a breakdown on top for the other way). `turned` degrees are kept as
asked: 360 spins. Joints stay in the body's ranges: an elbow folds forward
only in profile, either side in three-quarter. A pose of a dream's own may
lay bones flat (`"flat"`: as drawn at rest, soles under leaning shins);
the library's feet are read from the flat sole, so they stand level on
every rig, and the rig check refuses a sole drawn sloping.

On a pose:

| Verb | Does |
|---|---|
| `pose.turned({"head": -8, "hand_right_index_1": 20})` | bones turned further about their joints, degrees clockwise |
| `pose.swapped({"mouth": "o", "eye_left": "closed"})` | drawings by name; `"none"` hides a bone |
| `pose.take(other, bones)` | those bones from another pose (the keys read late: drag) |
| `pose.moved(dx, dy)` | the hips shifted, in rest heights; a grounded pose cancels `dy` |
| `pose.grounded(...)`, `pose.fronted(...)` | what stands on the ground; what is drawn over the rest |
| `rig.aimed(pose, {"hairs_lock_1": 0})` | bones pointing in absolute directions (0 down: hanging) |
| `rig.walk(f, keys, ease, period, x0, scale, flip)` | the pose and the x of a walk or run that travels without sliding, with life |
| `rig.act(f, keys, ease)` | `rig.key` with life: hair and cloth swing from the motion, the eyes blink |
| `rig.planted(pose, like, *feet)`; `plant=True` on `key`, `act` | the hips slide so the feet (middle, or the one named) stay where `like`, or the first key, has them |
| `rig.clamped(pose)` | the joints held at the end of their range (`draw` warns of those you turned or aimed) |
| `rig.at(pose, "hand_right", x, y, scale)` | where a bone lands on screen (a prop in the hand) |

Bones are named after their part (`arm_right_lower`, `hand_left_index_2`);
directions: 0 down, 90 forward, 180 up. A walk or a run travels with
`rig.walk` (the planted foot never slides, a flight keeps the stance's
speed; a free rig has no template feet: move its anchor); facing left is
`flip=True`. Each rig with eyes built in a shot blinks on its own beat; one
rig drawn twice takes `seed=` on `walk`, `act`, `alive`. Never scale, stretch or warp a bone,
never move its parts as flat plates: the drawing breaks.

A human rig's proportions and its walk are checked on real numbers:
[anatomy.md](anatomy.md) (`rig.at` gives the joints as landmarks).

In a folder with the dream's code as `dream.py`: `python -m aubadream.rig
pose side.sit` renders one pose, `poses side` a sheet of a view's poses,
`check` runs the rig's check. `python -m aubadream.rig template humanoid`
prints the template, its bones and its library.

No rig for the being you need: the library's body kits build a humanoid
from numbers, in 2D or 3D ([body-kit.md](body-kit.md)).

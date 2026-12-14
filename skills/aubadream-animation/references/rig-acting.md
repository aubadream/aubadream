# Keying a rig

A rig is for what is built of pieces. A being is one soft skin
(aubadream-creator, `soft-body.md`): take the frames, eases, drag and arm
paths from here and write its poses as joint angles.

The verbs (`ad.Rig`, `pose.turned`, `swapped`, `take`, `aimed`, `walk`,
`act`, `alive`, `at`) and the pose library are in aubadream-creator,
`rigs.md`; `python -m pydoc aubadream.rig.posing` and `...rig.living`.
List a rig's poses:
`self.rig.poses("side")`. To practise without the server, the kit's
mannequin is a rig: `import aubadream.rig.mannequin as dream`.

Directions: 0 points down, 90 forward (the viewer's right), 180 up.
Turns (`turned`) are degrees clockwise about the joint, added to a pose.
Facing right, a negative turn raises a hanging arm forward and bends the
elbow forward; a positive knee turn folds the shin back.

## An ease per key

`rig.key` has one ease for the whole list. Keep the ease beside each key
and key one segment at a time:

```python
def at(self, f: float) -> ad.Pose:
    """self.keys: [(frame, pose, ease of the segment arriving there)]."""
    for (a, pa, _), (b, pb, ease) in zip(self.keys, self.keys[1:]):
        if f < b:
            return self.rig.key(f, [(a, pa), (b, pb)], ease)
    return self.keys[-1][1]
```

Build the poses once, in `setup()`, from library poses and `turned`,
`swapped`, `aimed`, `lerp`.

## Drag and follow-through

The same keys read late for the parts that trail:

```python
p = self.at(g).take(self.at(g - 3), self.rig.chain("arm_right_lower", "hand_right"))
```

2-4 f for a forearm or hand, 4-6 for a hanging prop. Hair, cloth, tails:
`rig.act(g, KEYS)` (a module-level list), or for your own motion
`rig.alive(f, motion, ("name",))` where `motion(t)` returns
`(pose, 0.0)`: it swings them from the real motion.

## Over the top, or through down

A joint without a range (upper arms, thighs, spine, a free rig's bones)
raised past 90 in both poses, one each side of the top, blends over the
top. Any other pair blends the plain way, so an arm low behind swings to
high in front through down (a jump's arm swing). For over from there, or a
circle, key a breakdown on top (`aimed`, `"arm_right_upper": 180`).
`turned` degrees are kept as asked: `rest.turned({"x": 360})` spins.

## Joint ranges

| Joint (humanoid) | Turn, degrees |
|---|---|
| elbow, profile | -150 to 8: forward only |
| elbow, three-quarter | -150 to 150: either side of the upper arm |
| elbow, front and back | free |
| knee, ankle (profile, three-quarter) | -8 to 150; -45 (toes up, a crouch) to 70 |
| wrist | 30 each way drawn flat, 75 seen edge-on |
| neck, head | 45 each way |

`draw` warns once for a joint you turned or aimed past its range;
`rig.clamped(pose)` gives `bone: (asked, held)` for every held joint. A
warning means that part of your move does not show: turn the other way,
or move the parent. The library's poses are within the ranges on the
mannequin.

## Feet

The library's poses read a foot from the flat sole: flat as drawn, pitched
only to strike, push off or tiptoe. A foot direction you give (`aimed`, a
dream's own pose) runs from the ankle to the toes, which leans on a flat
sole: 90 is not flat. A dream's own pose lays it flat by listing the foot
in `"flat"` (as drawn at rest, whatever the shin does). In a shot, aim a
foot at its direction at rest:

```python
from aubadream.rig import template

sole = template.direction(rig.spec, "side", rig.spec.name("foot_right"))
p = rig.aimed(p, {"foot_right": sole})   # flat; sole + 18 a heel strike, sole - 28 a push-off
```

## The anchor

`rig.draw(im, pose, x, y, scale)` puts the ground under the hips at rest
on (x, y). Grounded poses then stand on `y` by their lowest foot.

- **Up and down** (jump, drop, hop): change `y`. `pose.moved(0, dy)` is
  cancelled by grounding.
- **Feet pinned** while the body acts on the spot: a crouch or a lunge
  blended from library poses moves the feet under fixed hips. Slide the
  hips instead:

```python
p = rig.key(g, KEYS, ad.smooth, plant=True)            # the feet's middle stays where KEYS[0] has it
p = rig.planted(self.at(g), "side.stand", "foot_left")  # or one foot, exactly, against any pose
```

`rig.act(g, KEYS, plant=True)` too, so hair follows the hips. Feet spaced
differently between keys still move apart: pin the one that bears.

- **Props**: `hx, hy = rig.at(pose, "hand_right_middle_1", x, y, scale)`;
  draw the prop there with the same `x, y, scale` as the figure.

## Faces and hands

Drawings, not turns: `swapped({"eye_left": "closed", "mouth": "o",
"eyebrow_right": "raised"})`; the humanoid draws eyes `open half closed`,
brows `neutral raised angry sad`, mouths `rest smile frown a e o m`; a
dream may add more (its sheets show them). A hand shape also hides or
bends the finger bones, so ask the kit (`open spread relaxed fist point
present`):

```python
from aubadream.rig import presets

swaps, bends = presets.hand(self.rig.spec, "three_quarter", "right", "fist")
pose = pose.swapped(swaps).turned(bends)
```

## Views

Two views never blend: change view on a frame, on a blink or a fast move.
Facing left is `flip=True`. Build only the views you pose:
`ad.Rig(dream, size=900, views=["side"])`; a smaller `size` costs less
memory.

# The principles, in frames at 24 fps

The twelve principles of Disney's animators (Thomas and Johnston, *The
Illusion of Life*, 1981), each as what you type. Frame counts are working
defaults; the owner of Aubadream judges the result.

| Principle | What it means | Numbers and kit |
|---|---|---|
| Timing | frames between keys give weight and mood | 2-4 f a snap or a hit; 6-10 quick; 12-16 relaxed; over 24 reads slow, over 40 dead |
| Slow in, slow out | things start and stop gradually | `ad.smooth` between holds; see the spacing table in [timing-spacing.md](timing-spacing.md) |
| Anticipation | a small move the other way first, so the eye is ready | 4-8 f, 10-20 % of the move; the bigger the action, the longer |
| Overshoot, settle | a fast move passes its target and returns | +8-12 % over 4 f, back over 4-8 f; heavy things barely, springy things twice |
| Follow-through, overlap | parts stop at different times | each link of a chain 2-4 f later; the tip last and furthest |
| Arcs | limbs and heads travel on curves | turn joints (shoulder and elbow together); throws and jumps are parabolas |
| Squash and stretch | soft things deform, volume kept | balls and soft bodies: `sx * sy = 1`, pivot on the contact; 2 f at contact. Never on a rig's bones |
| Secondary action | a second motion that serves the first | hair, a scarf, the other hand; smaller and later than the main one |
| Staging | one idea read at a time, where the eye is | one main action; the silhouette says it; the rest quieter |
| Exaggeration | push past realism so it reads | push poses, not anatomy: a bigger lean, a deeper crouch; never a broken limb |
| Solid drawing | volume, weight, balance, consistency | proportions measured (`python -m aubadream.anatomy`); the weight over the feet |
| Appeal | a clear, specific, interesting pose | asymmetry, a line of action, a face that changes |
| Straight ahead / pose to pose | build frame by frame, or key poses first | pose to pose with `rig.key`; straight ahead only for effects and simulations (`ad.settle`, `ad.bake`) |

## The order of one action

Every action has four parts. Date each one in the exposure sheet.

1. **Anticipation**: the opposite way (crouch before a jump, arm back
   before a point, eyes closing a little before they widen).
2. **Action**: the fast part. Few frames, big spacing.
3. **Overshoot and follow-through**: past the target; loose parts keep
   going.
4. **Settle and hold**: back to the pose, a moving hold, then the next
   anticipation overlaps the end of the settle.

A gesture of one bar (40 f): hold 6, anticipate 6, act 6, overshoot 4,
settle 6, hold 12.

## Rules that are never broken

- The drawing stays whole at every frame. A tunic ballooned into a blob
  and an arm off its shoulder were called a horror by the owner.
- Beings act at their joints, Live2D-like: gesture, head turn, blink,
  breath, hair and cloth following.
- Planted feet never slide. A walking head bobs. Eyes blink. Hair follows.
- Left and right are mirrors, never one hand drawn twice. A hind leg
  bends unlike a front leg. The near side covers the far side, whole.
- Attached pieces sit in their housing: a wheel on its axle, an arm in
  its shoulder, a prop between the fingers (`rig.at`).

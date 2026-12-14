# Posing

An animation is read pose by pose. If each key pose, alone, does not say
the action, no timing saves it. Pose first, time second.

## The line of action

One curve runs from the head through the spine into the weight-bearing
leg. Decide it before the limbs: a C for effort, reach or joy, an S for
grace or sway, a straight upright line only for stiffness or soldiers.

- Excitement: the line bows back, chest forward, chin up.
- Sadness: it curls forward, head down, shoulders in.
- Anger: it drives forward, head low, fists.
- On a rig, give the curve to `waist`, `torso`, `neck`, `head`, a few
  degrees each, never one joint alone.

## Silhouette

Fill the figure flat black in your head: the action still reads. Arms
and legs away from the body, a gesture in profile to the body, never in
front of it. Check: render the pose on a plain ground and look at the
shape only; if the hand is lost against the torso, open the pose or
change view.

## Weight and balance

- The weight sits over the feet. A lean past the supporting foot is a
  fall or a step: show which.
- **Contrapposto** for standing: weight on one leg, that hip higher, the
  shoulders tilted the other way, the free knee bent a little.
- **No twinning**: two arms, two legs, two ears never mirror at the same
  angle at the same time. Offset the angle (10-30 degrees) and the timing
  (2-4 f). A shrug: one shoulder higher.
- Heavy loads: legs apart, knees bent, back counter-leaning.

## Keys, extremes, breakdowns

| Drawing | What it is | Rule |
|---|---|---|
| key / extreme | where the action changes direction | strongest silhouette |
| anticipation | the opposite extreme | small, clear |
| breakdown | the passing pose between keys | decides the path: which way round, which arc, what leads |
| in-between | the rest | made by the ease |

Without a breakdown, the kit moves every joint in a straight numeric
interpolation (only two raised limbs pass over the top,
[rig-acting.md](rig-acting.md)): limbs go through shortcuts, the body does
not dip, parts arrive together. A breakdown for a turn of the head: dip the head 3-6
degrees in the middle. For a step: lift the passing hip. For a swing
overhead: pose the arm straight up.

```python
mid = a.lerp(b, 0.5).turned({"head": 6, "arm_right_lower": -15})   # the arc, the dip
keys = [(0, a), (6, mid), (12, b)]
```

## Lead and follow

Something starts first: eyes, then head, then chest, then arm, then hand,
then fingers and loose parts. Offset by 2-4 f per step. A body that moves
all parts on the same frame is a puppet on one string.

## What the body can do

Check the joint ranges before posing (shoulder, elbow, wrist, neck, hip,
knee): the knee, and the elbow in profile, bend one way only (in
three-quarter the forearm folds either side); the wrist bends sideways at
most 30 degrees; fingers fold only toward the palm. The kit holds
humanoid joints at their range, with a warning ([rig-acting.md](rig-acting.md)). A rotation toward the viewer is a drawing swap
(a `palm`, `fist`, `point` hand drawing), never a turn of the piece.

## Things held: depth

A long thing held (a stick, a staff, a broom) is in front of the body only
where it is nearer the viewer. On the far side, or with the back turned,
the legs and the torso cover it, and what sits at its end (a puck) with it;
its top may pass in front of the torso while its far end goes behind a leg,
so one fixed order is never enough. It never passes through a leg: the
hands move out of its way. Draw it in the body's own depth (the soft body's
`body.held(...)`, a solid of the same 3D scene, or depths compared pixel by
pixel), never as a layer on top. Through a turn, look at the back view and
both profiles.

## Heights and proportions

Real adults are about 7.6 heads tall (ANSUR II). Never from memory: read
`python -m aubadream.anatomy table`, check a figure with `masks` or
`points` (aubadream-creator, `anatomy.md`). A chibi or toon names its
canon; everything else is a real adult.

## Check each key

At full size, never a thumbnail:

- the action reads from the silhouette alone;
- the weight is over the feet; the feet are on the ground line;
- no twinned limbs; the line of action has a direction;
- the near side covers the far side; no limb between two pieces of the
  body it cannot be between;
- each joint is where a body can put it.

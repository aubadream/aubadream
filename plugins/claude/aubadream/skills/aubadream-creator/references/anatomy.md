# A human body: measured, never invented

A model does not know the human body's proportions. From memory it makes
heads too small, hands too big, legs fused at the crotch, arms melted
into the torso, feet that skate. The owner, 2026-12-04: check against real
key numbers found on the internet instead of inventing them, and look at
pictures for what you do not know. So every human figure you build, rig,
pose or animate (a body kit, a rigged dream, your own shapes) goes
through `aubadream.anatomy` before anyone sees it.

## The numbers

`python -m aubadream.anatomy table` (`--sex female` goes before the
command: `python -m aubadream.anatomy --sex female table`) lists every
proportion the package knows: each measure over the stature, 5th, 50th
and 95th percentile of real adults, in head heights too, with its source:
ANSUR II (2012, 6068 adults, 93 measures), DINBelg (the head's height,
vertex to chin, which ANSUR II lacks). The 8-head canon of 3D modelling
is shown beside it: an art convention (an 8-head hero), never instead of
the measured range. Real adults are about 7.6 heads tall; the hand is
0.84 of a head, not 0.75.

A number the table lacks (a child, a finger, an ear, a neck's width) is
**never guessed**: search a published anthropometric table (a survey, a
standard, a paper: ANSUR, DINBelg, NASA-STD-3000, ISO 7250, GB/T 10000),
read the measure's definition and its stature, divide, and cite the
source with the number wherever you use it. What no table measures (how a
foot rolls in a walk, how a shoulder looks at 90 degrees) is looked at in
pictures: find reference photos or video frames, look at them, then at
yours, side by side.

## The check

1. **Proportions, from pictures.** Render the figure alone (straight
   RGBA) in the measuring pose: front view, arms out about 30 degrees (an
   A-pose), and a side view facing right, with a still orthographic
   camera. Render the parts alone as masks too (a kit: the figure minus
   the part; a rig: the bone swapped to `"none"`): the head, each arm with
   its hand, a hand, one foot (side view, the other leg hidden), the near
   arm in the side view.

   ```sh
   python -m aubadream.anatomy masks front.png side.png --head head.png \
     --arm-r arm_r.png --arm-l arm_l.png --hand hand.png --foot foot.png --side-arm side_arm.png
   ```

   It prints each measure as a fraction of the stature and in heads, the
   real range, the canon, and TOO BIG / TOO SMALL by how much; exit 1 when
   anything is off. An armpit far below the real one (or `FUSED`) is an
   arm melted into the torso; a crotch at knee height is two legs fused.
2. **Proportions, from landmarks**, when you have the points (a rig's
   joints by `rig.at`, a 3D skeleton): a JSON of named points, y up, any
   unit; `python -m aubadream.anatomy points landmarks.json`. The names
   (vertex, menton, acromion_r, elbow_r, wrist_r, fingertip_r, navel,
   crotch, knee_r, ankle_r, heel_r, toe_r...) are in `aubadream/anatomy/points.py`.
3. **Look.** `python -m aubadream.anatomy sheet sheet.png front.png
   side.png` draws the real heights (chin, shoulder, armpit, nipple, navel,
   wrist, crotch, knee, ankle; head ruler) over the figure. Open it. Where
   a line misses the figure's own landmark, the figure is wrong there.
4. **Motion.** Track each foot's heel and toe per frame (side view: the
   foot's rearmost and frontmost points), y up, and the joints' angles:
   `{"frames": [{"heel_r": [x, y], ...}], "angles": {"leg_r_knee": [...]}}`,
   then `python -m aubadream.anatomy motion frames.json --stature=S
   --ground=G` (`--belt=B` for a walk on the spot: the planted foot moves
   back at B per frame; `--airborne` for a jump or a run). It finds the
   frames where no foot touches the ground (floating), a planted foot
   slides or sinks, a bone stretches, a joint never moves.

## Rules

- A measure off the real range is fixed in the figure, not argued: change
  the shape's numbers, measure again, until the table says ok. A stylised
  figure (a chibi, a hero) says so and names its canon; everything else
  is a real adult.
- Fix the biggest error first: a torso 45% too wide makes a right head
  read too small.
- Write the numbers you used, with their sources, in the dream's
  description or notes: the next agent checks them, never re-invents
  them.
- Show the sheet and the measures; never call a body "correct" yourself:
  the owner judges it.

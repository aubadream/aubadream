# Secondary motion, overlap, weight

## What moves because something else moved

Hair, cloth, ears, tails, straps, bags, chains, antennae, feathers, loose
flesh, a held object's dangling parts. List them before animating: each
needs a lag, a swing past and a settle.

| Part | Lag behind its carrier | Swing past | Settle |
|---|---|---|---|
| short hair, collar | 1-2 f | small | 6-10 f |
| long hair, ponytail | 2-3 f per link | 20-40 degrees at a sharp stop | 15-25 f |
| ears (animal) | 2-4 f | one flap | 10-15 f |
| coat, skirt | 3-4 f | the hem furthest | 12-20 f |
| tail | 3-4 f per link, tip last | big | 15-30 f |
| hanging prop | 4-6 f | a pendulum, decaying | 20-40 f |
| drag of forearm and hand in a swing | 2-3 f | the hand breaks the wrist back | 4-8 f |

## How to get it

1. **The kit's life** (preferred for rigs): `rig.act(g, KEYS)`,
   `rig.walk(...)`, `rig.alive(f, motion, key)` swing every loose bone from
   the real motion, with damping, and blink the eyes. `rig.loose()` names
   them.
2. **Late keys**: `p.take(self.at(g - 3), rig.chain("hairs"))`: the same
   path, later. No physics, exact control.
3. **A spring** for a prop of your own: `ad.settle` with the carrier's
   position as the target ([timing-spacing.md](timing-spacing.md)).
4. **Gravity**: a loose part hangs whatever the body does:
   `rig.aimed(pose, {"hairs_tail_1": 0})` while bowing or lying.
5. **Cloth and water**: `aubadream.matter` with `ad.bake` (kit-setup in
   aubadream-creator).

Never a sine of a few degrees on hair: a person sees it as rigid. And
never a loose part rigid with the head.

## When the body stops

The body stops first. The head 1-2 f later, hair and cloth keep going,
pass, come back once or twice, quieter each time. A hold after this is
alive by itself.

## Weight

Gravity is the same for all; weight shows in everything else.

| | Heavy | Light |
|---|---|---|
| anticipation | long (10-16 f), deep | short (2-4 f) |
| start | slow, strain, then moves | snaps off |
| speed once moving | builds, hard to stop | instant, changes at will |
| path | straighter, lower arcs | floaty, curved |
| stop | small overshoot, big follow-through of the body | big overshoot, flutter |
| landing | deep squash of knees, 6-10 f recovery, shake, dust | barely bends, 3-4 f |
| bounce | little (keeps 0-20 % of speed), settles fast | keeps 50-70 %, many bounces |
| others react | the floor shakes, others jolt | nothing |

- **Lifting a heavy thing**: look at it, approach, set the feet, crouch
  with a straight back, a strain that does not move it (6-10 f), slow rise,
  the back leaning to counter, short steps.
- **Feather, paper, leaf**: no parabola: a zigzag side to side, each swing
  12-24 f, slowing at the ends, rotating, drifting down.
- **Balloon**: slow rise, drag on every change, taps bounce it softly.
- **Water, slime**: stretch then separate; volume kept.

## Bounce

A ball: each bounce lower (height times the square of the speed kept),
and shorter (time times the speed kept). From 1 m with 0.7 kept: fall 11
f; bounces fly 15 f, 11 f, 7 f, 5 f. Squash 1-2 f on contact (`sx = 1 /
sy`, pivot on the contact), stretch along the speed just before and after,
round at the apex. `aubadream.matter.debris` computes bounces for many
pieces in closed form.

## Hierarchy of attention

Secondary motion is quieter than the main action and later than it. If
the hair draws the eye more than the face, damp it. If nothing follows,
the figure is a cut-out.

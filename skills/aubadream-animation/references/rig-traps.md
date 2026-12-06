# Traps of the rig and the keys

- `ad.kf`'s ease applies to every segment: with `ad.overshoot` each key
  is passed. For one overshoot only, write it as its own key.
- `rig.key(f, keys, ease)` uses one ease for every segment: ease per key
  with a small helper ([references/rig-acting.md](rig-acting.md)).
- Two raised arms, one each side of the top, blend over it; from low on
  one side to high on the other, the way is through down: key a breakdown
  on top when you mean over.
- A grounded pose ignores the vertical part of `pose.moved` (by design):
  to fly or drop, move the anchor `y` you give `rig.draw`.
- Blending two poses keeps the hips fixed, so feet slide: `plant=True` on
  `rig.key` or `rig.act`, or `rig.planted(pose, like, "foot_right")`.
- `rig.walk` travels on a humanoid's feet; a `free` rig (animals) never
  travels with it (by design): move its anchor.
- One rig drawn twice blinks twice at once: give one `seed=`.
- A turn past a joint's range stops at its end: read the warning `draw`
  prints (`rig.clamped(pose)` lists every held joint).
- `Rig` is built in `setup()` with only the views you pose: each drawing
  costs memory.

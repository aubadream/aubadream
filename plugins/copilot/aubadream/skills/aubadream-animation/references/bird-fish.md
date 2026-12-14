# Birds, fish, tails

Draw the animal as **one soft skin** (a smooth union of its bones,
[quadruped-skin.md](quadruped-skin.md)), never as parts laid over each other.

## Bird flight

- A wing folds in three: upper arm, forearm, hand (the long feathers). The
  hand and tip lag the shoulder.
- **Downstroke** is the power: wing fully spread, a little slower
  (55-60 % of the beat). **Upstroke** is the recovery: the wing folds
  toward the body (in slow flight most birds flex or fold it, J. Exp.
  Biol. 2015, 218:2518). Never a flat paddle going up and down.
- The body rises on the downstroke and sinks on the upstroke, a small
  bob; the head stays steadier.
- Beat (working defaults): a large bird (heron, gull) 16-24 f, a crow or
  pigeon 8-12, a small bird too fast to draw: 2-4 drawings and a blur arc,
  with bounds (wings folded, the body arcs) between bursts. Glides: wings
  held, tips trembling.
- Takeoff: crouch, leap, first big downstroke. Landing: body upright,
  wings braking forward, tail spread, legs reaching, a settle.

A wing chain on a free rig, each link later and swinging further:

```python
for i in (1, 2, 3):                                           # upper, fore, hand
    phase = (f / BEAT_F - 0.1 * i) % 1.0                      # 10 % of the beat later per link
    stroke = ad.kf(phase, [(0.0, 1.0), (0.58, -1.0), (1.0, 1.0)], ad.smooth)   # 1 top, -1 bottom
    folded = math.sin(math.pi * (phase - 0.58) / 0.42) if phase > 0.58 else 0.0   # on the upstroke
    dirs[f"wing_{i}"] = -110.0 - (40.0 + 10.0 * i) * stroke + 35.0 * (i > 1) * folded
pose = self.rig.aimed(self.rig.pose("side.rest"), dirs).grounded()
```

`BEAT_F` is the beat in frames; the keys of `ad.kf` are times within the
beat. `-110` is the wing's middle position for a bird facing right (back
and up); toward -180 is up, toward 0 down. Check both extremes on stills,
and give the far wing the same stroke 1-2 f off, drawn behind the body.

## Fish and swimming

Measured: a travelling wave runs from head to tail; its width grows
toward the tail; the head moves little. Cruising fish: tail swing (peak
to peak) about 0.2 body lengths, wavelength about one body length
(eels 0.6-0.8, whole body waving), Strouhal number 0.2-0.4, so the fish
advances about 0.5-1 body length per tail beat (Videler and Hess 1984,
via *J. Fluid Mech.*; *Phys. Rev. Fluids* 2:083102, 2017). Speed up
by beating faster, not wider.

| Mood | Beat | Advance |
|---|---|---|
| idle, hovering | 24-40 f, tiny; fins sculling | almost none |
| cruising | 16-24 f | 0.6 body per beat |
| fleeing | 6-8 f on ones, a C-shaped start first | 0.8 body per beat |

Bend segments with a phase and an amplitude growing toward the tail:

```python
for i in (1, 2, 3):                                           # body segments, head to tail
    wave = math.sin(2 * math.pi * (f / BEAT_F - 0.14 * i))
    dirs[f"tail_{i}"] = -100.0 + (10 + 6 * i) * wave          # -90 is straight back, facing right
```

## Tails, ears, tentacles, ropes

The same chain: a phase lag per link (0.1-0.15 of the cycle), amplitude
growing to the tip. A reactive one (a dog's tail, a hair lock) is better
left to the kit's life (`rig.alive`) or a spring (`ad.settle`) than a
sine: it must follow what the body does. A tail continues the spine; it
never pivots stiff from its root.

## Insects

Wings 2 f apart on ones (up, down), drawn as two ghost positions at low
opacity; the body wanders on a noisy path, hovering with small jerks;
legs hang and trail.

## Move the animal

Free rigs never travel by `rig.walk`: set the anchor `x, y` yourself, in
closed form from `f`. Give flight and swimming a bob in phase with the
stroke, and bank (turn the whole figure a few degrees) on changes of
direction.

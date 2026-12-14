# Dust, splash, water, fire, smoke

Effects are energy: a burst that runs out (Gilland, *Elemental Magic*,
2009). Fast and compact at first, then bigger, slower, thinner, gone.
Never a loop where a one-shot belongs, never a fade without a shape
change.

Working lengths (one-shot): hit spark 4-6 f, dust puff 6-14 f, small
explosion 8-16 f, splash 12-20 f plus ripples. Loops: fire 8-16
drawings on twos, smoke longer; several loops of different lengths so
they never sync.

## Dust (a landing, a skid, a hit)

2-3 puffs a side, thrown along the ground, slowing (`1 - (1 - t)^3`),
growing, rising a little, shrinking or breaking up at the end:

```python
if HIT <= f < HIT + 14:
    t = (f - HIT) / 14
    for side in (-1, 1):
        for i in range(3):
            reach = (130 + 90 * i) * (1 - (1 - t) ** 3)
            im.layer(self.puff.pose(600 + side * reach, 850 - 40 * i * t, scale=0.5 + 1.1 * t), k=1 - t)
```

Many small puffs, sparks and drops: `ad.Points` ([strokes-blur.md](strokes-blur.md)).
Or paint a puff plate in `setup()`: a lumpy shape in the ground's colour,
lighter, with a flat shadow side; several variants, not one circle.
Running feet: a small puff behind each push-off.

## Splash

Frame order: the object enters; a crown and a vertical jet (2-4 f);
droplets fly on ballistic arcs (peak 6-8 f); they fall back and shrink; a
ripple ring spreads on the surface and fades over 20-40 f; a second small
jet from the hole, 8 f later.

```python
pts, _ = debris(f, at=56, x=1650, y=860, n=36, speed=760, gravity=2400, seed=3)  # from aubadream.matter
for px, py in pts:
    if f >= 56 and py < 870:
        im.layer(self.drop.pose(float(px), float(py)))
```

`debris` is pure in f; before `at` every piece sits at the origin: draw it
only from `at`. A real water surface: `matter.water_rest`, `drop`,
`water_step` baked with `ad.bake` (kit-setup, aubadream-creator).

## Fire

Tongues rise, narrow, break off and vanish; the base stays; colour is
hottest low in the middle. A shader, flat cel tones, held on twos:

```python
FIRE = """vec2 q = (p - base) / size;                 // q.y runs -1 at the tip to 0 at the base
float up = -q.y;
float n = fbm(vec3(q.x * 3.0, q.y * 3.0 + t * 3.2, t * 0.7));
float w = 0.5 * (1.0 - up) * (0.6 + 0.8 * n);
float body = step(abs(q.x + (n - 0.5) * 0.45 * up), w) * step(0.0, up) * step(up, 0.55 + 0.75 * n);
float core = step(abs(q.x), w * 0.45) * step(up, 0.25 + 0.35 * n) * step(0.0, up);
vec3 c = mix(vec3(0.95, 0.35, 0.08), vec3(1.0, 0.85, 0.35), core);
return vec4(c * body, body);"""

im = over(im, ad.Shader(FIRE, base=(1250.0, 860.0), size=(230.0, 330.0), t=ad.ons(f, 2) / 24))
```

Add embers (small dots rising and swaying, dying), a warm glow
(`glow`) that flickers a few percent on twos, light on what is near.

## Smoke

Puffs born at the source every 4-8 f, rising slowly, drifting with the
wind, growing 2-3 times, thinning, their edges breaking into smaller
curls; it lingers longest of all. Old puffs are large and faint. Closed
form: puff k born at `f0 = k * 6`, age `a = f - f0`, position from `a`,
scale `0.4 + a / 40`, opacity falling after half its life.

## Rain, snow, wind

Rain: short slanted streaks on ones, fast (40-80 px a frame), splashes at
the ground. Snow: slow, each flake its own phase of sideways sway. Wind:
gusts at believable speeds, leaves and hair answering together; clouds
barely drift (a few pixels a second).

## Check

Strip every frame of a one-shot (`look <shot>:<at>-<at+16>:1`): the shape
must change on every drawing (twos allowed), expand then break, never
pop out whole or freeze.

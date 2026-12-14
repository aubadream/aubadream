# Shapes, morphs, masks, reveals

Rigid shapes in `setup()` (cairo on a `Cel`, plates). Shapes whose form
changes: a `Shader` (distance fields), drawn by the GPU per frame.
Uniform names the kit refuses: `k`, `turn`, `rect`, `screen`; `f` is
already the frame and `p` the pixel. Keep each GLSL string in a root module named by its first-line
comment and import it in the shot.

## Morph by distance fields

```python
# morph.py
MORPH = """vec2 q = abs(p - c) - half_ + corner;
float box = length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - corner;
float disc = length(p - c) - radius;
float d = mix(disc, box, m);
float a = clamp(0.5 - d, 0.0, 1.0);
return vec4(col * a, a);"""
```

```python
# in frame(f): a disc becomes a rounded card in 12 frames
m = tween(f, 2, 14, 0.0, 1.0, smooth)
im = over(im, ad.Shader(MORPH, c=(960, 440), radius=180.0, half_=(520.0, 190.0),
                        corner=48.0, m=m, col="#1f2a44"))
```

Ring: `abs(length(p - c) - radius) - width * 0.5`. Union `min(a, b)`, cut
`max(a, -b)`, grow `d - r`. Morph between shapes that share a centre and a
meaning; anything else, cut.

## Masks: what the kit has

There is **no per-frame mask**. Four ways, in order of preference:

1. **A floor**: something rising from behind a line, hidden by a plate of
   the ground's flat colour laid over it (below). Flat grounds only. Words
   need no floor: `ad.type`'s `enter="rise"` rises them from behind their
   baseline.
2. **Clip in the shader**: multiply the shader's alpha by a test on `p`.
3. **Slats**: cut a painting into strips in `setup()` and bring each in
   ([transitions.md](transitions.md)).
4. **Drawings**: paint the clipped states in `setup()` with cairo's
   `clip()`, cache each, pick by `f` (memory: crop them to the area).

## Rise from behind a line

Words:

```python
# in setup(): rises from behind its baseline on frame 2, over 10 frames
self.word = ad.type.text("RISE UP", 150, color=INK, at=(960, 620), on=(2, None))
```

```python
# in frame(f)
return self.word.draw(im, f)
```

A picture, behind a floor:

```python
# in setup(): FLOOR is the line's y; the floor is the ground's own colour
self.ground = ad.cache("rise-ground", lambda: plate(GROUND))
self.thing = ad.cache("rise-thing", lambda: thing())     # H x W x 4, your painting
self.floor = ad.cache("rise-floor", lambda: layer_of(GROUND, np.ones((ad.H - FLOOR, ad.W), np.float32)))
```

```python
# in frame(f)
im = over(self.ground)
im.layer(self.thing.at(760, FLOOR - 320 + tween(f, 2, 12, 330.0, 0.0)))
im.layer(self.floor.at(0, FLOOR))
```

`plate` and `layer_of` are in `aubadream.image`. Draw the visible line on
top of the floor.

## Iris reveal

```python
# iris.py
IRIS = """float a = clamp(length(p - c) - radius, 0.0, 1.0);
return vec4(col * a, a);"""
```

```python
# in frame(f): the picture opens from a point in 14 frames
r = tween(f, 0, 14, 0.0, 1150.0, smooth)
im = over(self.page, ad.Shader(IRIS, c=(960, 540), radius=r, col=GROUND))
```

## A line that draws on

```python
# line.py
PTS = [(360, 860), (600, 780), (840, 820), (1080, 660), (1320, 700), (1560, 520)]
DEFS = "const vec2 P[6] = vec2[6](%s);" % ", ".join("vec2(%d.0, %d.0)" % q for q in PTS)
DRAW = """float total = 0.0;
for (int i = 0; i < 5; i++) total += distance(P[i], P[i + 1]);
float left = progress * total, d = 1e9;
for (int i = 0; i < 5 && left > 0.0; i++) {
    vec2 a = P[i], ab = P[i + 1] - a;
    float len = length(ab), t = min(left / len, 1.0);
    float h = clamp(dot(p - a, ab) / dot(ab, ab), 0.0, t);
    d = min(d, length(p - a - ab * h));
    left -= len;
}
float alpha = clamp(width * 0.5 - d + 0.5, 0.0, 1.0);
return vec4(col * alpha, alpha);"""
```

```python
# in frame(f)
grow = tween(f, 20, 34, 0.0, 1.0)
if grow > 0:
    im = over(im, ad.Shader(DRAW, defs=DEFS, progress=grow, width=12.0, col="#e4572e"))
```

Change the two `6` and `5` with the number of points.

## Rules for reveals

- The reveal follows the reading direction and comes from a thing on
  screen (a line, an edge, a gesture), not from nowhere.
- Hard edges, 6 to 14 frames. A soft wipe over a second reads as a slide
  deck.

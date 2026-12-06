# Depth, light, atmosphere

A flat stack of equally sharp, equally bright shapes looks like clip art.
Give the picture a front and a back, and a light that comes from somewhere.

## Depth cues, strongest first

1. Overlap: near things cover far things.
2. Size and baseline: farther is smaller and higher on the ground.
3. Atmosphere: farther loses contrast and saturation and drifts toward the
   sky's colour.
4. Value: one dark frame near, a lit middle, a quiet back (or the reverse
   at night).
5. Focus: soften what is not looked at: `im.layer(self.far, soft=1.5)`
   (a mip level: 1 is half resolution; above 3 turns blocky).
6. Motion: far things move less ([parallax.md](parallax.md)).

## Light

- Decide one key direction for the whole film. Highlights face it,
  shadows fall away from it, for every object.
- `im.shadow(plate_at, dx, dy, k=.35, soft=1.5)` before laying the object;
  `im.rim(plate_at, dx, dy, colour)` after, toward the light behind.
- A light source: `glow(im, x, y, r, colour, k)` (`aubadream.comp`). One
  or two; glow on everything is fog.
- Contact shadows seat objects on a ground; without one they float.

## Haze and particles

```python
# air.py
HAZE = """float a = smoothstep(top, bottom, p.y) * amount;
return vec4(col * a, a);"""
MOTES = """vec2 g = (p + vec2(f * 0.6, -f * 0.4)) / 90.0;
vec2 cell = floor(g), q = fract(g) - 0.5;
vec2 j = vec2(hash(cell), hash(cell + 7.1)) - 0.5;
float on = step(0.82, hash(cell + 3.7));
float a = on * smoothstep(0.045, 0.0, length(q - j * 0.7)) * 0.6;
return vec4(col * a, a);"""
```

```python
# in frame(f): haze between the layers, dust in the light
im = over(self.sky)
im = glow(im, 1300, 560, 420, "#ffd9a0", k=0.8)
im.layer(self.far, soft=1.5)
im = over(im, ad.Shader(HAZE, top=560.0, bottom=900.0, amount=0.55, col="#f0b896"))
im.layer(self.mid)
im = over(im, ad.Shader(HAZE, top=700.0, bottom=1060.0, amount=0.35, col="#b98aa0"))
im.layer(self.near)
im = add(im, ad.Shader(MOTES, col="#ffe2b8"))
```

`self.sky`, `self.far`, `self.mid`, `self.near` are plates from `setup()`;
`over`, `add`, `glow` come from `aubadream.comp`, `HAZE` and `MOTES` from
`air.py`; `hash` and `noise` are predefined in shaders.

## Life without a camera

Pick two or three, slow and small: drifting dust (under 1 px a frame), a
light that flickers or passes, rain or leaves falling, water lines, a
breathing glow, a screen blinking. They keep a hold alive; they are not
events.

## What the owner has rejected

- Trees drawn as round blobs: they read as floating balls. Give vegetation
  a real silhouette (blades, reeds, serrated conifers, branches), and no
  trees at all where the place has none (an open plain).
- Large soft patches moving fast: they read as racing clouds. Real speeds
  ([parallax.md](parallax.md)).
- Pieces attached off centre in their housing.
- Look-alikes when fidelity to the user's reference art was asked: trace
  the reference as vector shapes (its contours and colours); tell the user
  if you could not.

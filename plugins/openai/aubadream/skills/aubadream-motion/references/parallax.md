# Depth in layers: parallax with World and Camera

Cards at different depths give real depth when something crosses in front,
or when a camera move was **asked** ([camera.md](camera.md): still by
default).

## The numbers

World in metres: z up, y into the picture. With `lens=1`, the camera sits
`cam.distance` metres before its target. A thing `d` metres behind the
target:

- looks `D / (D + d)` times its size (`D = cam.distance`);
- moves across the screen by the same factor when the camera trucks.

For `height=10.8, fov=30`: `D` is 20.15 m, so depth 0 m has factor 1.0, 10 m
0.67, 30 m 0.40. A truck of 1.5 m shifts them 150, 100 and 60 px.
`cam.px(points)` gives exact pixels: measure, do not guess.

| Layer | Depth behind target | Factor | Treatment |
|---|---|---|---|
| foreground frame | -8 to -4 m | 1.25 to 1.65 | darkest, soft or silhouetted |
| subject | 0 | 1 | sharpest, strongest contrast |
| mid ground | 8 to 15 m | 0.6 to 0.7 | less contrast |
| far | 25 to 60 m | 0.25 to 0.45 | pale or hazed |
| sky | `backdrop` | 0 | still |

## Cards that fill the frame at depth

```python
# depth.py
import aubadream as ad

CAM = ad.Camera(height=10.8, lens=1.0, fov=30.0)
DEPTHS = {"far": 30.0, "mid": 10.0, "near": 0.0}


def fill(depth, over=1.25):
    """Metres of a card covering the frame at depth; over: margin for a move."""
    k = over * (CAM.distance + depth) / CAM.distance
    return 10.8 * 16 / 9 * k, 10.8 * k
```

`self.sky` and the three `self.cards` (full-frame layers with transparent
sky) are painted in `setup()`.

```python
# in frame(f): MOVE is True only when the user asked for a camera move
slide = tween(f, 0, ad.BAR - 1, 0.0, 1.5, smooth) if MOVE else 0.0
cam = ad.Camera(target=(slide, 0.0, 0.0), height=CAM.height, lens=CAM.lens, fov=CAM.fov)
w = ad.World().backdrop(self.sky)
for name, depth in DEPTHS.items():
    width, height = fill(depth)
    w.card(self.cards[name], at=(0.0, depth, -height / 2), size=(width, height))
im = w.shoot(cam, shade=0.0)
```

`at` is the card's bottom centre. The margin (`over`) must exceed the
travel, or the card's edge shows: look at the first and last frame.

## Flat parallax without a World

For a few 2D layers, multiply one offset by each layer's factor:
`self.far.at(-slide_px * 0.4 - 100, 0)`. Paint each layer wider than the
frame by its travel.

## With a still camera

Depth still reads: overlap, size, haze, softness
([depth-light.md](depth-light.md)). Something moving behind one card and in
front of another (a bird, a paper) proves the space without any camera
move.

## Believable speeds

Far things cross the screen slowly. On screen, a thing at speed v (m/s),
in a view H metres tall at its depth, moves `v * 1080 / H / 24` px a frame.
A cloud at 5 m/s seen where the frame spans 2000 m: 0.11 px a frame. Big
soft patches sweeping fast read as racing clouds (the owner, 2026-12-04).

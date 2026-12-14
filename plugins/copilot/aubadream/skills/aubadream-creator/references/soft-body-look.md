# Dressing and styling a soft body

The wardrobe, materials and looks of `aubadream.body`
([soft-body.md](soft-body.md)).

## Wardrobe

Each call returns a `Kit`: add them with `+`, then `kit.figure(build, look)`.
It is cut on a skeleton: `sk = body.Skel(build)`, the same build as the
figure's.

| Call | Kinds |
|---|---|
| `hair(sk, kind, mat, length)` | bald crop short spiky mohawk afro bob long ponytail pigtails bun |
| `beard(sk, kind)` | mustache goatee full |
| `hat(sk, kind, mat, mat2)` | cap flat_cap brim top beanie toque helmet hood crown |
| `glasses(sk)` | rims, bridge, temples |
| `shirt(mat, sleeve)`, `sleeves(mat, length)` | long short none |
| `trousers(mat, flare=, shorts=)`, `boots(mat, height)` | height 0: shoes |
| `skirt(sk, mat, length, flare)` | over the knees at length 200 |
| `tails(sk, mat)`, `cape(sk, mat)`, `scarf(sk, mat)` | hang and swing with `ChainSim` |
| `held(sk, "L" or "R", kind)` | stick box ball handle |

Your own: `body.Garment(regions, mat, thick, t0, t1, flare, only=tags)` is
cloth over "torso", "pelvis", "arm", "leg", "foot"; `body.Extra(kind, joint,
A, B, ra, rb, mat=)` a solid on a joint, in rest coordinates (cap ell box ring
cone); `body.Chain(joint, points, radii)` a strand or strip that swings.

Materials are numbers: 0 skin, 1 upper cloth, 2 lower cloth, 3 shoes, 4 hair,
5 accent, 6 palm, 7 metal, 8 lining, 9 cap, 10 wood, 11 eye, 12 extra.

Look at a dressed figure from behind and in motion: a cape or tails can show
faint fold lines, `top` and `brim` hats are rounded domes, and a skirt follows
a walk's steps but not a sitting or a high kick.

## Looks

`body.Look(colors={...}, shade=, finish=, face=)`. Colours by name (skin upper
lower shoes hair accent palm metal lining cap wood extra ink white) over the
defaults. A style is computed on the whole body at once:

```python
import numpy as np
from aubadream import body


def two_tone(h: body.Hit, look: body.Look) -> np.ndarray:
    """Two bands of light, no gradient."""
    band = np.where(body.lambert(h) > .45, 1.0, .72)[:, None]
    flat = look.palette()[np.minimum(h.mat, len(look.mats) - 1)] * band
    f = h.face  # the painted face, straight RGBA
    return (flat * (1 - f[:, 3:4]) + f[:, :3] * f[:, 3:4]).astype(np.float32)


look = body.Look(shade=two_tone)
```

`h` holds, per visible pixel: `px, py` (canvas), `p` (model point: a pattern
on it sticks to the body as it turns), `n`, `nv` (view normal), `mat`,
`region` (`body.REGIONS`), `tag` (the muscle or piece: "nose", "uarm",
"biceps"), `side`, `ao` (dark in creases), `cover`, `depth`, `face`.

`finish(img, h, look)` returns the canvas with its outline and texture.
`body.ink_finish` draws one outline around the whole figure: never add a line
where two parts meet. `face(F)` paints with cairo on `F.c`; `F.P(x, y)`
places face units (x to the being's left, y down: eyes at -15.5 and 15.5,
-53; brows -68; mouth -22); `F.expr` has `eyes`, `brows`, `mouth`, `gaze`,
`blink`.

Other pictures: `body.put_person(back, fig, res, size, x, ground, yaw)` lays
the person on a painted backdrop, `body.turnaround(back, fig, res)` shows it
from four views.

## A library character

The characters with parts `character.skeleton`, `character.muscles` and
`character.skin` ([library.md](library.md)) carry an older copy of this
engine in their code. Read one for its build, wardrobe and look, and write
them on `aubadream.body`: the calls have the same names; its `STYLE`,
`_shade(h)`, `_finish(img, h)` and `_face(F)` become a `Look` (add the `look`
argument; `F.expr["eyes"]` is now `F.expr.eyes`). Do not import its engine.

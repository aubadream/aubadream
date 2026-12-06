# Drawing text in the kit

The kit has no text verb. Text is drawn with pycairo in `setup()` onto a
`Cel`, cached as a plate, and placed in `frame(f)`. For kinetic type, one
plate per letter (or per word). Put this file at the film's root:

```python
# lettering.py
import cairo

from aubadream.ink import Cel

SANS = "Segoe UI Variable Display"


def face(ctx, size, family=SANS, bold=True):
    weight = cairo.FONT_WEIGHT_BOLD if bold else cairo.FONT_WEIGHT_NORMAL
    ctx.select_font_face(family, cairo.FONT_SLANT_NORMAL, weight)
    ctx.set_font_size(size)
    options = cairo.FontOptions()
    options.set_hint_metrics(cairo.HINT_METRICS_OFF)
    ctx.set_font_options(options)


def probe():
    return cairo.Context(cairo.ImageSurface(cairo.FORMAT_ARGB32, 1, 1))


def missing(family):
    """True when cairo would silently draw its fallback instead of family."""
    seen = []
    for name in (family, "no such family"):
        c = probe()
        face(c, 100, name, bold=False)
        e = c.text_extents("Hamburgefons 0123")
        seen.append((e.x_advance, e.height, c.font_extents()[0]))
    return seen[0] == seen[1]


def pick(*families):
    return next((x for x in families if not missing(x)), families[-1])


def layout(text, size, track=0.0, family=SANS, bold=True):
    """[(char, pen x from the line's start)] and the line's width in px."""
    c = probe()
    face(c, size, family, bold)
    out, x = [], 0.0
    for ch in text:
        out.append((ch, x))
        x += c.text_extents(ch).x_advance + track * size
    return out, x - track * size


def glyph(text, size, color, family=SANS, bold=True, heavy=0.0):
    """text on its own sheet, pen origin at (size // 4, size) in it.
    heavy > 0 strokes it thicker (0.045 gives a black weight)."""
    pad = size // 4
    width = layout(text, size, 0.0, family, bold)[1]
    c = Cel((0, 0, int(width) + 2 * pad + pad, int(size * 1.35)))
    face(c.ctx, size, family, bold)
    c.ctx.move_to(pad, size)
    c.ctx.text_path(text)
    c.paint(color)
    if heavy > 0:
        c.ink(heavy * size, color)
    return c.layer()
```

## Use it

- Place a plate so its pen origin lands at (x, baseline):
  `plate.at(x - size // 4, baseline - size)`.
- Centre a line: `x = (ad.W - layout(text, size, track)[1]) / 2`.
- Fade it: `im.layer(plate.at(x, y), k=alpha)` (a placed plate has no
  opacity of its own; `over()` always lays at 1).
- Scale or turn about the word's centre: `plate.pose(cx, cy, scale=s)`.
- Cache keys must name everything that changes the drawing:
  `f"title-{ch}-{size}-{color}"`. Two shots using the same key get the
  same plate, whatever their code draws.
- Multi-line: one plate a line, baselines `size * 1.2` apart.

## Fonts verified on Windows 11

| Family string | Regular | Bold |
|---|---|---|
| `Segoe UI Variable Display`, `Segoe UI Variable Text` | yes | yes |
| `Segoe UI`, `Arial`, `Calibri`, `Verdana`, `Trebuchet MS` | yes | yes |
| `Bahnschrift` (DIN-like signage) | yes | yes |
| `Georgia`, `Cambria`, `Constantia`, `Palatino Linotype`, `Times New Roman` | yes | yes |
| `Corbel`, `Candara`, `Century Gothic`, `Sitka Display` | yes | yes |
| `Consolas`, `Cascadia Mono`, `Cascadia Code` | yes | yes |
| `Impact` (heavy condensed) | yes | no change needed |

## Traps

- **A family that is not found draws as Arial, with no error.** Weight
  names are not families: `Segoe UI Black`, `Segoe UI Semibold`,
  `Segoe UI Light`, `Arial Black`, `Calibri Light` all fall back. Heavier
  than bold: `heavy=0.045`, or `Impact`.
- **Do not use `FontOptions.set_variations`** (`wght=...`): on the Windows
  build tested (cairo 1.18.6) it also slanted variable fonts.
- **Other systems** have other fonts: write `pick("Segoe UI Variable
  Display", "Inter", "DejaVu Sans")`, print what was picked, and look at a
  still. `missing("Arial")` is true on Windows because Arial **is** the
  fallback.
- cairo's "toy" text API has no kerning, no complex scripts and no emoji
  fallback (cairographics.org/manual/cairo-text.html). Check pairs such as
  "AV" or "To" in titles and nudge a letter's x by hand if a hole shows.
  Arabic, Indic or CJK text: ask the user for another path.
- After text, call `c.ctx.new_path()` before drawing a shape on the same
  sheet.
- A glyph missing from the font draws nothing or a box: look at the still.

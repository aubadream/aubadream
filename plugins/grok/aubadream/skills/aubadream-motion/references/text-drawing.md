# Drawing text

Words on the screen are `ad.type` (aubadream-creator, `references/type.md`:
read it first). `text` sets blocks, `letters` moves letter by letter,
`type_on` types, `captions` subtitles a voice. It wraps, fits, outlines,
casts shadows and halos, and refuses in `setup()` a text outside the safe
zone, too small or too brief. Never write a text class of your own.

```python
# setup()
self.title = ad.type.text("MAKE IT LAND", 170, track=0.04, on=(0, None))
# frame(f)
return self.title.draw(im, f)
```

## Text inside a drawing

A sign that turns, a label on an object, a page in the scene: paint it
with the drawing, with cairo on a `Cel`, in `setup()`. Words on the frame
that bend, lean in perspective, follow a curve or hold footage are
`ad.type` (`warp=`, `along()`, `fill=`: aubadream-creator,
`references/kinetic.md`).

```python
cel = Cel((x, y, w, h))
cel.ctx.select_font_face("Georgia", cairo.FONT_SLANT_NORMAL, cairo.FONT_WEIGHT_BOLD)
cel.ctx.set_font_size(48)
cel.ctx.move_to(x + 20, y + 60)   # the baseline
cel.ctx.text_path("OPEN")
cel.paint("#1b1512")
cel.ctx.new_path()                # before the next shape
```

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

Give `ad.type` several, best first, for another system:
`family=("Segoe UI Variable Display", "Inter", "DejaVu Sans")`.

## Traps

- **In raw cairo a family that is not found draws as Arial, with no
  error** (`ad.type` refuses it instead). Weight names are not families:
  `Segoe UI Black`, `Segoe UI Semibold`, `Arial Black`, `Calibri Light`.
  Heavier than bold: an `outline` of the fill's colour, or `Impact`.
- **Do not use `FontOptions.set_variations`** (`wght=...`): on the Windows
  build tested (cairo 1.18.6) it also slanted variable fonts.
- cairo's "toy" text API has no kerning, no complex scripts and no emoji
  fallback (cairographics.org/manual/cairo-text.html). Check pairs such as
  "AV" or "To" in titles. Arabic, Indic or CJK text: ask the user for
  another path.
- A glyph missing from the font draws nothing or a box: look at the still.

# Colour: value first

## 1. Value structure before hue

The picture must read in grey. Plan three value groups: dark, middle,
light. Give one group most of the frame, a second less, the third only the
focal point. If subject and ground are both middle values, no hue will
save it.

- Subject against ground: a large value jump (dark on light or light on
  dark). Check on the greyscale still ([checks.md](checks.md)).
- Far things lighter and flatter (day) or darker and bluer (night); near
  things hold the deepest darks and the sharpest edges.
- Never two saturated colours of the same value touching: the edge
  vibrates (pure red on pure blue, red on green).

## 2. Proportions

About 60 % ground, 30 % second tone, 10 % accent or less (an interior
design convention that works on screens). The accent marks the focal point
and nothing else: if everything is accented, nothing is.

Default film palette: one ground, one second ground (a step lighter or
darker), one ink for text and shapes, one accent, optionally a second
accent for contrast within data. Five hex values written at the top of the
film, used by name everywhere.

## 3. Harmony

| Scheme | How | Feels |
|---|---|---|
| analogous + one complement (default) | grounds within 40 degrees of hue, accent opposite | calm with a clear point |
| complementary | two opposites, one dominant | energy, drama (teal and orange) |
| monochrome + neutral | one hue in many values | elegant, serious |
| triad | three hues 120 degrees apart, one dominant | playful, toy, poster |

- Greys and blacks are tinted toward the ground's hue, never neutral
  `#808080`; whites are warm or cool, never pure.
- Shadows shift cooler and more saturated, lights warmer (or the reverse
  at night): a shadow is not the same colour plus black.
- Saturation budget: large areas muted, small areas vivid.

## 4. Meaning and continuity

A colour keeps its meaning for the whole film: if orange is "us" in shot
2, it is not a warning in shot 5. Change the ground colour to mark a new
chapter; keep it otherwise. Do not rely on hue alone for information (add
position, label or shape): some viewers cannot tell red from green.

## 5. Grading with `ad.finish`

Grade the whole frame last, once:

| Setting | Effect | Sensible range |
|---|---|---|
| `lift=(r, g, b)` | the colour black becomes | 0 to 0.1 |
| `gain=(r, g, b)` | the colour white becomes | 0.85 to 1.1 |
| `gamma` | above 1 brightens mid tones, below 1 darkens them | 0.85 to 1.15 |
| `vig` | darkened corners | 0 to 0.35 |

```python
# grade.py
WARM = dict(gain=(1.0, 0.95, 0.86), lift=(0.03, 0.05, 0.10))  # amber light, blue shade
PUNCH = dict(gain=(1.08, 1.08, 1.08), gamma=0.85)             # deeper, more contrast
FADED = dict(lift=(0.08, 0.06, 0.05), gain=(0.95, 0.93, 0.90))  # old print
```

Use it as `return ad.finish(im, f, **WARM, vig=0.2)`. One grade for the
whole film (or one per chapter); a different grade in every shot reads as
different films. Grade after choosing good colours, never to rescue bad
ones. The grade also changes your text colours: compute contrast on the
finished still.

## 6. Ready palettes

[palettes.md](palettes.md): ten by mood with measured contrast. Take one,
change one hue if the brief needs it, re-measure. If the user or a library
dream gives colours, use those (aubadream-creator, styles and dreams).

## Failures

| You wrote | Do instead |
|---|---|
| a purple to blue gradient behind everything | a ground that means something to the subject, mostly flat |
| five accents | one accent, one support |
| neon on neon text | ink with 7:1, neon only as shapes |
| grey text on grey | recompute; 4.5:1 is the floor |
| pure #000 and #fff | tinted near black and off white |

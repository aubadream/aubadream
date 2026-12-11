# Data in motion

A chart in a film says **one** sentence ("2025 almost doubled"). Write it
first; the animation exists to make that sentence obvious.

## Rules

- Heer and Robertson's study of animated statistical graphics
  (idl.cs.washington.edu/files/2007-AnimatedTransitions-InfoVis.pdf):
  keep the graphic valid at every instant, move similar things together,
  stage complex changes into simple steps, make a transition as long as
  needed and no longer (their stages ran about a second).
- Order: **context** (axis, labels) is there first, then **data** grows,
  then **focus** (one mark lights up), then **claim** (a short annotation),
  then still.
- One kind of change per step: never rescale the axis while the values
  move.
- Bars start at zero. A line's axis may not, and says so.
- Label the marks directly; no legend to look up, no gridline forest.
- Grey (or the muted tone) for context, the accent for the one that
  matters.
- Show real numbers from the user or a cited source. Never invent data for
  a real subject; label placeholders as such and say so.

## Timing

| Step | Frames |
|---|---|
| a bar grows | 10 to 16, `snap` |
| between bars | 2 to 4 |
| counter reaching its value | with its bar, or 12 to 24 `ease_out` |
| rearranging marks (sort, regroup) | 12 to 24, `smooth`, one stage a time |
| highlight | 4 to 8 |
| read the claim | 24+ still; 5 to 12 words need 2 bars |

## Bars from the baseline

`self.bar` is one full-height plate (`layer_of(colour, np.ones((TALL,
WIDE), np.float32))`).

```python
# in frame(f): four bars grow from y = 900, 3 frames apart
for i, value in enumerate((18, 27, 41, 76)):
    x = 360 + i * 320
    h = tween(f, 2 + 3 * i, 14 + 3 * i, 0.0, value / 80)
    if h > 0:
        im.layer(self.bar.pose(x, 900, sy=h, pivot=(0.0, 1.0)))
        self.number(im, round(h * 80), x + 110, 900 - h * 560 - 28)
```

## Numbers that do not jitter

One plate per digit, each centred in a fixed cell.

```python
# in setup()
self.digits = {d: ad.cache(f"num-{d}", lambda d=d: glyph(d, 120, INK, "Bahnschrift")) for d in "0123456789"}
self.dw = {d: layout(d, 120, 0.0, "Bahnschrift")[1] for d in "0123456789"}
self.cell = max(self.dw.values())
```

```python
# a method of the shot: value centred on cx, standing on base
def number(self, im, value, cx, base):
    s = str(value)
    x = cx - len(s) * self.cell / 2
    for d in s:
        im.layer(self.digits[d].at(x + (self.cell - self.dw[d]) / 2 - 30, base - 120))
        x += self.cell
```

(30 is `120 // 4`, the pad of `glyph`.) Round to the precision you will
hold: `9,8` flickering decimals cannot be read.

## Shapes of change

| Message | Motion |
|---|---|
| growth | bars or a line rising left to right |
| share | one bar split, or a ring filling from 12 o'clock clockwise |
| ranking | bars re-sorting, the subject tracked in accent |
| before and after | hold before, one move, hold after |
| scale | start close on the small one, then reveal the big one by shrinking the world about it |

Line charts: [shapes-reveals.md](shapes-reveals.md), "a line that draws
on". For a ready chart kit, search the library (aubadream-creator).

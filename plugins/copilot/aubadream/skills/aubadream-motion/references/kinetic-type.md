# Kinetic typography recipes

The words are the actors. Pick **one** recipe per title, keep entry 6 to 14
frames, then still 24+ (aubadream-creator, `references/timing.md`). Needs
`lettering.py` ([text-drawing.md](text-drawing.md)) and `tween.py`
([easing.md](easing.md)); eases from `aubadream.keys`, `shake` from
`aubadream.kit`. A full shot: [worked-example.md](worked-example.md).

## Choose by meaning

| The words say | Recipe | Frames |
|---|---|---|
| a calm claim | letters rise and fade, 0.75 f apart | 12 to 14 |
| a shout, a price, "NOW" | slam: scale 1.6 to 1 with `ease_in`, then shake | 5 + 6 |
| a reveal, an answer | rise from behind a line | 8 to 10 |
| a list, a rhythm | word swap on each beat, same place | cut |
| typing, search, code | type on, 1 frame a letter, a cursor | n letters |
| growth, openness | tracking opens while the word fades in | 12 to 14 |
| correction, "not this, that" | strike rule draws, new word pushes it up | 6 + 8 |

## Letters rise (default)

`self.glyphs` is `[(plate, x, y), ...]` built from `layout`, spaces skipped.

```python
# in frame(f): letters rise 90 px, a letter every 0.75 frame
for k, (plate, x, y) in enumerate(self.glyphs):
    t = f - 0.75 * k + 2  # + 2: frame 0 already shows the first letters
    alpha = tween(t, 0, 4, 0.0, 1.0)
    if alpha > 0:
        im.layer(plate.at(x, y + tween(t, 0, 7, 90.0, 0.0)), k=alpha)
```

## Slam

`self.word` is one plate of the whole word, centred on (960, 500).

```python
# in frame(f): hits on the beat at frame 10, stays still after 16
if f >= 5:
    s = tween(f, 5, 10, 1.6, 1.0, ease_in)
    dx, dy = shake(f, 10, amp=16, decay=2) if 10 <= f < 16 else (0.0, 0.0)
    im.layer(self.word.pose(960 + dx, 500 + dy, scale=s), k=tween(f, 5, 8, 0.0, 1.0))
```

Draw the plate at the largest size shown or bigger; a plate scaled up past
its drawn size goes soft. Here draw it 1.6 times larger and use scales
`s / 1.6` if the first frames must be crisp.

## Type on

```python
# in frame(f): one letter a frame, a block cursor after the last one
shown = min(max(f - 4, 0), len(self.glyphs))
for plate, x, y in self.glyphs[:shown]:
    im.layer(plate.at(x, y))
if f % 10 < 6 or 0 < shown < len(self.glyphs):
    im.layer(self.cursor.at(self.stops[shown], 440))
```

`self.stops[i]` is the cursor's x after i letters (from `layout`).

## Word swap on the beat

```python
# in frame(f): words in the same place, one a beat, each pops 8 %
i = min(f // ad.BEAT, len(self.words) - 1)
age = f - i * ad.BEAT
s = tween(age, 0, 4, 1.08, 1.0)
im.layer(self.words[i].pose(960, 500, scale=s))
```

At 10 frames a word this is rhythm, not reading: single short words only.
The last one holds 24+ frames: one bar takes two words (0 and 10); three
to six words need a two bar shot.

## Tracking opens

```python
# in frame(f): letters spread from tight to their final place about x 960
open_ = tween(f, 0, 14, 0.9, 1.0, ease_out)
a = tween(f + 2, 0, 8, 0.0, 1.0)  # frame 0 already shows it
if a > 0:
    for plate, x, y in self.glyphs:
        im.layer(plate.at(960 + (x - 960) * open_, y), k=a)
```

## Rise from behind a line, strike, wipe

The kit has no per-frame mask: see [shapes-reveals.md](shapes-reveals.md).

## Never

- every letter spinning, bouncing and glowing at once;
- a wave, wobble or re-scramble on words being read;
- a second recipe added only to fill the bar: shorten the shot instead;
- letters 3 frames apart (heavy), or a whole paragraph animated by letter;
- animating text out slowly: cut, or leave in 4 to 8 frames.

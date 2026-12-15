# Kinetic typography recipes

The words are the actors. Pick **one** recipe per title, keep entry 6 to 14
frames, then still 24+ (aubadream-creator, `references/timing.md`). All of
them are `ad.type` (aubadream-creator, `references/type.md`): made in
`setup()`, drawn in `frame(f)`. A full shot:
[worked-example.md](worked-example.md).

## Choose by meaning

| The words say | Recipe | Frames |
|---|---|---|
| a calm claim | letters rise, 0.75 f apart | 12 to 14 |
| a shout, a price, "NOW" | slam: scale 1.6 to 1 with `ease_in`, then shake | 5 + 6 |
| a reveal, an answer | a block rises from behind its line | 8 to 10 |
| a list, a rhythm | a line per beat, earlier ones stay, dimmed | cut |
| typing, search, code | type on, 1 frame a letter, a caret | n letters |
| growth, openness | letters spread into place | 12 to 14 |
| correction, "not this, that" | a strike rule draws, the new word pushes it up | 6 + 8 |

## Letters rise (default)

```python
# setup()
self.title = ad.type.letters("MAKE IT LAND", 170, every=0.75, entry=7, on=(-2, None))
# frame(f): on=(-2, ...) is already arriving at frame 0
self.title.draw(im, f)
```

## Slam

```python
# setup()
self.word = ad.type.text("NOW", 320, enter="cut", on=(5, None))
# frame(f): hits on frame 10, stays still after 16
dx, dy = shake(f, 10, amp=16, decay=2) if 10 <= f < 16 else (0.0, 0.0)
self.word.draw(im, f, dx=dx, dy=dy, scale=ad.kf(f, [(5, 1.6), (10, 1.0)], ad.ease_in))
```

## Reveal, list, typing

```python
self.answer = ad.type.text("Twice a day.", 150, on=(12, None))        # rise
self.items = [ad.type.text(t, 72, enter="cut", at=(160, 360 + 130 * i), align="left", on=(i * ad.BEAT, None))
              for i, t in enumerate(("Draw", "Listen", "Render"))]    # one a beat, in a 2 bar shot
self.cmd = ad.type.type_on("aubadream render", 72, family=ad.type.MONO, on=(8, None))

# frame(f): earlier items dim to 40 %
for i, item in enumerate(self.items):
    item.draw(im, f, k=1.0 if f < (i + 1) * ad.BEAT or i == 2 else 0.4)
```

A title up for one beat only is refused: it is rhythm, not reading. Rhythm
words are their own kind: below.

## A word a beat, over footage

The filmed promos' grammar: a question built a word per subdivision over
cuts it outlives, each word moving by what it means, the last landing
hard; letters that converge into the answer; a word swelling with the
score; a word that flies at the eye to end the phrase. `ad.type.words`
(aubadream-creator, `references/kinetic.md`):

```python
self.q = ad.type.words("Can we skip the needle?", 150, ad.type.beats(0, 1, 1.5, 3, 3.5), end=60,
                       fx={"skip": ad.type.bounce(), "needle?": ad.type.stretch()}, out=ad.type.fly())
```

| The word says | Effect |
|---|---|
| a hit, a shout | `slam()` + `shake()` |
| skipping, jumping over | `bounce()` |
| thin, sharp, a needle | `stretch()` |
| found, assembled, understood | `converge()` (letters gather) |
| more, bigger, discover | `grow()` across the hold |
| speed, a dive | `out=fly()`, or a `knockout` card diving through a letter |
| life, a picture | `fill=` the footage inside the letters |

One gesture a word, a different one each phrase: a whole film on one text
effect reads as a template. A text is held across several cuts; the cuts
can be 0.2 s, the words are not.

## Letters spread into place

```python
def spread(i: int, n: int, t: float) -> ad.type.Shift:
    p = ad.ease_out(min(t / 14.0, 1.0))
    return ad.type.Shift(dx=(i - (n - 1) / 2) * 18.0 * (1.0 - p), k=min(t / 6.0, 1.0))

self.title = ad.type.letters("OPEN UP", 160, every=0.0, entry=14, move=spread)
```

## Strike

`.box` is the ink's rectangle: draw the rule against it, a cached plate
grown from its left end.

```python
x, y, w, h = self.old.box.x, self.old.box.y, self.old.box.w, self.old.box.h
grow = ad.kf(f, [(20, 0.001), (26, 1.0)], ad.snap)
im.layer(self.rule.pose(x, y + h * 0.55, sx=grow, pivot=(0.0, 0.5)))
```

Rise from behind a shape, or a wipe of a picture:
[shapes-reveals.md](shapes-reveals.md).

## Never

- every letter spinning, bouncing and glowing at once;
- a wave, wobble or re-scramble on words being read;
- a second recipe added only to fill the bar: shorten the shot instead;
- letters 3 frames apart (heavy), or a whole paragraph animated by letter;
- animating text out slowly: cut, or `leave=` 4 to 8 frames.

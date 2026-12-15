# Kinetic type: words on the music

Words flashed one at a time, a gesture each, pictures inside them, bent,
on a curve: all `ad.type` ([type.md](type.md) first), never cairo plates
moved by hand. Recipes by meaning: aubadream-motion `kinetic-type.md`.

```python
TIMES = ad.type.beats(0, 1, 1.5, 3, 3.5)            # shot frames from beats

class Shot:
    EVENTS = [(t, "word", {}) for t in TIMES]       # the sound spots each word

    def setup(self) -> None:
        self.q = ad.type.words("Can we skip the needle?", 150, TIMES, end=60,
                               fx={"Can": ad.type.slam(), "skip": ad.type.bounce(),
                                   "needle?": ad.type.chain(ad.type.stretch(), ad.type.shake(10))},
                               out=ad.type.fly(), halo=ad.type.Halo())
        self.life = ad.type.text("LIFE", 460, enter="cut", fill=EDIT, read="glance", on=(0, 30))
        self.card = ad.type.knockout("GOOD", 460, color="#f2ece2", on=(30, None))
        self.ring = ad.type.along("one breath at a time", 54, ad.type.arc((960, 560), 330, start=200, sweep=140),
                                  slide=ad.ramp(-40, 40), fx=ad.type.converge(160, 10), every=0.8, on=(30, 80))

    def frame(self, f: int) -> ad.Screen:
        im = EDIT.frame(f)
        self.card.dive(im, f, 1, start=64, frames=14)   # through the first O, onto the footage
        return self.q.draw(im, f)
```

| Call | What |
|---|---|
| `words(content, size, times, mode="build", fx=, out=, end=, shutter=0.5)` | a phrase a word at a time: `"build"` the line growing in place, `"replace"` one word (or a list's chunk: `["There's", "more to", "discover"]`) after another in one spot. `fx`: one effect, a list, or `{word: effect}`; `out`: the way out at `end` (in `replace`, before each next word). Every move blurs by its own speed (`shutter`) |
| `read="glance"` on `text`/`letters` | one to three words flashed on a beat: timed as a glance, not as a title |
| `fill=` on any text | footage in the letters: an `ad.edit`, a shader, a plate, a colour, or `f -> one` (a colour that changes on a beat) |
| `warp=` on any text | the word bent as one shape, settling in its frames: `ripple(height, length)`, `shear(deg)`, `bulge(amount)`, `twist(deg)`, `perspective(tilt=, turn=, depth=)` (held) |
| `knockout(content, size, color=)` | a card with the words cut out, the picture under it seen through; `.draw(im, f, scale, about, angle)`, `.dive(im, f, i, start, frames)` through character `i`, `.inside(i)` the deepest point of its stroke |
| `along(content, size, path, place=0.5, slide=, fx=, every=)` | a line on a curve (points: `arc(centre, r, start, sweep)`, `wavy(left, width, height, waves)`), each letter on its slope; `slide` runs it along (`ad.ramp`, `ad.keyed`) |

## Effects

Each is also a `letters(move=...)`: `slam(scale, frames)` lands big and
settles; `shake(pixels, frames)`; `bounce(hops, height, travel)` skips in
like a stone, squashed where it touches; `stretch(sx, sy)` springs back from
thin and tall; `converge(spread)` letters come together; `grow(to, frames)`
swells while read; `wave(height)` a hop through the letters; `scatter()` and
`fly()` are ways out; `gesture((frame, ad.type.Shift(...)), ...)` your own
keyed pose (`Shift`: `dx dy scale angle k sx sy`); `chain(a, b)` several at
once.

**Pick per word by what it means**, never one effect for a whole film: a
word skipping (`bounce`), a needle (`stretch`), a hit (`slam` + `shake`),
something found (`converge`), speed (`fly`). Hold one text across several
pictures: the cuts are fast, the words are read.

## The glance

`words()` and `read="glance"` time each word as rapid serial visual
presentation does: 250 words a minute (0.24 s, 6 frames at 25 fps), short
words 0.9 of that, a word of 8 letters or more 8 % more a letter, 1.5 times
before a comma, 2.2 times at the end of a sentence. A word is readable from
its start plus its effect's hidden frames (letters still converging) until
the next word is (in `"build"`) or until it goes. Three words at most a
glance; more is a line (`text()`). Refused like the rest: give the word its
time, never `read=False`.

## Mistakes

- `EVENTS` is read without `setup()`: build it from the times, not from
  the `Words` object.
- `fill=EDIT` reads the edit at the shot's frame: the same edit drawn under
  the words and in them is one picture, seen twice.
- A dive aims at the deepest point of a stroke (`inside(i)`), never at a
  counter (the hole of an O is the card).

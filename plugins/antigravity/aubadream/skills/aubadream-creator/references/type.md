# Words on screen: `ad.type`

Titles, labels, sentences, typing and captions. Never write a text class or
paint captions yourself. Make every text in `setup()`, draw it in
`frame(f)` onto the screen: `.draw(im, f)` returns `im`. How long each
stays: [timing.md](timing.md). Design: `aubadream-motion`.

Words are on the frame, not the stage: no `ad.View` moves them, and `at=` is
in frame pixels (`ad.pick(wide, tall)` for both formats, [view.md](view.md)).

```python
def setup(self) -> None:
    self.title = ad.type.text("The tide is not a surprise", 130, at=(960, 420), on=(4, None),
                              halo=ad.type.Halo())
    self.name = ad.type.letters("AUBADREAM", 200, at=(960, 700), on=(20, None))
    self.cmd = ad.type.type_on("claude --help", 56, family=ad.type.MONO, at=(96, 960), align="left",
                               on=(8, None))

def frame(self, f: int) -> ad.Screen:
    im = ad.Screen().layer(self.ground)
    self.title.draw(im, f)
    self.name.draw(im, f)
    return self.cmd.draw(im, f)
```

## The three kinds

| Call | What |
|---|---|
| `text(content, size, enter="rise", entry=10)` | a block: balanced lines (`"\n"` forces one). `enter`: `rise` (from behind the baseline), `wipe`, `fade`, `cut` |
| `letters(content, size, every=0.8, entry=10, move="rise")` | letter by letter. `move`: `rise`, `drop`, `grow`, or `move(i, n, t) -> ad.type.Shift(dx, dy, scale, angle, k)` |
| `type_on(content, size, every=1.0, caret=True)` | typed, a caret after it; `.keys` are the strokes' frames |

Keywords of all three:

| Keyword | Meaning |
|---|---|
| `color`, `family`, `bold`, `italic`, `track` | the face. `family`: a name or several, best first: `ad.type.SANS` (default), `SERIF`, `MONO` |
| `at`, `align`, `valign` | the anchor in pixels (default the middle), `left` `center` `right`, `top` `middle` `baseline` `bottom` |
| `width`, `lines`, `leading`, `fit` | wrap width and most lines; `fit=True` shrinks until it goes in |
| `outline`, `shadow`, `halo` | `ad.type.Outline(color, width)`, `Shadow(color, dx, dy, blur, opacity)`, `Halo(color, radius, opacity)` |
| `on=(start, end)` | the shot's frames; `end=None`: to the end and under the next transition. A start under 0 is already arriving at the cut |
| `leave` | frames going out, the way it came |
| `hud` | `False`: a sign or a label standing in the world, in stage pixels, seen through the shot's window |

`draw` also takes `dx`, `dy`, `k` (and `scale`, `angle` for `text`), keyed
by you: `scale=ad.kf(f, [(5, 1.6), (10, 1.0)], ad.ease_in)` is a slam.
`.box` (x, y, w, h of the ink) places a rule or an underline against it.

## Refused

`setup()` raises `ad.type.Refused`, saying what to change, when a text:

- stands outside the safe zone (5 % in from each side; on a 9:16 frame
  clear of the apps: 14 % top, 25 % bottom, 6 % left, 12 % right);
- is under 32 px on a 1920 x 1080 or 1080 x 1920 frame;
- is not up long enough: still 1 s at least and 20 characters a second,
  on screen 1.2 s at least. Its `leave` counts against the still time, even
  when the text goes with the end of the shot. A word on the music
  (`read="glance"`, `words()`) needs a glance's time instead ([kinetic.md](kinetic.md));
- names a font this machine does not have. A font FILE needs none
  installed: `family="fonts/yuji.ttf"` (or a `Path`; from the film's
  folder) draws its outlines through the engine: `.ttf`, `.otf` (CFF),
  `.woff` and `.woff2`; a `.ttc` collection is refused. The file decides the
  weight (`bold`, `italic` do nothing), its kern table is applied (no
  ligatures, no shaping), and a character the file lacks is refused rather
  than drawn as a box.

Words written by hand, stroke after stroke in their order and direction:
`ad.type.brush("律速", 300, family="fonts/YujiBoku-Regular.ttf", on=(12, None))`
in `setup()`, `.draw(im, f)` in `frame(f)`. It needs a font file (the ink is
its outlines). Kanji and kana take KanjiVG's order (fetched once per
character into this machine's cache; offline: `AUBADREAM_KANJIVG`, a folder
of its `kanji/` files); any other character is swept left to right, and
`.ordered` says whether all came from KanjiVG. `.strokes` lists
(character, start, end) frames: lay a brush sound on each. `pace` (ems a
second), `pause` and `gap` (frames between strokes and characters), `soft`
and `tip` shape the ink. A film that shows KanjiVG's order credits it
(CC BY-SA 3.0, Ulrich Apel and the KanjiVG contributors).

Words timed on a voice take come from `ad.align(take, script, at=...)`
(aubadream-voice, `references/film-timing.md`): `cues.frames(origin)` for
`words()`, `cues.speech()` for captions.

Fix the text, never work around it. `read=False` is only for what nobody
reads: a far sign, a wall of words.

## Captions

Times are film frames. Put what is said in one file of the film:

```python
# spoken.py
SPOKEN = (
    ad.type.said(take, at=24, text="The tide comes in twice a day."),
    ad.type.line("Nobody has to ask it.", 120, 160),   # no word times
)

# in each shot
def setup(self) -> None:
    self.captions = ad.type.captions(*SPOKEN, mark="#ffcc33")

def frame(self, f: int) -> ad.Screen:
    ...
    return self.captions.draw(im, f)   # last; finds the shot's start itself
```

- `said(take, at)`: a take of `ad.say`, `ssml` or `sing` whose second 0
  plays at film frame `at`; give `text=` when the take was made from IPA.
  Never speak again in `setup()` (every render process would): have the
  voice script write each line's text and film frames to a JSON file, and
  build one `ad.type.line(text, start, end)` a line from it.
- Cut by sentence, silence and voice, 42 characters a line, 2 lines, at
  most 7 s, two frames apart. A caption stays up as long as it takes to read
  it: 5/6 s at least, 3 words a second and 20 characters a second. One that
  the voice leaves less than that is refused: slow the voice, part the lines
  or write it shorter.
- `mark`: the word being said; `colors={"narrator": "#9fd4ff"}` by voice;
  `panel=ad.type.Panel()` a ground behind; `size`, `y`, `chars`, `lines`.
- The SubRip file, once: `ad.type.captions(*SPOKEN).srt("out/film.srt")`.

Words on the music, a word at a time, with gestures, footage inside the
letters, bends, a knockout card, a line on a curve: [kinetic.md](kinetic.md).
A sign that turns with a drawing is painted on a `Cel` with that drawing.

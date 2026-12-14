# Typography on screen (1920 x 1080)

How to draw it: [text-drawing.md](text-drawing.md). How long it stays:
aubadream-creator `references/timing.md` (entry 6 to 14 frames, still 24+).

## Sizes

`set_font_size` is the em in pixels; capitals are about 0.7 of it.

| Role | Size px | Weight | Line height |
|---|---|---|---|
| giant word or number | 250 to 420 | bold or stroked heavy | 1.0 |
| title (1 to 4 words) | 140 to 220 | bold | 1.0 to 1.1 |
| headline (5 to 8 words) | 88 to 120 | bold | 1.15 |
| sentence | 56 to 72 | regular or bold | 1.25 to 1.35 |
| label, caption, axis | 40 to 48 | regular | 1.3 |
| absolute floor | 32 | regular | never smaller |

Where it is watched decides the floor. Apple's TV guidance on a 1920 x 1080
canvas is 29 pt body, 23 pt minimum
(developer.apple.com/design/human-interface-guidelines/typography). A
16:9 video in a phone held upright (about 390 pt wide) shrinks 1920 px by
about 5: for a social feed keep every word at 54 px or more.

## Line length and breaks

- Titles: 1 to 4 words a line, at most 2 lines. Sentences: at most 32 to
  42 characters a line, 2 lines (Netflix subtitles: 42,
  partnerhelp.netflixstudios.com "Timed Text Style Guide").
- Reading speed at most 17 to 20 characters a second (same guide) and 3
  words a second (BBC and EBU subtitling guides). A caption is up 5/6 s at
  least.
- Break by sense ("Ideas / don't wait", never "Ideas don't / wait"). No
  single short word alone on the last line.
- A text box is never wider than 1400 px unless it is one giant word.

## Alignment

Flush left for anything over two lines. Centred only for 1 to 2 short
lines. Never justified. Numbers that change use fixed-width cells so they
do not jitter ([data-motion.md](data-motion.md)).

## Spacing letters

| Setting | Tracking (fraction of size) |
|---|---|
| all capitals, small labels | +0.05 to +0.12 (practicaltypography.com/letterspacing.html) |
| big capitals titles | +0.02 to +0.06 |
| lowercase running text | 0 |
| giant lowercase or numbers over 200 px | -0.01 to -0.02 |

Capitals for short lines only (under one line of text). Running text and
anything over 6 words stays in sentence case.

## Pairing

Default: one family, two roles (bold title, regular support). At most two
families, and they must differ clearly: a serif title with a sans support,
or a condensed display with a plain sans. Two similar sans faces look like
a bug.

| Voice | Title | Support |
|---|---|---|
| modern, neutral (default) | Segoe UI Variable Display bold | Segoe UI regular |
| technical, signage | Bahnschrift bold | Bahnschrift regular |
| editorial, human | Georgia bold | Segoe UI regular |
| loud poster | Impact | Segoe UI bold |
| code, data | Consolas bold | Consolas regular |

## Contrast and legibility

- Contrast ratio text to what is right behind it: 4.5:1 minimum, 3:1 only
  for large text (WCAG 2.2, w3.org/TR/wcag22, 1.4.3). On video, which is
  compressed and glanced at, aim 7:1 or more for anything that matters.
  Compute it ([checks.md](checks.md)); never judge by eye.
- Over a busy picture: calm the picture under the words (a darker or
  lighter band, a blurred ground) before adding outlines or shadows.
- Pure white on pure black glares: use an off white (#f2efe8) and a
  tinted black (#0e1726).
- No thin weights, no text on a gradient that crosses mid grey, no red on
  blue, no text under 54 px in a thin serif.

## Placement

Inside x 96..1824, y 54..1026 at least (9:16: clear of the apps, 14 % top,
25 % bottom, 6 % left, 12 % right; `ad.type` holds both); a repeated baseline
across shots. Text never covers a face or the focal point. Measure the line
before placing it: never guess a width.

## One text at a time

A viewer reads one thing. A second text waits for the first to have been
read, or replaces it. Nothing moves the words while they are read: no
drift, wobble, scale breathing or sweeping highlight through them.

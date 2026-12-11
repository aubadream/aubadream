# Composition: where things go

Decide the order the eye reads in, then place pixels to force that order.

## One focal point per shot

Write "first the eye sees A, then B, then C". At most three levels. The eye
goes first to what moves, then to the strongest light-dark contrast, a face
or eyes, the largest shape, the most saturated colour. Give A at least two
of these and give none to anything else. If two things compete, one gets
smaller, dimmer or stops moving.

## Hierarchy by ratio, not nuance

- Size steps of at least 1.5 times (headline 160, sentence 64, label 40).
  A 10 % difference reads as a mistake.
- One bold thing; its support is plain.
- Group what belongs together: gap inside a group at most half the gap
  between groups. Spacing scale in px: 8, 16, 24, 40, 64, 104, 168.

## Frame regions (1920 x 1080)

| Region | Pixels | For |
|---|---|---|
| action safe (3.5 % inset) | x 67..1853, y 38..1042 | every essential action |
| graphics (title) safe (5 % inset) | x 96..1824, y 54..1026 | all text, logos, labels |
| comfortable margin (design default) | x 160..1760, y 110..970 | where a layout should live |
| thirds | x 640, 1280; y 360, 720 | subjects, horizons, eyes |
| centre | 960, 540 | a single statement, symmetry |

Safe areas: EBU R 95, tech.ebu.ch/publications/r095. Only grounds,
textures and things deliberately leaving the frame cross the margins.

## Grid

12 columns inside x 96..1824 with 24 px gutters: a column is 122 px, a step
146 px. Column k (0 to 11) starts at `96 + 146 * k`; a span of s columns is
`146 * s - 24` wide. Common layouts: 6 + 6 (split), 5 + 7 (text and image),
8 centred (statement). Align to one left edge and keep it across shots: the
eye should not hunt after a cut.

## Placement

- **Rule of thirds** for a subject in a scene: on a third, looking or
  moving **into** the larger space (lead room).
- **Dead centre** for a claim, a logo, a symmetrical or iconic moment.
  Centre is a choice for one or two shots, not the layout of all of them.
- **Optical centre**: a block centred mathematically looks low; raise it
  by 2 to 4 % of the height (20 to 40 px).
- **Horizon** on a third (low horizon = sky, awe; high = ground, detail),
  never through the middle by default, never through a head or a word.
- **Eyes** of a close-up near y 360 to 430, headroom small.
- **Tangents** are errors: shapes either overlap clearly or have air (24
  px or more). No edge kissing an edge, no line ending on a corner.
- **Attached pieces sit centred in their housing**: a bulb under a shade, a
  dial in its bezel, a label on its button. Measure both centres.

## Negative space

Empty area is what makes the subject loud. A title card keeps at least half
the frame empty; a dense layout still has one calm quarter. Do not fill a
corner because it is empty: no stray particles, badges or filler lines.

## Balance and flow

- A big dim shape balances a small bright one on the other side.
- Diagonals and pointing shapes aim at the focal point, never out of frame.
- Across a cut, put the next focal point within about a quarter frame of
  where the eye was, unless the jump is the effect ([editing.md](editing.md)).

## Layouts that work

| Intent | Layout |
|---|---|
| a claim | words centred or on the left edge, one accent shape, 60 % empty |
| a product or object | object on the right third, 2 lines of text left, aligned |
| a comparison | two equal halves, same scale, same baseline |
| a number | the number huge (250 to 400 px), its unit and one label small |
| a list | one item per beat, same left edge, earlier items dim to 40 % |
| a place | foreground frame at an edge, subject mid-ground, calm sky |

## Check

Overlay the margins and thirds on a still and run the squint test
([checks.md](checks.md)): in the blurred small image the focal point must
still be the first thing seen.

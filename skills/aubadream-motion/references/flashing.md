# Flashing: a safety limit, not a style choice

Flashing can trigger seizures in people with photosensitive epilepsy.

## The limit (WCAG 2.2, success criterion 2.3.1)

Nothing flashes more than **three times in any one second** (24 frames),
unless it stays under the size and luminance thresholds. A flash is a pair
of opposing changes in relative luminance of 10 % or more where the darker
state is below 0.80; saturated red flashes have their own stricter test.
Sources: w3.org/TR/wcag22 (2.3.1);
w3.org/WAI/WCAG22/Understanding/three-flashes-or-below-threshold.
Broadcasters apply ITU-R BT.1702: content for television needs their
analyser; ask the user.

Do not lean on the area exception. Keep every sequence at 3 or fewer.

## What the kit's effects cost (measured on a dark frame)

| Effect | Flashes | Rule |
|---|---|---|
| `impact(f, at)` (4 frames, inverting every frame) | 2 | **at most one per second**; two in a second is over the limit |
| `flash(f, at)` (3 frames) | 1 | at most one more beside an impact |
| a hard cut dark to light and back | 1 | montage of alternating values counts |
| strobing words on alternate frames | many | never |

So: at most one `impact()` in any 24 frames, and no more than 3 flashes
from all sources together. Hits on every beat (10 frames) must not be
full-frame luminance jumps: use a shake, a scale pop, a local ring
(`shockwave`), or a colour change of similar lightness.

## Also avoid

- full-frame red against black or white, alternating;
- high-contrast stripes or checkers that scroll or flicker over much of
  the frame;
- a montage swapping a black and a white ground often: a swap every 4
  frames already reaches the limit; keep 8 or more between swaps.

## Softer hits

```python
# in frame(f): a hit without a strobe
im = add(im, shockwave(f, 10, 960, 540))
return ad.finish(im, f, **flash(f, 10, frames=3, k=0.35, color="#ffd9a0"))
```

## Check every film that has hits

Run the flash screen of [checks.md](checks.md) on the whole film and report
its number. It is a screening aid, not a certified test; if the film will
be broadcast or the user needs compliance, say it still needs a dedicated
analyser. If a user asks for more strobing than the limit, tell them the
risk and do not deliver it silently.

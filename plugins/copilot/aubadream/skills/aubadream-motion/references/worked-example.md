# Worked example: a one bar kinetic title

Brief: open a film with "MAKE IT LAND"; the viewer reads it and feels it
arrive.

## Beat sheet

```text
title, 1 bar (40 frames): three words, the camera holds
  0    first letters already rising (frame 0 is not empty)      [whoosh]
  0-12 letters rise 90 px, one every 0.75 f, 7 f each, snap
  4-14 an accent rule grows from the left edge of the line
  14   landed                                                   [title_land]
  14-40 still read (26 f); a soft light drifts behind, 2 px a frame
  cut on 40
```

Choices: palette "night signal"; Segoe UI Variable Display bold 170 px,
tracking 0.04; title centred (one statement) with its baseline at 580;
text spans about x 337 to 1583, inside title safe.

## Files

At the film's root: `lettering.py` ([text-drawing.md](text-drawing.md)),
`tween.py` ([easing.md](easing.md)), an empty `shots/__init__.py`, and:

```python
# film.py
import aubadream as ad

FILM = ad.film("title")
```

```python
# shots/title.py
"""title, 1 bar: 0-14 letters rise in, 4-14 the rule draws, 14-40 read still."""

import numpy as np

import aubadream as ad
from aubadream.comp import glow, over
from aubadream.paint import gradient, layer_of

from lettering import glyph, layout
from tween import tween

TITLE, SIZE, TRACK, BASE = "MAKE IT LAND", 170, 0.04, 580
PAPER, ACCENT = "#f2efe8", "#ffb454"


class Shot:
    n = ad.BAR
    EVENTS: list[ad.Event] = [(0, "whoosh", {}), (14, "title_land", {})]

    def setup(self) -> None:
        self.bg = ad.cache("title-bg", lambda: gradient([(0, "#0e1726"), (1, "#1d2b45")]))
        pens, width = layout(TITLE, SIZE, TRACK)
        self.left, pad = (ad.W - width) / 2, SIZE // 4
        self.glyphs = []
        for ch, x in pens:
            if ch != " ":
                plate = ad.cache(f"title-{ch}-{SIZE}-{PAPER}", lambda ch=ch: glyph(ch, SIZE, PAPER))
                self.glyphs.append((plate, self.left + x - pad, BASE - SIZE))
        self.rule = ad.cache("title-rule", lambda: layer_of(ACCENT, np.ones((12, int(width)), np.float32)))

    def frame(self, f: int) -> ad.Screen:
        im = over(self.bg)
        im = glow(im, 1500 - 2 * f, 240, 520, "#3a5578", k=0.55)
        if f > 4:
            grow = tween(f, 4, 14, 0.0, 1.0)
            im.layer(self.rule.pose(self.left, BASE + 70, sx=grow, pivot=(0.0, 0.0)))
        for k, (plate, x, y) in enumerate(self.glyphs):
            t = f - 0.75 * k + 2  # + 2: frame 0 already shows the first letters
            alpha = tween(t, 0, 4, 0.0, 1.0)
            if alpha > 0:
                im.layer(plate.at(x, y + tween(t, 0, 7, 90.0, 0.0)), k=alpha)
        return ad.finish(im, f, vig=0.25, grain=0.012)
```

## Look, then judge from the pixels

```bash
python -m aubadream info
python -m aubadream look title:0,2,4,6,8,10,12,14,20,30,39 --width 480
python -m aubadream still title 30
python guides.py .aubadream/still/title-0030.png
python contrast.py "#f2efe8" "#1d2b45"
python flashes.py title
```

What the sheet should show: frame 0 already holds "MAK" rising; letters
arrive left to right; by frame 12 all are on the baseline; the rule reaches
full width at 14; frames 14 to 39 are identical except the light. The
contrast prints 12.3. If a sheet shows something else, fix that first.

## Next shot

Do not repeat this entrance. Answer the title with a different action (a
hard cut to the thing itself, the rule becoming a chart's baseline: a match
cut), and keep the palette, the face and the left edge.

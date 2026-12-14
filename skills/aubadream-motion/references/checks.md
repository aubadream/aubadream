# Measured checks

Run in the film's folder, in its venv. `check` measures the whole film;
the snippets below are files to put at the film's root (`opencv` and `numpy`
come with the aubadream package).

## Flashes, dead stretches, margins: `check`

```bash
python -m aubadream check                  # every shot
python -m aubadream check title            # one
python -m aubadream check --format 9x16    # the vertical film
```

It draws every frame and reports, with exit 1, flashes (over 3 a second,
plain or saturated red, over a region that turns together on one frame:
[flashing.md](flashing.md)), dead stretches (nothing changes for over 2 s:
`holds` where meant, which excuse only the frames they cover: what is left of
the stretch must be 2 s or under), the cheap way (a flash to white, even one
only 80 % white if it comes up fast, a fade, dark pictures included, a
dissolve, the `Fade` and `CrossZoom` transitions and any plain mix included,
a film ending on a bare card: words over a still ground, a vignette or a
gradient being ground; an animated ending is not a card: `meant` where asked
for), in 9:16 a window that moves inside a scene (`tall` off a cut, a `view`
that pans; a push in is fine), a kept box out of the safe zone (`keep`),
slates and 3D faults. `master` refuses them all, and screens the picture an
ending script adds the same way. Text through `ad.type` is refused when it
leaves the safe zone. What it cannot see: whether a change is an event, or a
subject you did not list in `keep`. `still --zones` shades what a phone's app
covers. (No such command: the package is older; say the checks were not run.)

## Thirds, grey, squint

```python
# guides.py  (python guides.py .aubadream/still/title-0030.png)
import sys

import cv2

path = sys.argv[1]
im = cv2.imread(path)
grey = cv2.cvtColor(im, cv2.COLOR_BGR2GRAY)
cv2.imwrite(path + ".grey.png", grey)
cv2.imwrite(path + ".squint.png", cv2.resize(cv2.GaussianBlur(grey, (0, 0), 14), (480, 270)))
for x in (640, 1280):
    cv2.line(im, (x, 0), (x, 1080), (128, 128, 128), 1)
for y in (360, 720):
    cv2.line(im, (0, y), (1920, y), (128, 128, 128), 1)
cv2.imwrite(path + ".thirds.png", im)
```

Open all three. Grey: subject and text still separate. Squint: the focal
point is still found first. Thirds: [composition.md](composition.md).

## Contrast

```python
# contrast.py  (python contrast.py "#f2efe8" "#0e1726")
import sys


def lum(h):
    total = 0.0
    for i, weight in zip((1, 3, 5), (0.2126, 0.7152, 0.0722)):
        c = int(h[i:i + 2], 16) / 255
        total += weight * (c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4)
    return total


hi, lo = sorted((lum(sys.argv[1]), lum(sys.argv[2])), reverse=True)
print(round((hi + 0.05) / (lo + 0.05), 2))
```

Formula: w3.org/TR/wcag22, "relative luminance". For text over a picture,
read the pixels around the letters on the finished still and use those.

# Measured checks

Run in the film's folder, in its venv. Each snippet is a file to put at the
film's root. `opencv` and `numpy` come with the aubadream package.

## Margins, thirds, grey, squint

```python
# guides.py  (python guides.py .aubadream/still/title-0030.png)
import sys

import cv2

path = sys.argv[1]
im = cv2.imread(path)
grey = cv2.cvtColor(im, cv2.COLOR_BGR2GRAY)
cv2.imwrite(path + ".grey.png", grey)
cv2.imwrite(path + ".squint.png", cv2.resize(cv2.GaussianBlur(grey, (0, 0), 14), (480, 270)))
for (mx, my), color in (((67, 38), (0, 200, 255)), ((96, 54), (0, 255, 0))):
    cv2.rectangle(im, (mx, my), (1920 - mx, 1080 - my), color, 2)
for x in (640, 1280):
    cv2.line(im, (x, 0), (x, 1080), (128, 128, 128), 1)
for y in (360, 720):
    cv2.line(im, (0, y), (1920, y), (128, 128, 128), 1)
cv2.imwrite(path + ".guides.png", im)
```

Open all three. Grey: subject and text still separate. Squint: the focal
point is still found first. Guides: text inside the green box.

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

## Dead stretches

```python
# stillness.py  (python stillness.py [shot ...])
import sys

import cv2
import numpy as np

import aubadream as ad
from aubadream.film import current


def small(name, f):
    return cv2.resize(ad.frame(name, f), (192, 108), interpolation=cv2.INTER_AREA).astype(int)


film = current()
for name in sys.argv[1:] or film.names:
    n = film.length(name)
    marks = sorted(set(range(0, n, 2 * film.score.beat)) | {n - 1})
    for a, b in zip(marks, marks[1:]):
        moved = np.abs(small(name, b) - small(name, a)).max(axis=2) > 12
        flag = "  <- nothing new?" if moved.mean() < 0.005 else ""
        print(f"{name} {a}->{b}: {100 * moved.mean():5.1f} % changed{flag}")
```

A flag is fine for a planned read hold or a breath; two flags in a row are
not. It cannot see whether a change is an event: you do.

## Flash screen

```python
# flashes.py  (python flashes.py [shot ...])
import sys

import cv2
import numpy as np

import aubadream as ad
from aubadream.film import current


def luminance(rgb8):
    c = cv2.resize(rgb8, (64, 36), interpolation=cv2.INTER_AREA) / 255.0
    lin = np.where(c <= 0.04045, c / 12.92, ((c + 0.055) / 1.055) ** 2.4)
    return lin @ np.array([0.2126, 0.7152, 0.0722])


film = current()
names = sys.argv[1:] or list(film.names)
frames = [luminance(ad.frame(n, f)) for n in names for f in range(film.length(n))]
ref, way = frames[0].copy(), np.zeros(frames[0].shape, int)
turns = np.zeros((len(frames), 36, 64), int)
for i, cur in enumerate(frames[1:], 1):
    dark = np.minimum(cur, ref) < 0.8
    up = (cur - ref >= 0.1) & dark & (way != 1)
    down = (ref - cur >= 0.1) & dark & (way != -1)
    turns[i] = up | down
    way[up], way[down] = 1, -1
    ref = np.where(up | down, cur, ref)
    ref = np.where(way == 1, np.maximum(ref, cur), ref)
    ref = np.where(way == -1, np.minimum(ref, cur), ref)
counts = [int(np.percentile(turns[i:i + film.score.fps].sum(axis=0) // 2, 97)) for i in range(len(frames))]
worst = max(counts)
print(f"worst second starts at frame {counts.index(worst)}: {worst} flashes (limit 3)")
```

It counts luminance flashes reached by at least 3 % of the picture; it does
not test red flashes or patterns ([flashing.md](flashing.md)). Each frame
is drawn once: on a long film, check the shots with hits first.

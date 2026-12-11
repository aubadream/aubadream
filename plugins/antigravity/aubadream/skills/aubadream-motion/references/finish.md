# Texture and finish: `ad.finish`

Finish ties layers into one picture. It is the last call of `frame(f)`,
once: `return ad.finish(im, f, ...)`. Full signature:
`python -m pydoc aubadream.finish`; grading: [color.md](color.md).

| Setting | Does | Default to start | Too much |
|---|---|---|---|
| `vig` | darkened corners | 0.15 to 0.25 | over 0.4: a peephole |
| `grain` | moving noise, hides banding | 0.01 to 0.02 | over 0.04: dirt; files grow a lot |
| `bloom`, `threshold` | light bleeding from bright areas | 0 (0.2 to 0.4 only with real lights), threshold 0.7 | everything glows, text blurs |
| `paper` | colour under transparent pixels | the ground colour | |
| `lift`, `gain`, `gamma` | grade | neutral | crushed or milky |
| `flash`, `flash_color` | mix the frame toward a colour | for hits and dips | see [flashing.md](flashing.md) |
| `impact`, `invert` | two-tone hit frames | `**impact(f, at)` | see [flashing.md](flashing.md) |

Flat design (UI, editorial, poster): `vig=0`, `bloom=0`, grain 0 to 0.01.
Pale grounds: no vignette, it reads as dirt. Dark gradients: keep a little
grain against banding.

## Three finishes

```python
# finishes.py
CLEAN = dict()
CINEMA = dict(vig=0.25, grain=0.015, bloom=0.25, gain=(1.0, 0.96, 0.9), lift=(0.02, 0.03, 0.06))
PRINT = dict(grain=0.03, lift=(0.08, 0.06, 0.05), gain=(0.95, 0.93, 0.90))
```

## Texture made in setup()

Painted once, cached, laid as a plate (`aubadream.paint`; see
aubadream-creator `references/kit-setup.md`):

- `trame(tone, cell=7)`: screentone dots for print and manga.
- `hatch(tone, spacing=6)`: ink shading.
- `wash(mask, colour)`: watercolour fills.
- `aubadream.noise.fbm(...)`: paper tooth, mottling. Multiply it faintly:
  `multiply(im, self.paper)`.
- `rim`, `shadow`: edge light and cast shadow baked into a drawing.

Boil: for a hand-drawn feel, paint 3 variants of a drawing with different
seeds and pick `self.takes[(f // 3) % 3]`. Keep text off the boil.

## Banding, softness, size

- A long dark gradient bands after encoding: add grain 0.01 or a faint
  noise to the painting.
- Plates scaled up beyond their painted size go soft: paint at the largest
  size shown.
- `Shot.finish = dict(bloom=..., vig=..., grain=..., threshold=...,
  gamma=...)` applies those five without calling `ad.finish`; use one way,
  not both.

## Look at it

Judge texture on a full size `still` (a contact sheet hides grain and
shows banding badly), then on the preview video.

# The 2D camera and the 9:16: `ad.View`

A shot draws on the **stage** (`ad.W` x `ad.H`, the 16:9 picture). A **View**
says which part of it the frame shows: `ad.View(cx, cy, width)` in stage
pixels, the height following the frame. Never write your own window class,
scale coordinates by hand or set an environment variable for a vertical cut.

```python
class Shot:
    n = 2 * ad.BAR
    tall = {0: ad.View(760, 540, 810), 40: ad.View(1300, 560, 900)}   # 9:16

    def view(self, f: int) -> ad.View:   # the film's own camera, any format
        return ad.path(f, [(24, ad.View(960, 540, 1920)), (72, ad.View(1200, 500, 1000))])
```

| Attribute | What |
|---|---|
| `tall` | the 9:16 window: a `View`, or `{0: View, frame: View}` with one per cut. **It cannot move**: that is the rule (a phone is not watchable when the window pans). A new window only where the 16:9 picture cuts: `check --format 9x16` faults the others. Picked in the 16:9 picture, after `view`. Without it, the middle of the picture, its height filling the phone, and `master` names the shot |
| `view` | the film's own 2D camera, in every format: a `View` or `view(self, f)`. Move it for a reason only (`aubadream-motion`, `references/camera.md`), with `ad.path` (eased, settles) or `a.toward(b, t)`. In 9:16 it is the window that moves: a pan (its centre travelling over 8 % of the window's width in a second) is a `check --format 9x16` fault unless the shot's `meant = [(first, end)]` covers it; a push in or out (the width alone) is fine |

Nothing else changes in `frame(f)`: plates, shaders (`p` stays in stage
pixels), `World`, `Camera.px`, `sdf` and soft bodies are seen through it.

## Past the 16:9 picture

A window 810 wide is 1440 tall: it sees above and below the stage. What is
not painted there is black.

- Full-window shader layers and `World` geometry already cover it.
- A painted ground: `self.sky = ad.ground("sky", paint)`, where
  `paint(box)` gets `(x, y, w, h)` of everything the shot's windows see and
  returns a layer of that size: `c = Cel(box)` (`aubadream.ink`), draw in
  stage coordinates, `c.layer()`. Then `im.layer(self.sky)`, or
  `World.backdrop(self.sky)`. `ad.cover()` gives the same box.
- A plate laid bare covers the stage only; a plate painted from
  `gradient` is the stage's size.
- A plate keeps the pixels `setup()` painted: a window narrower than 1080
  enlarges it. Paint a close subject larger and lay it with
  `.at(x, y, 0.5)`.

## Words and the frame: the HUD

`ad.type` draws on the frame, not the stage: no window moves a title or a
caption. So `at=` is in frame pixels: give both,
`at=ad.pick((960, 150), (540, 420))` (`ad.TALL`, `ad.FRAME_W`,
`ad.FRAME_H`). Anything else that must stay put: `with ad.hud():` (frame
pixels inside). A sign, a screen or a label standing in the world:
`ad.type.text(..., hud=False)`, in stage pixels.

In a 9:16 frame nothing is read or recognised under what the app draws:
14 % at the top, 25 % at the bottom, 6 % left, 12 % right. `--zones` shades it.

## Commands

```sh
python -m aubadream look --format 9x16 --zones          # judge every window
python -m aubadream still g3 60 --format 9x16           # a 9:16 cover
python -m aubadream still g3 60 --window 760,540,810    # try a framing, or a thumbnail close-up
#   (a windowed still has cache entries of its own: it never changes what the film or the master draws)
python -m aubadream still g3 60 --no-hud                # without the words
python -m aubadream master --format 9x16 --audio mix.wav
```

`--format 9x16` (`still`, `look`, `render`, `master`, `info`) renders
1080 x 1920 from a 1920 x 1080 film: the same shots, the same mix, its own
parts, `out/<film>-vertical.mp4`. A film written upright
(`width=1080, height=1920`) needs none of this.

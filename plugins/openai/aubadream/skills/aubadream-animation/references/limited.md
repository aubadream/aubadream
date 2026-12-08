# Limited animation and anime conventions

Limited animation is not lazy animation: few drawings, each strong, placed
on exact frames, with contrast between stillness and bursts. Japanese TV
animation works mostly on threes (8 drawings a second), American limited on
twos; fast action goes to twos or ones; background and camera moves stay
smooth on ones (strobofactory.net "anime on threes"; ja.wikipedia
"limited animation"). A mix of rates is the style.

## The toolbox

| Device | How |
|---|---|
| strong holds | one great pose held 12-40 f, only hair, eyes or light moving |
| burst | the next pose in 2-4 f, on ones, with a smear or lines |
| tame, tsume | gather slowly (many close drawings), release suddenly (few far ones) |
| mouth flap | 3 mouths (closed, mid, open) on threes, body still ([Sakuga wiki "Serifu"](https://sakuga.fandom.com/wiki/Serifu)) |
| layered holds | body one cel, mouth, eyes, hair on their own timing |
| impact and cut | 1-3 impact frames, cut to the result |
| focus lines, background streaks | the background becomes the speed |
| symbols | a sweat drop, a vein mark, sparkles: appear in 2-4 f, hold |
| pan on a still | to reveal or follow, eased, then settled (aubadream-motion, camera.md) |

Even in a hold, something lives: a blink, a hair tip, a breath, drifting
light. A hold beyond a bar with nothing moving is dead.

## Mouth flap

```python
MOUTHS = ("m", "e", "a")                                     # closed, mid, open
OPEN = [0, 1, 2, 2, 1, 0, 1, 2, 1, 0, 0, 2, 1, 0]            # one entry per 3 frames of the line
g = ad.ons(f, 3)
k = (g - AT) // 3
pose = pose.swapped({"mouth": MOUTHS[OPEN[k]] if 0 <= k < len(OPEN) else "rest"})
```

Drive the entries from the voice's syllables (vowel: 2, then 1; m b p: 0;
pause: 0) or from the take's `lipAp` ([lip-sync.md](lip-sync.md)). Mix the
closed mouth in often, or it flaps like a puppet.

## Exposure sheets of cels

For drawn changes (a hand opening, hair in wind), paint a few cels in
`setup()` and pick by hand:

```python
self.cels = [ad.cache(f"flag{i}", lambda i=i: paint_flag(i)) for i in range(4)]
im.layer(self.cels[(ad.ons(f, 3) // 3) % 4].at(600, 200))
```

(`paint_flag(i)` is your setup painter, in `aubadream.ink` and `paint`.) A
3-4 drawing loop suits wind, water, flame; vary its order or its holds so
it does not tick.

## Cheap, honest tricks

- Repeat the same cycle at another speed or mirrored for crowds, each
  with its own phase.
- Slide a held drawing along an arc with a small turn for a leap; cut to
  the landing drawing.
- Off-screen action: shake, dust, the reaction of the watcher.

## What anime is not

Not a still image under a drift. Not every frame the same ease. Each cut
or pose change lands on the beat; the timing is the performance.

## Smoothness is a choice

A 3D-like glide on ones everywhere looks like software. Choose per
element: character acting on twos or threes, effects on twos, travel and
particles on ones.

# Choreography: many things moving

Order is meaning. What moves first is read as the cause; what moves
together is read as one thing.

## The rules

1. **One lead at a time.** The most important element moves first or
   largest; the others follow with less travel.
2. **Stagger, never simultaneous, never slow.** Letters 0.75 to 1 frame
   apart, words 2 to 4, lines or cards 3 to 8, list points 10 to 20
   (aubadream-creator, `references/timing.md`). The whole cascade
   (stagger x (count - 1) + one move) fits the entry.
3. **Overlap**: the next thing starts when the previous is 60 to 80 % done,
   not after it stopped.
4. **A common direction and origin**: elements of one group enter from the
   same side or the same point. Opposite directions mean opposition.
5. **Exits before entries**, shorter (4 to 8 frames), and in the direction
   the story goes (left to right is forward for a left-to-right reader).
6. **Follow-through of layouts**: when a block moves or resizes, its
   children arrive 1 to 3 frames after it, and a small element (a dot, a
   rule) last. Neighbours make room during the move, not after.
7. **Anticipation, action, settle** for anything that should feel strong.
8. **Never the same entrance three times in a film.** The second time is
   different or faster.

Principles named by Disney animators (anticipation, overlapping action and
follow-through, slow in and out, squash and stretch at constant volume,
staging: en.wikipedia.org/wiki/12_Basic_principles_of_animation) apply to
rectangles as much as to characters.

## Staggered cards

`self.card` is a plate made in `setup()`. In both snippets `tween` is
`ad.tween`, `spring` is `ad.spring`, the other eases come from
`aubadream.keys`.

```python
# in frame(f): three cards, 3 frames apart, each passing and settling
for i in range(3):
    y = tween(f, 3 * i, 3 * i + 12, 1100.0, 420.0, overshoot)
    im.layer(self.card.at(150 + i * 540, y))
```

## Anticipation, drop, squash, ring

```python
# in frame(f): up 5 f, drop 5 f accelerating, land on frame 20, squash
y = 200.0
y += tween(f, 10, 15, 0.0, -50.0, ease_out) + tween(f, 15, 20, 0.0, 240.0, ease_in)
sy = 1.0 if f < 20 else tween(f, 20, 30, 0.7, 1.0, spring(0.45, 2.0))
dx, dy = shake(f, 20, amp=14, decay=3) if f < 28 else (0.0, 0.0)
im.layer(self.tag.pose(960 + dx, y + 75 + dy, sx=1 / sy, sy=sy, pivot=(0.5, 1.0)))
```

`shake` is from `aubadream.kit`; applied to the object, the camera stays
still. `pose` with `pivot=(0.5, 1.0)` squashes on the contact point;
`sx = 1 / sy` keeps the area. Squash rigid UI or type by 10 % at most.

## Densities

| Feel | Moving at once | New thing every |
|---|---|---|
| calm, premium | 1 | 2 beats to a bar |
| explainer | 1 to 3 | 1 to 2 beats |
| hype | a group, one lead | a beat or less, then a hold |

More than about 7 unrelated movers is noise: move them as one group, or
make them texture (smaller, lower contrast).

## Holds

After a landing, let it be still 8 frames or more before the next lead
moves; the background may keep a slow life. A hold longer than a bar needs
an event.

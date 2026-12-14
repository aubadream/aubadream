# Taste: time

Compared with motion pieces people admire, what a model without taste
gets wrong has one name: **time**. One to two seconds at most: the picture changes, for
good, at least every one to two seconds, the whole film long. A model
makes slow, pretty, empty shots; that is the failure, however good each
frame looks.

## The limit: one idea and one feeling at a time

Time never means more things at once, or more to take in. A shot says
**one idea** and makes the viewer feel **one feeling**, and every event in
it serves those two. Give it **air**: after a change that matters, let it
land, alive (a look, a breath, the light), before the next. Told by
characters and images, not by stacked facts and captions. A film of 3 min
49 with narration, captions and a new fact every few seconds kept every
rule below and was remade whole: too much information, not enough to see
or feel. When density and clarity pull apart, cut ideas, not life.

## What was measured

- **The film that failed** (35 s): five shots of 4 to 5 bars (6.7 to
  8.3 s), one event each (a drop, a price, a pump, a word, a footprint).
  57 % of its frames barely differ from the one before; 4.4 s at a time
  look the same as a second earlier; it opens on 1 s of fade from black
  and 7 s of a salt flat waiting for one drop; keys ease over 50 to 110
  frames; a word is brushed stroke by stroke over 3 s; each idea fades out.
- **The piece that works**: a number that rolls every second over a held
  landscape; a domino falling every second while
  the camera pulls back from a desk to a city, the scale rising from 1 cm
  to 22 m. Even its holds have something ticking.

## What the craft says

- Cinema's average shot fell from about 10 s in the 1930s to under 4 s
  after 2000, and shorter shots carry more motion (Cutting et al.,
  *Quicker, faster, darker*, i-Perception, 2011). Action cuts near 2 s.
- Animated explainers that hold millions of viewers bring a new visual
  every 1 to 2 s: when the idea advances, the image advances.
- Animators: a pose that stops dead kills the scene; a hold is a *moving
  hold*, and lasts 2 to 3 s at most before it dies (Richard Williams,
  *The Animator's Survival Kit*; Priebe, *The Advanced Art of Stop-Motion
  Animation*). A hold shorter
  than 6 frames reads as a glitch.
- Reading: on-screen text stays at least 20 frames, at no more than 17 to
  20 characters a second (Netflix's timed-text guide) and 3 words a second.

## The objectives

The score's units: a beat is 10 frames (0.42 s), a bar 40 (1.67 s).

1. **An event every bar, at least, one at a time.** An event is a change a
   viewer would name: something enters by a gesture, leaves or turns into
   something else; a number changes; a cut to a new framing; a blow that
   moves what it hits. A flash, a pop, a fade or a swap is none of them. A
   pulsing glow, grain, particles, a 2 % drift are not
   events. An event is not a new idea: it moves the shot's one idea on.
2. **Never two bars in a row without an event.** One empty bar is a
   pause; two are a dead stretch: fix it.
3. **Shots of 1 or 2 bars** (1.7 to 3.3 s). 3 or 4 bars only for one
   continuous move that lands an event every bar (the dominos). A shot
   never has fewer events than bars.
4. **A move lasts 6 to 16 frames** (an entry, an exit, a word landing, a
   turn), a bar for a big one. A key spread over two bars or more
   (`ad.kf(f, [(20, a), (112, b)])`) is a slow fade, not animation:
   split it into fast moves with short holds between.
5. **The first second hooks.** Frame 0 shows the subject; something moves
   before frame 12. No fade from black longer than 8 frames, no fade to
   black between ideas: cut, or carry one object across the change.
6. **Holds are punctuation.** At most one bar (two for the climax), always
   alive (a counter ticks, hair settles, a light shifts), and earned:
   after fast beats, so the contrast lands; 8 to 18 frames of
   near stillness just before the payoff.
7. **Escalate, never repeat.** Within a section each event is bigger,
   nearer, faster or more numerous than the last. Never the same motion
   twice.
8. **The subject's rhythm is structure, not tempo.** "Every eight
   seconds" is a tick to mark (a hit, a counter), with four or more events
   between two ticks; the film's tempo stays one to two seconds.
9. **Text moves in** (6 to 14 frames: types on, slams, rolls), then
   holds still to be read (1 to 4 words: 36 to 60 frames on screen, at
   least 24 still); the image keeps moving under it, the words do not.
   Transitions and text have their own standard durations, in frames:
   [timing.md](timing.md). An event every bar never means filling a
   transition or a title to two bars.
10. **The camera moves for a reason** (relate two framings of one place,
    follow, reveal), eased, then settles; a new place is a cut or a
    transition. No drift to fake life: the events come from the scene (a
    gust, a gesture, a light). How, in the skill `aubadream-motion`:
    `references/camera.md`; and take the motion designer's way, never the
    cheap one (its `references/short-way.md`).

Speed is not chaos: one readable thing at a time, each event caused by
the one before, the eye led from one to the next.

## Plan it as a beat sheet

Before any code, write each shot's beat sheet in the plan: one line per
event, its frame on the beat, what changes, how big. Every bar has a line.

```text
b_price, 2 bars (80 frames)
  0   the bottle rises from below, overshoots, settles (10 f)
  20  a tag swings down on its string from the cap: "0,00 $"
  40  the price on the tag rolls 0,31 > 1,25 as the red line climbs
  60  a hand presses a "$" label on the glass; the bottle rocks
  70  hold, the line still rising; cut on 80
```

Count: events at least equal to bars, and ideas at most one a shot. A shot
that fails the first gets more events or fewer bars; one that fails the
second is cut in two or loses an idea, before it is written.

## Check it

- `python -m aubadream look <shot>:0-<n>:20` (a frame every two beats):
  every frame must differ from its neighbour in something you can name.
  Two neighbours that look the same are a dead half bar.
- Watch the preview at full speed and full size from its first frame: if
  you can count "one, two" with nothing new, it is too slow.
- Grep your keys: a span over 40 frames on anything but a camera move is
  suspect; over 80, wrong.

## The failures to recognise

| You wrote | Do instead |
|---|---|
| a landscape held 5+ s waiting for one small event | the event in the first bar, then three more |
| one idea per shot, drawn out over 4 to 5 bars | one idea per 1 to 2 bars, or several beats inside one idea |
| `smooth` over 50 to 110 frames | 6 to 16 frame moves, eased out, with holds between |
| a word written over 2 s or more | written in 6 to 14 frames, letters 0.75 to 1 frame apart, then read still |
| a transition or a title stretched to 2 bars | one bar: the change in 8 to 24 frames, the title still 24+ ([timing.md](timing.md)) |
| a fade to black after each idea | a cut on the beat, or a match on one object |
| a 1 s fade in from black | the subject on frame 0, moving by frame 12 |
| a fact, a caption and an effect every few seconds | one idea and one feeling a shot, shown, with air; fewer words |

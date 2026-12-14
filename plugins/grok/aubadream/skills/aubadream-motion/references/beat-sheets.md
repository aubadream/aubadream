# Beat sheets

The beat sheet is the director's script in frames. Write it before any
code, show it to the user when the brief is open, and keep it true while
you animate. It goes in each shot's docstring.

## Format

One line per event: frame (on a beat when it is a hit), what changes, the
curve and length, the sound's name for `EVENTS`.

```text
<shot>, <bars> bar(s) (<n> frames): <what the viewer looks at>
  0    <event>  (<ease>, <len> f)   [sound]
  10   <event>
  ...
  cut on <n>: <why, and what carries across>
```

## Counting rules

- Events at least equal to bars, one at a time.
- One idea and one feeling a shot, with air: a shot that says two things
  is two shots, or loses one (aubadream-creator, `taste.md`).
- Beats fall every 10 frames: 0, 10, 20, 30. Bar lines every 40.
- Hits on beats. Entries may start 2 to 3 frames early so they **land** on
  the beat.
- Text: write `entry 0-14, still 14-40` beside it. Still must be 24+.
- A change smaller than "a viewer would name it" (a drift, grain, a pulse)
  is not an event.

## Worked: a 10 second film (6 bars, 240 frames)

Brief: "a note app; viewer should remember: ideas do not wait". 16:9,
palette "night signal" ([palettes.md](palettes.md)).

```text
a_hook, 1 bar: one blinking cursor, huge, left third
  0    cursor already on; blinks off at 6, on at 10
  10   a word types on beside it, 1 frame a letter            [type]
  20   the word is struck out (rule grows, snap, 6 f)         [swipe]
  cut on 40: the cursor stays at the same pixel (match cut)
b_pile, 2 bars: sticky notes land around the cursor
  0    first note drops (ease_in, 8 f), squash 4 f            [thud]
  20   three more, 3 frames apart (overshoot, 10 f)           [thud x3]
  40   they multiply to twelve, faster                        [flurry]
  60   everything jams; near stillness 60-76
  cut on 80: on the beat, to a clean frame
c_turn, 1 bar: one tap gathers the pile
  0    all notes fly into one card (ease_in, 10 f)            [whoosh]
  10   card lands centre, settles (spring, 12 f)              [click]
  cut on 40
d_payoff, 1 bar: the claim
  0    "IDEAS DON'T WAIT" letters 0.75 f apart, entry 0-14    [title]
  14   still 14-40; a soft light drifts behind
  cut on 40
e_end, 1 bar: name and call, one block of 3 words
  0    mark, name and two words scale in from 0.9 (snap, 8 f) [stamp]
  10   an accent dot lands beside the mark (overshoot, 8 f)   [tick]
  18   still to the last frame (22 f of the block: 32 f read)
```

Count: 6 bars, 12 events, never two at once, one idea a shot. Longest move
12 frames. Each name in brackets is an event of the shot, given its sound in
the film's table (`aubadream-music`, spotting): date one event a hit and a
keystroke ("thud x3" is three).

## Skeleton: 30 seconds (18 bars)

```text
hook     bars 1-2    the strangest image of the film, first
problem  bars 3-5    three escalating instances, 1 bar each
turn     bar 6       one decisive gesture; a transition or a hard cut
build    bars 7-12   the answer in 3 moves of 2 bars, each bigger
breath   bar 13      near stillness; one tick
payoff   bars 14-16  the climax, the biggest events, still one at a time
end      bars 17-18  claim, then name; still
```

## Skeleton: 60 seconds (36 bars)

```text
hook      2     act 1  8   (place, want)     act 2  12  (pressure, 3 steps)
turn      2     (reversal: new ground colour, new rhythm)
climax    7     breath inside it: 1 bar before the biggest hit
resolve   2     end card 3
```

## Before coding, verify the sheet

- [ ] Sum of bars matches the asked length ([story.md](story.md)).
- [ ] No two bars in a row without an event.
- [ ] Every text has entry and still frames written, and fits.
- [ ] No transition over 24 frames without a written reason.
- [ ] Each cut says what carries the eye across ([editing.md](editing.md)).
- [ ] Neighbouring shots differ in size or ground.

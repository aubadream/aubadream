# Timing: transitions and on-screen text

The owner, 2026-12-04: the transitions Claude made were too slow, "cela
ne respecte pas les standards de l'audiovisuel"; its kinetic texts were
at the limit of correct, "mais pas tous, et pas pour les bonnes
raisons". The durations below are editing and motion design practice,
converted to the score's frames (24 fps: one frame is 42 ms, a beat 10
frames, a bar 40).

## What went wrong

Six transitions and eight kinetic texts, each 2 bars (80 frames, 3.3 s)
for one change or one word. Slats of a wipe shot in over 27 frames;
letters staggered 2.5 to 3 frames (100 to 125 ms, three times the norm);
waves, push-ins, a second burst and a re-decode added to fill two bars,
so the word moved while it was read. The reference clips moved for 0.3
to 0.9 s. The time rule ([taste.md](taste.md): an event every bar) is
about a film; it never means filling a shot to two bars. A transition
lasts what a transition lasts, a text what it takes to read: the length
comes from the content, then rounds to the bar.

## Transitions

| Transition | Seconds | Frames |
|---|---|---|
| cut | 0 | 0 |
| fast: whip pan, zoom, glitch, flash, quick match cut | 0.15 to 0.4 | 4 to 10 |
| designed: slats, fold, jigsaw, burst, wave, pull-out | 0.25 to 1 | 6 to 24 (the change itself) |
| cross dissolve | 0.5 to 1.5 | 12 to 36 |
| dip to black or white | 0.5 to 1.5, at most 2 | 12 to 36, at most 48 |

- **The cut is the norm.** A transition is a choice: fast ones for
  energy (music, short video, gaming, comedy); a dissolve for a slight
  shift in time or a quieter mood; a dip for the end of a sequence, a new
  place, a large ellipsis.
- **6 to 24 frames by default.** Over 24 needs a reason (a dissolve in a
  slow, emotional piece); over 36 is wrong except a dip that ends a
  sequence.
- **Land it on the beat with a sound** (a whoosh, a hit, a cut in the
  voice): a short transition synchronised hits harder than a long one.
- **A dissolve between two busy shots under 12 frames flickers**: cut
  instead, or give it 12 or more.
- **A transition as an animation is one bar** (40 frames): A on frame 0,
  already moving, at most 4 frames; the change in 8 to 24 frames; B
  lands and settles in 6 to 12; B readable to the end. Never two bars,
  never a second idea to fill the bar.

## Text on screen

Reading runs at 150 to 200 words a minute (2.5 to 3.3 words a second);
the time on screen adds the entry and the exit.

| Text | On screen | Frames |
|---|---|---|
| a title, keyword or callout (1 to 4 words) | 1.5 to 2.5 s; under 1.2 s the eye sees motion, not words | 36 to 60, never under 29 |
| a subtitle or short sentence (5 to 12 words) | 2.5 to 4.5 s | 60 to 108 |
| a block or a list (15 to 30 words) | 5 to 8 s, or split into steps | 120 to 192 |

- **Entry and exit: 250 to 600 ms each, 6 to 14 frames.** A plain fade
  or slide 5 to 7 frames; overshoot, rotation or blur need more, up to 14.
- **Stable reading: at least 1 to 1.5 s (24 to 36 frames) of still
  text.** No wave, push-in, wobble or re-decode on the words while they
  are read: that is parasitic motion. Life goes on behind them (the
  ground, particles, the backdrop's camera).
- **In bars:** 1 to 4 words fit one bar (entry at most 14 frames, then
  at least 24 still); 5 to 12 words, two bars.
- **The audience:** an explainer or a lesson adds 12 to 24 frames; a
  feed scrolled on a phone wants short text and short times.
- **Complexity costs time.** A slide can land in 5 to 7 frames; many
  pieces forming a word (particles, slips) need longer to read as they
  form, then a short hold once formed.

## Staggers

| Each | Between two | Frames at 24 fps |
|---|---|---|
| letter (type-on, bounce, letter fade) | 20 to 60 ms; 30 to 40 fluid; over 80 heavy | 0.5 to 1.5; 0.75 to 1 best; 2 is already heavy |
| word | 70 to 150 ms; 100 common | 2 to 4 (100 ms is 2.4) |
| line or block | 150 to 350 ms | 4 to 8 |
| bullet or key point | 400 to 800 ms, or on the voice or the music | 10 to 20 |

- **A letter stagger is under a frame or about one: keep it fractional.**
  Key each letter on its own time, `ad.kf(f - 0.8 * k, keys)`, never on
  `f - 3 * k`; neighbours then start in the same frame at different
  phases, which reads as fluid.
- **Fast music** (120 BPM and up; the score is 144) takes 50 to 80 ms a
  word (1 to 2 frames), with short text.
- **The whole cascade** is the stagger times the count less one, plus
  one unit's move: 7 letters at 0.8 frame and an 8-frame move land in
  13 frames. It must fit the entry (6 to 14 frames, 16 for a long word).

## Plan and check

- Write each phase with its standard beside it in the beat sheet:
  `0-12 entry (6-14), 12-40 still read (>= 24)`.
- A transition's `n` is 40; a title's is 40 unless the text is longer.
- Grep the keys: no key moves the text between the end of its entry and
  its exit; no stagger of 2 frames or more between letters.
- Watch the preview at full speed: read the text aloud once while it is
  still; if you finish early, the hold is too long, if you cannot, it is
  too short.

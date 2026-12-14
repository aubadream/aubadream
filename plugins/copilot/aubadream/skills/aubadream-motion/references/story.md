# Story shape: 6 to 60 seconds

A short film is one idea delivered through one change. Before any frame,
write: "At the end the viewer knows / feels / does ___." Everything that
does not serve that sentence is cut.

## The four parts

| Part | Job | Test |
|---|---|---|
| hook | a question the eye wants answered: a striking subject already moving, a surprise, a number, half of a gesture | frame 0 shows the subject; something moves before frame 12 |
| build | raise it: each event is caused by the one before and is bigger, nearer, faster or more numerous | no beat repeats the previous one's motion |
| payoff | the answer: the biggest change, set up by 8 to 18 frames of near stillness | it lands on a bar's first beat |
| end card | the one thing to remember: name, 1 to 4 words, at most one call to action | still, readable, 24+ frames; the ground may live |

For ads, Google's ABCD guidance asks to hook attention at once, show the
brand early and throughout, connect through people and one focused
message, and give one clear call to action
(support.google.com/google-ads/answer/14783551; its reference guide on
services.google.com says the first five seconds for the brand). Never
keep the name for the end card only.

## Lengths on the score

Default score: 144 BPM, a bar is 40 frames (1.67 s), a shot is whole bars.

| Asked | Frames | Bars | Score | hook / build / payoff / end |
|---|---|---|---|---|
| 6 s | 144 | 3 of 48 | `ad.Score(bpm=120, beat=12)` | 1 / (in the hook) / 1 / 1 |
| 10 s | 240 | 6 | default | 1 / 2 / 2 / 1 |
| 15 s | 360 | 9 | default | 1 / 5 / 2 / 1 |
| 30 s | 720 | 18 | default | 2 / 10 / 4 / 2 |
| 60 s | 1440 | 36 | default | 2 / 22 (two acts and a turn) / 9 / 3 |

6 s is not whole bars at 144 BPM (3.6), so change the score in `film.py`:

```python
# six/film.py
import aubadream as ad

SCORE = ad.Score(bpm=120, beat=12)  # still 24 fps; a bar is 48 frames
FILM = ad.film("hook", "payoff", "end", score=SCORE)
```

Shots of that film have `n = ad.BAR` (48 there). Standard durations for
moves and text stay the same in frames.

## Inside each length

- **6 s**: one image, one change, one name. No build, no sentence over 4
  words. If it needs explaining, it is not a 6 second idea.
- **10 s**: hook (what), two bars that make it matter, payoff, end card.
  At most 3 pieces of text.
- **15 s**: problem (2 to 3 bars), turn (1 bar), result (3 bars), payoff,
  end. At most 5 pieces of text.
- **30 s**: add one proof (a number, a demonstration) and one breath: a
  bar of near stillness at about two thirds, then the climax.
- **60 s**: three acts of rising pressure (about 25, 50, 25 %). Each act
  has its own ground colour or place so the viewer feels the chapters. A
  false ending or reversal near 60 % keeps the middle alive.

## Time inside the shape

- Something new every 1 to 2 seconds: at least one event a bar, one at a
  time (aubadream-creator, `references/taste.md`).
- One idea and one feeling a shot, with air: a new fact, caption and effect
  every few seconds is a slideshow, not a film.
- That is a rule about the **film**. It never stretches a transition or a
  title: those keep their standard length
  (aubadream-creator, `references/timing.md`) and the shot gets shorter.
- Holds are earned: after fast beats, never two bars in a row without a
  change.
- One reading task at a time: while words are read, nothing else asks to
  be read.

## Direct it like a director

For each shot answer in one line: what is the viewer looking at, what
changes, why do we cut here. A shot with no answer to the third is merged
with its neighbour. Vary shot size between neighbours (wide, close,
detail), never medium after medium after medium ([camera.md](camera.md)).

Write the plan next: [beat-sheets.md](beat-sheets.md).

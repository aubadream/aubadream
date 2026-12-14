# Verifying a film you cannot watch

You see stills, not time. So verify in passes, **opening and reading every
PNG** you write. A command that succeeded proves nothing about the
picture. Commands: aubadream-creator `references/look-render.md`; run them
in the film's folder.

## The passes

| Pass | Command | Ask of the picture |
|---|---|---|
| 0 load | `python -m aubadream info` | bars and total frames as planned? |
| 1 key frames | `python -m aubadream still <shot> <f>` for each shot's most important frame | composition, type, colour: right as a poster? |
| 2 tempo | `python -m aubadream look <shot>:0-<n>:20` | does each frame differ from its neighbour in a way you can name? |
| 3 moves | `look <shot>:0-16:2` around each entrance | spacing: big gaps then small (eased); no pop, no overlap, no clipping |
| 4 transitions and cuts | `look <shot>:<n-8>-<n>:2 <next>:0-8:2` | no hole, no edge, the eye knows where to go |
| 5 text holds | `look <shot>:14,24,34 --width 960` | words identical and still across the hold |
| 6 whole film | `python -m aubadream look` | one film: same palette, margins, grade |
| 7 measures | [checks.md](checks.md) | `check` (flashes, dead stretches, margins), grey, squint, contrast |

## How to read a still

Say out loud (in your notes), before judging: what do I see first, second,
third? what does the largest area hold? what is the smallest text? what
touches an edge? is anything cut off, doubled, floating, off centre in its
holder? Then compare with the beat sheet. If what you see differs from what
you meant, the picture is right and your intention is not in it.

## How to read a sheet as motion

- Positions across frames are the spacing chart: for a `snap` entry the
  jump between the first frames is the largest and shrinks. Equal gaps mean
  linear; fix it.
- Count events along the sheet; two equal neighbours = a dead half bar
  (unless it is a read hold or a planned breath).
- A frame in the middle of a transition should look designed too.
- Text: spot each word's first fully formed frame and last still frame;
  subtract: 24+.

## Thumbnails lie

At 480 px wide, tiny type, banding, soft plates, a hairline gap and a
wrong joint all vanish. Always finish with full size stills, and read text
at 100 %.

## What you cannot verify

Whether it **feels** fast, smooth, funny, moving; flicker and judder in
playback; sync with sound. Do not claim any of it. Render a preview
(`python -m aubadream render`), give the user the file, and say:

- what the film contains, shot by shot, with the sheet's path;
- what you measured and the numbers;
- what you could not judge, and one or two doubts to look at;
- a question, not a verdict. **Never call your own work good, polished or
  done well**: the user judges.

## The loop

Fix the worst problem, re-render the same sheet, open it, compare. Stop
when a pass finds nothing, not when you are tired of looking. Keep sheets
small (a few frames, `--width 480`) on shared machines, and delete
`.aubadream/` when the job is over if the user does not need it.

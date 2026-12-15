---
name: aubadream-animation
description: Use this skill when animating characters, creatures, objects or drawn effects frame by frame - walk, run, idle, jump, throw or turn; acting, gestures, eyes, blinks, lip sync; quadruped, bird or fish motion; hair and cloth follow-through, weight, squash and stretch; smears, impact frames, speed lines, dust, splash, fire, smoke; anime limited animation; or when a movement looks stiff, floaty, sliding, slow, broken or fake. Applies to Aubadream shots and rigs and to any 24 fps animation, even if the user only says "make her wave" or "the walk looks off". Teaches timing and spacing in frames, posing, recipes, and how to verify motion you cannot see. Load aubadream-creator too for the film folder and kit API. Not for motion design, typography, camera or editing (aubadream-motion), music or sound design (aubadream-music), or voice synthesis (aubadream-voice).
license: Proprietary. Free to use with Aubadream, see LICENSE at github.com/Aubadream/Aubadream
compatibility: Needs the aubadream Python package (Python 3.12+, OpenGL 3.3); lip sync needs aubadream-voice. Used with the aubadream-creator skill.
metadata:
  version: "1.5.0"
---

# Aubadream animation

You have never animated. Do not trust your instinct for movement: it
makes slow, even, symmetrical, rigid motion that a person sees as dead or
wrong in the first second. Follow the numbers here, then measure.

The clock: 24 fps, a beat 10 frames, a bar 40; `frame(f)` depends on `f`
alone. The film folder, the Shot contract and the kit's verbs are in the
**aubadream-creator** skill (`film.md`, `kit.md`, `kit-setup.md`,
`soft-body.md`, `rigs.md`): read them there.

## This file is only the door

SKILL.md names the concepts; the craft itself is in `references/`, and
reading it is **mandatory**, never optional. Before writing any code,
read every file marked **always** below, then every other file
whose case your task has. Never write from memory what a reference
teaches. In your plan, list the files you read, each with one rule you
took from it.

## Workflow

- [ ] 1. State the action in one sentence: who does what, why, ending how
- [ ] 2. Write the exposure sheet in the shot's docstring: every key pose and its frame, breakdowns, the ease into each key, what lags ([references/timing-spacing.md](references/timing-spacing.md), [references/posing.md](references/posing.md))
- [ ] 3. Block the key poses only; `still` each one at full size; fix the silhouettes
- [ ] 4. Add breakdowns and eases; then overlap, follow-through, blinks, breath ([references/secondary-weight.md](references/secondary-weight.md))
- [ ] 5. Verify by strips and numbers, not by hope ([references/verify.md](references/verify.md))
- [ ] 6. Read [references/failures.md](references/failures.md) against your shot; fix; verify again
- [ ] 7. Show the user the render and name its weakest points. Never call your own animation good: the user judges it

## Defaults

| Thing | Default |
|---|---|
| a move (gesture, turn of head, landing) | 6 to 16 frames; a big one at most 40 |
| anticipation | 4 to 8 frames, 10 to 20 % of the move, opposite way |
| overshoot and settle | pass by 8 to 12 %, 4 frames out, 4 to 8 back |
| a hold | 6 to 40 frames, always moving (breath, eyes, hair) |
| something new | every bar at least, every 1 to 2 beats when lively; something moves before frame 12 |
| drawings | on twos (`ad.ons(f, 2)`); ones for travel, fast action, falls, smears |
| ease between poses | `ad.smooth`; `ad.ease_out` into a stop; `ad.ease_in` into a hit or a fall |
| lag of loose parts | 2 to 4 frames per link |
| blink | 5 to 6 frames, every 3 to 5 s, uneven |
| camera | holds for the acting; a move needs a reason (aubadream-motion) |

Bold but whole: push poses far, and never let a drawing break. Amplitude
is not a number to reach: a limb off its joint, a swollen tunic or a blob
is a rejected shot. A being is one soft skin over muscles and bones
(creator's `soft-body.md`), no joint or seam showing; it acts by its
joints, never by warping.

## References: mandatory reading

| Read | When |
|---|---|
| [references/principles.md](references/principles.md) | **always.** before any first plan: the animator's principles in frames |
| [references/timing-spacing.md](references/timing-spacing.md) | **always.** choosing frames, eases, ones/twos/threes, overshoot, springs |
| [references/posing.md](references/posing.md) | **always.** drawing or choosing key poses and breakdowns |
| [references/character-design.md](references/character-design.md) | **always** when drawing a being: proportions, silhouette, one skin |
| [references/rig-acting.md](references/rig-acting.md) | keying an `ad.Rig`: per-segment eases, drag, anchors, arm paths |
| [references/walk-run.md](references/walk-run.md) | a walk, a run, an idle |
| [references/jump-throw-turn.md](references/jump-throw-turn.md) | a jump, a fall, a throw, a catch, a turn: one skin |
| [references/quadruped.md](references/quadruped.md) | a four-legged animal |
| [references/quadruped-skin.md](references/quadruped-skin.md) | an animal in one soft skin: a whole walking dog |
| [references/bird-fish.md](references/bird-fish.md) | wings, swimming, tails, tentacles |
| [references/acting.md](references/acting.md) | **always.** a face, eyes, hands, a reaction, a thought |
| [references/lip-sync.md](references/lip-sync.md) | a character speaks or sings |
| [references/secondary-weight.md](references/secondary-weight.md) | **always.** hair, cloth, props; heavy against light; gravity |
| [references/effects.md](references/effects.md) | hits, speed: smears, doubles, impact frames, speed lines, shake |
| [references/elements.md](references/elements.md) | dust, splash, water, fire, smoke |
| [references/strokes-blur.md](references/strokes-blur.md) | `ad.Strokes` lines and trails, `ad.Points` particles, the shutter's motion blur |
| [references/limited.md](references/limited.md) | anime or limited style, few drawings |
| [references/example-wave.md](references/example-wave.md) | your first acting shot: a complete sheet, one soft skin |
| [references/verify.md](references/verify.md) | **always.** checking motion: strips, pixel and joint tracks, feet |
| [references/failures.md](references/failures.md) | **always.** before showing anything |
| [references/rig-traps.md](references/rig-traps.md) | **always.** the traps that break a first run |

## Gotchas

- The kit's rig and key traps: [references/rig-traps.md](references/rig-traps.md).
- Left and right hands are mirrors; hind legs are not front legs; the near
  side covers the far side; a change of view is a cut, never a blend.
- The kit's mannequin and rig templates are jointed dolls: they teach
  timing, never a film's being. Proportions, silhouette, face and one skin
  first: [references/character-design.md](references/character-design.md).
- A raised arm on a big head hides behind it: send it out past the head's
  width, or lengthen it; check the silhouette at the extreme.
- Squash and stretch the whole body about its feet, never the head alone;
  neck, shoulders and hips overlap so no gap opens at an extreme.
- Dust stays low behind and beside the feet, growing and fading; a puff
  over the feet reads as two discs.
- Nothing of a being is cut by the frame (ears, tail tip, a raised paw)
  unless a close-up is chosen, painted at its own size.
- Human proportions are measured (`python -m aubadream.anatomy table`),
  never recalled. Trees as round blobs read as floating balls; clouds and
  gusts drift at believable speeds.

## Validation loop

1. `python -m aubadream still <shot> <f>` on each key; open each PNG.
2. `python -m aubadream look <shot>:0-<n>:4`, then `:0-<n>:1` around each
   fast action; compare neighbours: every difference is one you planned.
3. Run the pixel and joint-step measures; for feet,
   `python -m aubadream.anatomy motion` ([references/verify.md](references/verify.md)).
4. Anything off: fix the keys, go back to 1. Stop only when a round finds
   nothing; then render a preview and hand it to the user.

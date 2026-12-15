---
name: aubadream-motion
description: Use this skill when planning, directing, making or judging motion design or a short film - story shape and beat sheets for 6 to 60 seconds, composition and safe areas, on screen typography, colour palettes, easing and durations in frames, staggers, kinetic titles, shapes and reveals, animated charts, transitions, camera and editing grammar, depth, finish, flashing safety, and checking frames without watching video. Use it whenever someone asks for an intro, title card, explainer, promo, ad, countdown or motion graphic, or says a film looks flat, generic, slow, amateur or AI made, even if they never say motion design or Aubadream. For the CLI, library, film API and rendering use aubadream-creator; for characters and drawn animation aubadream-animation; for music and sound design aubadream-music; for speech and singing aubadream-voice. Not for web CSS animations or cutting existing footage.
license: Proprietary. Free to use with Aubadream, see LICENSE at github.com/Aubadream/Aubadream
compatibility: Films need Python 3.12+ with the aubadream package and OpenGL 3.3, set up as in aubadream-creator. Text recipes use fonts verified on Windows 11, with a fallback for other systems.
metadata:
  version: "1.6.0"
---

# Aubadream motion: design and direction

Assume you were never taught the codes a motion designer takes for
granted. They are written here with numbers. Take each default unless the
brief says otherwise, and say when you leave one.

The default clock (else: creator's video.md): 1920 x 1080, 24 fps, 144 BPM: a beat is 10 frames, a bar 40
(1.67 s). A shot is whole bars.

## Load beside this skill

| Skill | For |
|---|---|
| aubadream-creator (always) | CLI, library to imitate, film folder, Shot contract, kit verbs, look, render; its `craft.md` (a whole film, the mix), `taste.md` (time), `timing.md` (transitions, text) |
| aubadream-animation | characters, drawn animation, acting |
| aubadream-music | score, sound design, mix |
| aubadream-voice | speech, narration, song, mouths |

## This file is only the door

SKILL.md names the concepts; the craft itself is in `references/`, and
reading it is **mandatory**, never optional. Before writing any code,
read every file marked **always** below, then every other file
whose case your task has. Never write from memory what a reference
teaches. In your plan, list the files you read, each with one rule you
took from it.

## Workflow

- [ ] 1. Brief in one sentence: "the viewer will know / feel / do ___". Length, where it is watched, exact words, brand or reference art.
- [ ] 2. Story shape for the length ([story.md](references/story.md))
- [ ] 3. Beat sheet in frames before any code ([beat-sheets.md](references/beat-sheets.md))
- [ ] 4. Look: one palette, one type family, margins; write them in the film's files
- [ ] 5. One still per shot at its most important frame, before any motion; open it
- [ ] 6. Motion: curves, frames, staggers
- [ ] 7. Cuts, transitions, `EVENTS` for the sound
- [ ] 8. Finish once; count flashes
- [ ] 9. Validate (below) until a pass finds nothing
- [ ] 10. Hand over: preview, sheets, measures, doubts. The user judges.

## Defaults

| Choice | Default |
|---|---|
| camera | move to relate, follow or reveal; cut to change place; no drift |
| between shots | hard cut on a bar, or `ad.transition` |
| something new | every 1 to 2 s: an event a bar at least, one at a time |
| per shot | one idea and one feeling, with air |
| a move | 6 to 16 frames |
| entrance / exit | `snap` 6 to 12 f / `ease_in` 4 to 8 f |
| move on screen | `smooth` 8 to 14 f |
| eased moves | `ad.kf(f, keys, ease)`, or `tween` per element |
| title | in 6 to 14 f, still 24+ f, letters 0.75 f apart |
| type | Segoe UI Variable Display bold; title 140 to 220 px; nothing under 40 |
| text box | inside x 96..1824, y 54..1026 |
| colour | one ground, one ink, one accent under 10 % of the frame |
| contrast | 7:1 for text that matters, never under 4.5:1 |
| finish | `vig` 0.2, `grain` 0.012; bloom only with real lights |
| flashing | at most 3 a second; one `impact()` a second |

## References: mandatory reading

| Read (in references/) | When |
|---|---|
| [story.md](references/story.md) | **always.** turning a brief and a length into parts and bars |
| [beat-sheets.md](references/beat-sheets.md) | **always.** writing the plan; 10, 30 and 60 s examples |
| [composition.md](references/composition.md) | **always.** placing anything: focal point, grid, thirds, safe areas |
| [typography.md](references/typography.md) | **always.** any word on screen: size, weight, line, pairing, contrast |
| [text-drawing.md](references/text-drawing.md) | **always.** before the first line of text code: `ad.type`, fonts |
| [color.md](references/color.md) | choosing or grading colour |
| [palettes.md](references/palettes.md) | needing hex values for a mood |
| [easing.md](references/easing.md) | **always.** before keying any motion: which curve, how long |
| [curves.md](references/curves.md) | a cubic bezier or a spring |
| [choreography.md](references/choreography.md) | two or more things move; anticipation, squash |
| [kinetic-type.md](references/kinetic-type.md) | words that move: recipes |
| [worked-example.md](references/worked-example.md) | the first title shot, end to end |
| [shapes-reveals.md](references/shapes-reveals.md) | morphs, masks, wipes, a line drawing on |
| [data-motion.md](references/data-motion.md) | a number, a bar, any chart |
| [transitions.md](references/transitions.md) | anything other than a plain cut |
| [editing.md](references/editing.md) | where to cut, match cuts, J and L cuts |
| [camera.md](references/camera.md) | **always.** move, cut or hold; how to move; shot sizes, continuity |
| [short-way.md](references/short-way.md) | **always.** the cheap way and the motion designer's way, 2D and 3D |
| [parallax.md](references/parallax.md) | layers at depth, `ad.World`, believable speeds |
| [depth-light.md](references/depth-light.md) | a scene looks flat or dead |
| [finish.md](references/finish.md) | grain, vignette, bloom, texture |
| [flashing.md](references/flashing.md) | any hit, flash, strobe or alternating ground |
| [styles.md](references/styles.md) | a named style, or choosing one |
| [verify.md](references/verify.md) | **always.** before showing anything: how to check without watching |
| [checks.md](references/checks.md) | running `check`, squint, thirds, contrast |
| [failures.md](references/failures.md) | **always.** the draft looks generic, or the user says "it feels..." |
| [kit-traps.md](references/kit-traps.md) | **always.** the traps that break a first run |

## Gotchas

- The kit's traps: [kit-traps.md](references/kit-traps.md).
- The hero stands at least half the frame's height when it carries a
  moment; a title shot never shrinks it into a corner.
- Headroom: nothing of the hero cut by an edge. A closer framing is painted
  at its size: an upscaled sky or drawing turns soft.
- Posts, strings or bars along the edges read as a window frame: let a
  garland or a branch leave the picture.
- A sun, moon or lamp right behind a head merges with it: move it clear.
- The time rule never stretches a transition or a title to fill bars.
- Two framings of one place are one camera move, not two cuts; a camera
  never drifts without a reason.
- Nothing moves words while they are read.
- No round blob trees, no fast soft clouds, attached pieces centred;
  fidelity to art the user owns means tracing it.
- Never call your own work good: show it; the user judges.

## Validation loop

1. `python -m aubadream info`: bars match the beat sheet.
2. `look` every shot at 20 frame steps; open the PNG; name each change.
3. Full size `still` of every text and key frame; read it.
4. Run `check`, squint and contrast
   ([checks.md](references/checks.md)).
5. Compare with [failures.md](references/failures.md). Fix the worst,
   go back to 2.
6. Render a preview; report what you made, what you measured, what you
   could not judge. Ask the user.

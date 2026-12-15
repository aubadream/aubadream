---
name: aubadream-music
description: Use this skill when the user wants music or sound effects written note by note and synthesized by code - a soundtrack, score, jingle, theme, sting, intro tune, beat, drum loop, ambience, whoosh, riser, impact, UI click, sound design synced to a film or animation, music under a voice-over, a MIDI file, or loudness (LUFS) fixes for such audio - even if they never name Aubadream. Claude composes the score itself as data (notes, chords, rhythm, form); the aubadream.audio package plays it with deterministic oscillators, envelopes and effects. No generative audio model or service is called. Teaches theory, melody, rhythm, form, synthesis, mixing, delivery loudness and verification without ears. Not for speech or singing voices (aubadream-voice), drawing or character animation (aubadream-animation), motion design and titles (aubadream-motion), or Aubadream's library, film code and CLI (aubadream-creator).
license: Proprietary. Free to use with Aubadream, see LICENSE at github.com/Aubadream/Aubadream
compatibility: Python 3.12+ with the aubadream package (its aubadream.audio synthesizer and meters) and the aubadream CLI for MIDI (AUBADREAM_CLI). A GPU only to render a film. FFmpeg optional, to cross-check loudness and the MP4.
metadata:
  version: "1.4.0"
---

# Aubadream music and sound

No generative audio model is called: you write every note as a score, a
deterministic synthesizer sounds it. You cannot hear. You can still work well: write the music as **data**,
turn it into sound with `aubadream.audio`, **measure** it, **look**
at it, and let the user listen. Numbers show faults; only the user judges
the music. Never say it sounds good.

`ad.Midi` writes a score only (MIDI holds no sound); `ad.read_midi` reads
one back. `aubadream.audio` makes the sound (synth, effects, meters,
pictures): 48 kHz stereo, a WAV, laid under the render with
`python -m aubadream render --audio`, on this machine.

## This file is only the door

SKILL.md names the concepts; the craft is in `references/`, and
reading it is **mandatory**. Before writing any code,
read every file marked **always** below, then every other file
whose case your task has. Never write from memory what a reference
teaches. In your plan, list the files you read, each with one rule you
took from it.

## Workflow

Copy and tick:

- [ ] 1. Ask or read: length, mood, where it plays, picture events, voice or not
- [ ] 2. Clock: bars on the score (10 s = 240 frames = 6 bars); events from `python -m aubadream events`
- [ ] 3. Plan on paper: section map, chord per bar, one change named per bar, the hit list, the ending
- [ ] 4. Write the score as data (`cue.py`): motif first, then bass, harmony, drums; a `.mid` file already written is played by `play.play_midi` ([references/midi-play.md](references/midi-play.md))
- [ ] 5. `studio.produce(SONG, studio.Cue(...), out="out")` ([references/synth.md](references/synth.md)): checks, synthesis, mix, master. Effects: `hits=[...]` only for a cue with no film, whose stings are laid once, here; a film's are step 8's
- [ ] 6. Read its findings: fix every one or keep it on purpose
- [ ] 7. Read its figures; open `out/roll.png` and `out/spectrum.png`; fix; repeat from 4 until the validation loop passes
- [ ] 8. A film: lay its effects once, with `spot.lay` (never also `hits=` in step 5), mix, then `python -m aubadream.audio verify` ([references/spotting.md](references/spotting.md))
- [ ] 9. Deliver: WAV, `.mid`, the film with `--audio`; measure the MP4
- [ ] 10. Report the figures, what you could not check, and ask the user to listen

Start from the worked 10 s cue ([example-score.md](references/example-score.md),
[example-mix.md](references/example-mix.md)): copy its shape, not its notes.

## Defaults (change them only for a reason)

| Thing | Default |
|---|---|
| clock | the film's: 144 BPM, 24 fps, beat 10 frames, bar 40; half-time drums for a slow feel |
| key | D or C major for bright, A or E minor for serious |
| harmony | one chord a bar, 3-4 pad voices between E3 and G4 |
| tune | one 1-bar motif, range an octave to a twelfth, above C4 |
| parts | melody, pad, bass, drums, effects |
| ending | V to I, hit on the last bar's downbeat, ring, fade over 1.5 beats |
| audio | 48 kHz stereo, 16-bit WAV |
| loudness | -14 LUFS, true peak at or under -1 dBTP; broadcast -23 |
| under speech | music at least 12 LU under the voice |

## References: mandatory reading

| Read | When |
|---|---|
| [references/theory.md](references/theory.md) | picking a key, a scale or spelling a chord |
| [references/harmony.md](references/harmony.md) | **always.** choosing a progression by mood, voicing chords, anything below C3 |
| [references/melody.md](references/melody.md) | **always.** before writing any tune |
| [references/rhythm.md](references/rhythm.md) | drums, groove, swing, velocities |
| [references/form.md](references/form.md) | **always.** the cue's length is known: sections, hits, endings, another tempo |
| [references/arrangement.md](references/arrangement.md) | choosing instruments, registers, layers |
| [references/synth.md](references/synth.md) | **always.** first code: the package's modules, the score as data, a voice of your own |
| [references/instruments.md](references/instruments.md) | a pitched sound: keys, piano, harp, choir, orchestra, pad, bass, lead |
| [references/defined-instruments.md](references/defined-instruments.md) | **first** for a real instrument: the catalogue, articulations, your own |
| [references/midi-play.md](references/midi-play.md) | a `.mid` file: `read_midi`, `play_midi`, casting, the clock |
| [references/drums.md](references/drums.md) | percussion sounds |
| [references/effects.md](references/effects.md) | reverb, delay, ducking, limiter, chain order |
| [references/spotting.md](references/spotting.md) | **always** for a film: its events given sounds, the mix, the listening board, `verify` |
| [references/sfx.md](references/sfx.md) | motion-design marks: whoosh, riser, impact, click, pop |
| [references/mixing.md](references/mixing.md) | balance, panning, EQ, a hidden part, music under a voice |
| [references/loudness.md](references/loudness.md) | delivery targets and the master |
| [references/verify.md](references/verify.md) | **always.** measuring levels, peaks, stems, masking |
| [references/pictures.md](references/pictures.md) | piano roll and spectrogram PNGs |
| [references/score-checks.md](references/score-checks.md) | checking the notes before synthesis |
| [references/example-score.md](references/example-score.md) | the worked cue: plan, score |
| [references/example-mix.md](references/example-mix.md) | the worked cue: render, master, checks |
| [references/deliver.md](references/deliver.md) | a film's events, muxing, MP4 check, loops, files |
| [references/failures.md](references/failures.md) | **always.** before you hand anything over |
| [references/traps.md](references/traps.md) | **always.** the traps that break a first run |

Sibling skills, load them when the task reaches them: `aubadream-creator`
(film folder, shots, render, library; MIDI API in its
references/music.md; `music` dreams in references/music-dreams.md),
`aubadream-voice` (speech and song), `aubadream-animation` and
`aubadream-motion` (what moves on screen).

## Gotchas

- The tools' traps: [references/traps.md](references/traps.md).
- Four block chords looping, every velocity 100, sine beeps, a tune under
  the pad, no ending: the five ways a first draft fails
  ([references/failures.md](references/failures.md)).
- Timing is what the user judges most: a sound lands with each designed
  change on screen, on its frame, and something changes in the sound every
  1 to 2 seconds.
- Sound may trail its picture slightly, never lead it by more than a
  frame. Whooshes peak on the moment; risers end on it.
- Full scale is not mastering. Hit a LUFS target.

## Validation loop

Pass every line of the loop at the end of
[references/verify.md](references/verify.md); any failure goes back to the
score or the recipe. Then report paths, length, loudness, true peak, what
you changed, and "please listen": the verdict is the user's.

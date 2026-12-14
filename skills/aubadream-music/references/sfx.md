# Sound effects

A designed change on screen gets a sound. Date it in frames (at 24 fps one
frame is 2000 samples at 48 kHz, a beat at 144 BPM 10 frames; other rates: `48000 / fps`). A film's
effects are laid on its events with `spot`, drawn from `foley`
([spotting.md](spotting.md)); below are the motion-design marks.

| Effect | Recipe | Length | Where its moment falls |
|---|---|---|---|
| whoosh (move, wipe, slide) | noise, band-pass sweeping 300 -> 4000 -> 300 Hz, swell and fall, pan across | 6-20 frames (.25-.8 s) | the loudest point on the middle of the move or on the cut |
| riser (before a reveal) | noise + saw rising 2 octaves, level and brightness up, pulses speeding | 1 or 2 bars (1.7-3.3 s) | ends dead on the hit; nothing rings past it |
| impact (title lands, collision) | click + 75 -> 35 Hz sine + low noise, long dark tail | .8-2 s | transient on the exact frame |
| sub drop | sine 90 -> 30 Hz | 1 s | on the frame, under an impact |
| click, tick (UI) | 2-4 kHz sine, 8 ms + noise 2 ms | .05 s | the frame of the press |
| pop (appear) | sine gliding up 300 -> 900 Hz, 40 ms | .12 s | the frame it appears |
| swipe (strike, flick) | short bright whoosh | .16 s | its middle on the stroke |
| thud (soft weight lands) | 130 -> 60 Hz sine + dull noise | .3 s | on the frame |
| stamp (a mark pressed) | short impact over a thud | .7 s | on the frame |
| tick (dot, counter) | 3 kHz, dry | .05 s | on the frame |
| type (`sfx.key`) | dull tap, another each seed | .07 s | one per keystroke |
| title (words come in) | air rising 14 frames, soft landing | 1.6 s | starts with the entry |
| flurry (many things land) | taps, each gap shorter | .8 s | starts with the first |
| ambience (place) | band-passed noise with slow level drift; add events (drips, birds) | the whole shot | fades in and out over .5 s |

Sync: sound should never run ahead of its picture by more than about a
frame. EBU R37 allows sound 40 ms early to 60 ms late; ITU-R BT.1359
finds errors detectable from +45 ms (early) to -125 ms (late)
(https://tech.ebu.ch/docs/tech/tech3291.pdf,
https://discuss.kde.org/t/subframe-alignment-of-an-audio-track/33774/14).
Aim for 0: place by frame number, never by eye in seconds.

`from aubadream.audio import sfx`: `whoosh(seconds, seed, peak)`,
`riser(seconds, seed)`, `impact(seed)`, `click(seed)`, `pop()`,
`swipe(seed)`, `thud(seed)`, `stamp(seed)`, `tick(seed)`, `key(seed)`,
`title(seed)`, `flurry(seed)`, `ambience(seconds, seed, band, level)`;
`sfx.FRAME` is `48000 / fps` samples (2000 at 24 fps; the film's frame
rate once `ad.current()` ran). `whoosh`, `swipe`, `title` and `ambience` come back
stereo (place them as they are, never `pan()` them); the others are mono.

## Placing them

In a cue, name the hits and the frames: `studio.produce(..., hits=[(80,
"whoosh"), (200, "riser"), (200, "impact")])`; the names are `whoosh`,
`riser`, `impact`, `click`, `pop`, `swipe`, `thud`, `stamp`, `tick`,
`type`, `title` and `flurry`. `whoosh` peaks on its frame and `riser` ends
on it. There a riser lasts one bar (less near the start;
none at frame 6 or earlier), and `ambience` is not a hit: add it to the
returned mix, then `master.master` again. By hand, `synth.place(bus, voice, sample)`: a hit at
frame `f` starts at `f * sfx.FRAME`; a whoosh peaking on `f` starts
`int(peak * seconds * SR)` earlier; a riser into `f` starts `len(riser)`
earlier. Frames come from the film's `events.json`
([deliver.md](deliver.md)), never retyped.

## Layering and restraint

- A big hit is layers: click (when), body 80-200 Hz (weight), sub (size),
  tail (space). One layer alone sounds small; five sound like mud.
- Silence 2-6 frames before an impact makes it bigger than more level.
- Tune a tonal effect to the cue's tonic or fifth, so it never clashes.
- One effect per picture event. Small moves get quiet, short sounds
  (-12 dB under the big ones), or none while the music carries the beat.
- Vary seed, pitch (+-2 semitones) and level when one repeats.

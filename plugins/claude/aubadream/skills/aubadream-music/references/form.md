# Form: cues, hits, endings, tempo

At 144 BPM and 24 fps a bar is 40 frames, 1.667 s. A film's shots are
whole bars, so a cue's length is a number of bars; a sound-only file may
add a ring after the last bar.

## Section maps (bars from 1)

| Cue | Bars (frames) | Map |
|---|---|---|
| 6 s sting | 4 (160, 6.67 s) in a film; or 3 + 1 s ring for a 6.0 s file | 1 motif; 2 motif lifted; 3 (build) ; last: hit and ring |
| 10 s | 6 (240) | 1-2 motif; 3-4 answer; 5 build; 6 hit and ring |
| 15 s | 9 (360) | 1 hook or pickup; 2-5 phrase A (2+2); 6-7 lift: new layer, higher; 8 drop-out or fill; 9 ending |
| 30 s | 18 (720) | 1-2 intro; 3-6 A; 7-10 A with a layer; 11-13 B: new chords, thinner; 14 break; 15-17 A climax; 18 ending |
| 60 s | 36 (1440) | 1-4 intro; 5-12 A; 13-20 B; 21-24 breakdown; 25-32 A', all layers; 33-35 climax; 36 ending |

The map follows the picture: find the film's biggest moment and put the
climax there, then count bars around it.

## Something new every 1 to 2 s

The owner's main criterion for picture is timing; the sound keeps pace.
Each bar brings one change you can name: a layer in or out, the motif
treated, a chord change, a fill, a register jump, a sound effect, a
silence. Write the list beside the section map. Two bars with nothing to
name are one bar too many.

## Hits on picture events

| Event falls | Do |
|---|---|
| on a bar line | the strongest accent: chord change, kick, crash, motif start |
| on a beat | accent in drums, bass note or melody note there |
| on a half beat (frame 5 of 10) | syncopated stab on `.5`, or the effect alone |
| off the grid | the effect on the exact frame; the music accents the nearest beat quietly, or leaves a hole |
| many in a row (a stagger) | one rising figure: pitches up, one per event |

Never round a picture hit to the grid: the effect takes the event's frame
([sfx.md](sfx.md), [deliver.md](deliver.md)). Before a big hit: a build
(density up, pitch up, riser), then 1 to 4 frames of hole.

## Endings (always written, never cut)

| Ending | Recipe | Where |
|---|---|---|
| ring | final chord and cymbal on the last bar's downbeat, held 2-3 beats, fade over the last 1.5 beats | the default |
| button | short unison stab on the downbeat or beat 3, reverb only after | comedy, logo, punch |
| stinger | silence for a beat, then a small high sound | wit, after-credits |
| question | stop on V or a sus chord, ring | to be continued |
| thin out | layers leave bar by bar, motif alone last | quiet pieces |

Checks: a bass tonic (or the chosen chord) on the last bar's downbeat; no
new notes in the last beat; the last 50 ms under -50 dBFS; nothing still
sounding at full level on the last sample. Do not lengthen the file past
the picture for a tail: `render --audio` cuts at the video's end.

## Tempo and score

The film's score is the clock; the music takes its BPM. For a slower
feel keep 144 and write half-time (snare on beat 2 only, chords of 2
bars: it feels 72); for a rush write sixteenths. A different score only
when the film asks for it, set in `film.py`
(`ad.film("g1", score=ad.Score(96, 15))`) and given to the music
(`studio.Cue(bpm=96, ...)`; by hand, the `bpm=` of `at` and of `fx`):

| BPM | frames a beat | bar of 4 | samples a beat |
|---|---|---|---|
| 180 | 8 | 32 f | 16000 |
| 160 | 9 | 36 f | 18000 |
| 144 | 10 | 40 f | 20000 |
| 120 | 12 | 48 f | 24000 |
| 96 | 15 | 60 f | 30000 |
| 90 | 16 | 64 f | 32000 |
| 72 | 20 | 80 f | 40000 |

These give 24 fps with a whole number of frames a beat; `ad.Score`
refuses a pair whose frame rate is not whole.

Looping music (a bed, a game, a loop animation):
[deliver.md](deliver.md), "A seamless loop".

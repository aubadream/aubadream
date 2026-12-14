# Instrument recipes (pitched)

Every voice has one shape: `voice(pitch, hold_seconds, velocity 0-1, seed)`
returns mono or stereo with zero edges. Velocity changes brightness as
well as level: that is what makes a part sound played.

| Voice | Method | Parameters that matter | Use |
|---|---|---|---|
| `keys` | FM, ratio 1:1 | index 0.3 + 2.2 vel, dying in .6 s; tine partial at 14x | chords, soft melody |
| `pluck` | additive, each partial decays faster than the one below | pick point .19, life 1.2 s | arpeggio, hook, guitar role (a harp: `harp`) |
| `pad` | 5 detuned saws, low-pass | cents -12 to 11; cutoff 700 + 1500 vel Hz; attack .35 s | bed, harmony |
| `bass` | sine + filtered saw, soft clip | saw cutoff from 8x down to 2x the note | bass line |
| `lead` | square + saw, delayed vibrato | rate 5.2 Hz, depth .6 %, from .25 s | melody that must cut through |
| `piano` | additive, stretched partials, two strings a note, felt hammer, damper | harder is brighter and rings longer; `hold` ends the note | chords, melody, accompaniment |
| `celesta` | steel plates over resonators: a pure ring, bright short strike | bell-like: see below | a shining melody, a lullaby |
| `harp` | additive plucked a quarter along the string | high partials die fast; never damped before .6 s | arpeggio, glissando by single notes |
| `choir`, `choir_oo` | eight singers on "ah" or "oo", wandering pitch, formants | no words; a held vowel | held harmony, a wash |
| `timpani` | membrane modes, pitch sags after the blow, felt mallet | rings about 2 s whatever `hold` | rolls, pedal notes |

Orchestral sections (wavetable, from `orchestra.played(name, midi, hold,
technique, seed)`; velocity follows the hall's dynamics, brass brightens as
the blow opens): `flute`, `oboe`, `english_horn`, `clarinet`,
`bass_clarinet`, `bassoon`, `horn`, `trumpet`, `trombone`, `tuba`, `violin`,
`violin2`, `viola`, `cello`, `bass`. Strings take `pizzicato` and
`tremolo`. A part names them in `play.cast.SEATS`
([midi-play.md](midi-play.md)); strings and brass need no voice of your own.

**No bell, chime, glockenspiel or celesta by default** (the `celesta` voice is bell-like and counts as one), in a
score or in an effect: ringing metal grates, most of all as an ending. End on the tonic
chord of `keys` or `pluck` over `pad` and `bass`, rolled 30 to 60 ms a
note, left to ring and fade. A film may still want them: the user asks, or
chooses them by ear on a board ([spotting.md](spotting.md)); the film then
declares the stretches it means (below). Bells are refused by default,
never forbidden.

**Declaring a bell.** A gate may listen to the mix (an audio classifier,
five seconds at a time) and refuse the delivery when it hears a bell,
chime, glockenspiel or celesta outside the stretches the film lists in
`sound/meant.json` (in the film's folder): `[[first_second, end_second,
"why"]]`, one row a stretch, in seconds of the film. List only stretches
the user chose; an unlisted bell is a fault to fix, not to excuse.

Chowning's FM paper gives the classic ratios: brass 1:1 with the index 0 to
5 following the amplitude
(https://ccrma.stanford.edu/sites/default/files/user/jc/fm_synthesis_paper.pdf).

`from aubadream.audio.instruments import keys, pluck, pad, bass, lead, piano, celesta, harp, choir, choir_oo, timpani`

## Other roles, written from `synth`

Strings, brass, winds, piano, harp, choir and timpani are native (above).
For a role below, write a voice of your own ([synth.md](synth.md)) with the
method named.

| Want | Write |
|---|---|
| electric piano wobble | `keys` times `1 +- 0.2 sin(2 pi 4.6 t)` per side |
| wood mallet | sine partials at 1, 3.99, 10 with decays .5, .15, .05 s |
| organ | sines at 1, 2, 3, 4, 6, 8 with fixed levels, attack .02 |
| sub bass | a sine and its octave at -10 dB, nothing else |

## Gotchas

- Aliasing: `np.sign(np.sin(...))` and naive saws turn high notes into
  hiss. Use `saw`, `square`, or sum partials below 20 kHz.
- A bare sine with no envelope is a test tone, not an instrument.
- `filt` on a whole note is fixed brightness; `sweep` makes it move.
- Cost: render each distinct note once and reuse it if a cue is long.

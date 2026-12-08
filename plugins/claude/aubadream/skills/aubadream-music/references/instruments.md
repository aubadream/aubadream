# Instrument recipes (pitched)

Every voice has one shape: `voice(pitch, hold_seconds, velocity 0-1, seed)`
returns mono or stereo with zero edges. Velocity changes brightness as
well as level: that is what makes a part sound played.

| Voice | Method | Parameters that matter | Use |
|---|---|---|---|
| `keys` | FM, ratio 1:1 | index 0.3 + 2.2 vel, dying in .6 s; tine partial at 14x | chords, soft melody |
| `pluck` | additive, each partial decays faster than the one below | pick point .19, life 1.2 s | arpeggio, hook, harp or guitar role |
| `pad` | 5 detuned saws, low-pass | cents -12 to 11; cutoff 700 + 1500 vel Hz; attack .35 s | bed, harmony |
| `bass` | sine + filtered saw, soft clip | saw cutoff from 8x down to 2x the note | bass line |
| `bell` | FM, ratio 1:1.4 (inharmonic) | index 6 falling with the amplitude | stings, sparkle, endings |
| `lead` | square + saw, delayed vibrato | rate 5.2 Hz, depth .6 %, from .25 s | melody that must cut through |

Chowning's FM paper gives the classic ratios: bell 1:1.4 with an index
starting at 10 and following the amplitude; brass 1:1 with the index 0 to
5 following the amplitude
(https://ccrma.stanford.edu/sites/default/files/user/jc/fm_synthesis_paper.pdf).

`from aubadream.audio.instruments import keys, pluck, pad, bass, bell, lead`

## Other roles, written from `synth`

These voices take no other settings: for a role below, write a voice of
your own ([synth.md](synth.md)) with the method named.

| Want | Write |
|---|---|
| strings | detuned saws as `pad`, attack .5, low-pass 2500 Hz, vibrato per copy (depth .005, 5-6 Hz), high-pass at 0.6x the note |
| electric piano wobble | `keys` times `1 +- 0.2 sin(2 pi 4.6 t)` per side |
| mallet, vibes | sine partials at 1, 3.99, 10 with decays 2.4, .5, .12 s |
| tubular bell | partials 1, 2, 2.99, 4.17, 5.43, 6.8, each shorter |
| organ | sines at 1, 2, 3, 4, 6, 8 with fixed levels, attack .02 |
| sub bass | a sine and its octave at -10 dB, nothing else |
| soft brass | FM 1:1 as `keys`, index 0 to 5 following the envelope, attack .08 |

## Gotchas

- Aliasing: `np.sign(np.sin(...))` and naive saws turn high notes into
  hiss. Use `saw`, `square`, or sum partials below 20 kHz.
- A bare sine with no envelope is a test tone, not an instrument.
- `filt` on a whole note is fixed brightness; `sweep` makes it move.
- Cost: render each distinct note once and reuse it if a cue is long.

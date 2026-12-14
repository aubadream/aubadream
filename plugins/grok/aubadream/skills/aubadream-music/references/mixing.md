# Mixing

## Gain staging

Voices peak near .3-.6, stems stay in floats (no clipping possible), the
mix is gained to the loudness target at the very end, then limited
([loudness.md](loudness.md)). Never normalise stems one by one.

## Starting balance (stem integrated loudness, LU relative to the mix)

| Stem | LU | Pan | High-pass | Reverb send |
|---|---|---|---|---|
| melody / lead | -3 to -6 | 0 to +-.15 | 200 Hz | .25-.35 |
| bass | -5 to -8 | 0 | 30 Hz | 0 |
| drums, whole kit | -5 to -8 | kick, snare 0; hats .3 | none | .05-.15 |
| pad, keys | -7 to -11 | spread +-.8 | 150 Hz | .35-.5 |
| arpeggio, sparkle | -9 to -14 | walk +-.6 | 300 Hz | .35-.5 |
| effects, big hits | -8 to -12 over the whole cue, loud at their moment | follow the picture | by effect | .2-.3 |
| ambience, texture | -22 to -30 | wide | 100 Hz | .2 |

These are the worked example's neighbourhood, a place to start. Change a
balance by 2-3 dB at a time; smaller moves are not worth a render.

## Frequency map

| Hz | What lives there | Too much | Fix |
|---|---|---|---|
| < 30 | nothing useful | wasted headroom | high-pass the mix |
| 30-60 | kick, sub | the limiter pumps | one owner |
| 60-150 | bass body | boom | cut the other stems below 150 |
| 150-400 | warmth | mud | thinner pad voicing, -3 dB there |
| 400-1000 | body of most notes | boxy, honk | spread the voicing |
| 1000-4000 | presence, speech clarity | tiring, fights the voice | give it to the lead or the voice |
| 5000-9000 | edge, sibilance | harsh | softer hats, lower brightness |
| > 10000 | air | hiss | low-pass noise parts |

A cut (3 dB) in the stem that is in the way beats a boost in the one that
is hidden. `x - 0.3 * signal.sosfiltfilt(sos_of_the_band, x, axis=0)`
dips a band by about 3 dB.

## Masking: someone is inaudible

In this order: (1) move it to another octave; (2) remove notes from the
masker; (3) change when it plays (offbeats, gaps); (4) pan them apart;
(5) EQ dip in the masker; (6) only then, level. Test with `margin`
([verify.md](verify.md)) inside the hidden part's band.

## Small speakers

Phones lose most of what sits under a few hundred Hz. A bass line must
also exist higher: its second harmonic and some saw or `tanh` grit. Check
by measuring `lufs(filt(mix, "highpass", 200))`: if the bass bars fall
away, add harmonics.

## Music under a voice

The voice comes first. Make lines with `aubadream-voice` (load the
`aubadream-voice` skill), then fit the music around their times.

Figures: WCAG 2.x, success criterion 1.4.7 (audio that is mainly speech):
background at least 20 dB under the speech
(https://www.w3.org/WAI/WCAG22/Understanding/low-or-no-background-audio.html).
Listening tests for TV: at least 10 LU between narration and music, 15
over ambience; non-experts liked 4 LU more than experts (Torcoli et al.
2019, https://aes2.org/publications/elibrary-page?id=20711). Default: 12
LU; for a lesson or an accessible mix, 20.

`from aubadream.audio import bed`:

```python
from aubadream.audio import bed
from aubadream.audio.synth import at, place
import numpy as np


music, line = bed.read("out/cue.wav"), bed.read("out/line.wav")
voice = np.zeros_like(music)
place(voice, line, at(4))                 # or the line's event frame * sfx.FRAME
mix = bed.under(music, voice) + voice     # ducks each line by what it needs, prints each
talk = bed.talking(voice)                 # 0..1 while someone speaks
air = bed.dip(air, talk, 8)               # ambiences and other beds give way too
```

Use it after the music mix, then `master.master` the sum. Set the voice's level
first (it carries the loudness), and leave the melody out while it talks
if you can rewrite the cue. Effects laid with `spot` give way through
`track.mix(talk)` ([spotting.md](spotting.md)).

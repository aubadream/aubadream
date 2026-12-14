# Verifying sound without ears: the measurements

Numbers prove faults are absent. They never prove the music is good:
hand the file to the user and let them judge.

| Measure | What it catches | Pass |
|---|---|---|
| true peak (4x oversampled) | clipping, also after lossy encoding | at or under -1.0 dBTP |
| integrated loudness (LUFS) | too quiet, too loud for the platform | target +-0.5 LU ([loudness.md](loudness.md)) |
| loudness per bar | a form that never moves; a hole; an ending that is not the peak or the release you wrote | follows your form table: 2-6 LU between a quiet and a full section |
| loudness per stem | a part that drowns the others | [mixing.md](mixing.md) table |
| melody margin (its band) | melody under the pad | 0 dB or more where it plays |
| first sample, last 50 ms | click at the start, cut ending | under 0.002; under -50 dBFS |
| mean value (DC) | a broken filter or offset | under 0.002 |
| voice edges | clicks at note starts and ends | `place` refuses them ([synth.md](synth.md)) |

The K-weighting coefficients and gates are ITU-R BS.1770's, for 48 kHz
only (https://www.itu.int/rec/R-REC-BS.1770).

`studio.produce` prints all of them but the mean value
(`abs(mix.mean(axis=0)).max()`). On any 48 kHz WAV (a take, a mix):

```bash
python -m aubadream.audio out/mix.wav -o out/mix-spectrum.png
```

In Python, `from aubadream.audio import measure`: `lufs(x)`,
`short_term(x)`, `true_peak(x)`, `report(mix, stems, bars)`,
`margin(lead, others, low_hz, high_hz, bars)`.

## Cross-check with FFmpeg, when it is there

```bash
ffmpeg -hide_banner -nostats -i out/cue.wav -af ebur128=peak=true -f null - 2>&1 | tail -13
```

It prints `I:` (integrated, LUFS), `LRA:` and `Peak:` (true peak, dBFS).
On the worked example it agreed with `lufs` and `true_peak` to 0.1. LRA
means nothing under about a minute.

## In the film

Laid with `spot.lay`, every event is checked in the delivered mix
([spotting.md](spotting.md)): `python -m aubadream.audio verify out/mix.wav`.

## Reading the results

- Bars all within 1 LU: nothing builds. Add or remove parts, not gain.
- The last bar louder than the climax by accident: the impact is stacked
  on a full band; thin the band on that beat.
- A stem within 1 LU of the mix: it is the mix. Intended only for a solo.
- Then look: [pictures.md](pictures.md). Check the score itself before
  rendering: [score-checks.md](score-checks.md).

## The validation loop

Run `python sound/cue.py`, then pass all of these; any failure goes back
to the score or the recipe:

1. `check(...)` prints `no findings` (or each one is explained).
2. Integrated loudness within 0.5 LU of the target; true peak at or under
   -1.0 dBTP.
3. Length equals the picture; first sample 0; last 50 ms under -50 dBFS.
4. Per bar levels follow the section map (quiet bars quiet, climax up).
5. `margin` for the melody is 0 dB or more in each bar where it plays.
6. Piano roll: motif returns, roles in their own bands, a written ending.
7. Spectrogram: no solid slab under 200 Hz, no unexplained vertical lines,
   hits visible on their bar lines, tail fading to black.
8. A film: `verify` lists no masked, missing or late sound.

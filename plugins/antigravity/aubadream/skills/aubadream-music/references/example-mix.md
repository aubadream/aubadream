# Worked example 2: render, master, check

Append to the `sound/cue.py` of [example-score.md](example-score.md), then
run `python sound/cue.py` from the film folder (the venv's python):

```python
from aubadream.audio import studio

studio.produce(SONG, studio.Cue(bars=BARS, tonic="D"),
               hits=[(80, "whoosh"), (200, "riser"), (200, "impact")], out="out")
```

It writes `out/cue.wav`, `out/cue.mid`, `out/roll.png` and
`out/spectrum.png`.

## What it printed

```text
score: no findings
length 10.000 s  sample peak -1.50 dBFS  true peak -1.49 dBTP
integrated -14.00 LUFS  max short-term -12.40 LUFS
first sample 0.00000  last 50 ms -69.0 dBFS
bar        mix   melody      pad     bass    drums      sfx
1        -14.5    -18.7    -22.9    -20.8    -22.6        -
2        -15.1    -20.1    -22.3    -20.9    -21.5    -32.1
3        -14.7    -19.9    -22.1    -20.6    -22.4    -34.3
4        -15.1    -19.3    -24.0    -21.7    -21.4        -
5        -12.4    -17.5    -20.2    -20.2    -18.0    -36.8
6        -13.6    -18.7    -19.4    -20.3    -20.5    -25.2
stem integrated, LU against the mix: melody -4.7  pad -7.4  bass -6.6  drums -6.3  sfx -10.8
melody over pad, 400-5000 Hz, per bar (dB): [8.2, 6.2, 6.3, 8.2, 5.8, 3.2]
```

Read it: the true peak and the target pass; bars 1-4 sit within 1 LU, bar
5 climbs, bar 6 is one hit that rings (its average includes the fade);
the tail ends silent; the tune clears the pad in every bar. Then open `out/roll.png` and
`out/spectrum.png`, and give the user `out/cue.wav` to listen to: do not
call it good yourself.

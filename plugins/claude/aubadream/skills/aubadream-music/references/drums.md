# Percussion recipes

Name every hit with its General MIDI drum name, so the same list writes
the MIDI file ([deliver.md](deliver.md)); all names:
`aubadream midi instruments`.

| Drum (GM name) | Body | Noise | Length | Pan | Gain |
|---|---|---|---|---|---|
| `bass_drum_1` | sine falling 135 -> 45 Hz (35 ms) | 8 ms click, low-pass 2.5 kHz | .45 s | 0 | 1.0 |
| `acoustic_snare` | sine 220 -> 185 Hz (60 ms) and 330 Hz (40 ms) | band 1.2-7 kHz, 90 ms | .35 s | 0 | .75 |
| `hand_clap` | none | band 900-3500, 3 bursts 11 ms apart | .3 s | .1 | .6 |
| `side_stick` | sine 1.7 kHz, 15 ms | 4 ms | .1 s | -.1 | .4 |
| `closed_hi_hat` | none | high-pass 7 kHz, 28 ms | .12 s | .3 | .35 |
| `open_hi_hat` | none | high-pass 6.5 kHz, 200 ms | .6 s | .3 | .3 |
| `low_tom` | sine 130 -> 80 Hz | 10 ms | .5 s | -.3 | .7 |
| `hi_mid_tom` | sine 215 -> 135 Hz | 10 ms | .4 s | .2 | .6 |
| `ride_cymbal_1` | 5 high sines, 500 ms | high-pass 6 kHz | 1.2 s | .35 | .25 |
| `crash_cymbal_1` | noise band 400-3000 Hz, 150 ms | high-pass 3.5 kHz, .65 s | 2 s | -.25 | .4 |

`drums.drum(name, velocity, seed)` gives one hit; `studio.produce` plays the
`drums` track with `drums.GAIN` and `drums.PAN`. Other GM names raise and
list the ten made here.

## Making it feel played

- A new seed per hit: two identical noise bursts in a row sound like a
  machine gun.
- Velocity: scale the level by it; for kick and snare, also add a little
  more noise or click when hard.
- Kick tuned to the key's tonic or fifth (its end frequency, 40-60 Hz)
  sits better with the bass.
- A closed hat cuts the open one: stop the open hat when a closed one
  starts, or only write one open hat before a rest.

Patterns, swing and humanising: [rhythm.md](rhythm.md).

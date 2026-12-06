# Effects

Mix as stems (one stereo bus per track), then send, duck and limit.

| Effect | Defaults | Do not |
|---|---|---|
| reverb | RT60 1.4 s (short cue), 2-3.5 s (pads, cinematic); pre-delay 20 ms; send .2-.45 of a stem | send kick or bass |
| delay | 3/4 of a beat (dotted eighth: 312 ms at 144), feedback .35, ping-pong | delay a busy melody |
| ducking | pad and bass 3-6 dB at each kick, back in 1/2 beat | pump a slow, quiet cue |
| high-pass | every stem but kick and bass at 100-150 Hz; the mix at 30 Hz | leave sub rumble in the mix |
| soft clip | `tanh` on one drum or bass bus for grit | tanh the whole mix to get loud |
| limiter | last, ceiling -1.5 dBFS sample peak | use it to fix a bad balance |

`from aubadream.audio import fx`: `reverb(send, rt60)`, `delay(bus, beats,
feedback, repeats)`, `duck(bus, kick_beats, depth_db)`, `limit(mix,
ceiling_db)`, `fade(mix, start_beat, end_beat)`. `studio.produce` already
runs the chain below; use these alone for a mix of your own.

## Order of the chain

1. Per stem: voices placed, high-pass, pan.
2. Ducking on pad and bass.
3. Dry sum; send bus = sum of stem x its send; one reverb (and one delay)
   for the whole cue, so every part is in the same room.
4. Mix = dry + wet; high-pass 30 Hz.
5. Gain to the loudness target, then `limit`, then measure again
   ([loudness.md](loudness.md)).
6. Last: `fade` the final tail.

The limiter takes more than about 3 dB off? The balance is wrong or one
hit is too big: lower that stem instead ([mixing.md](mixing.md)).

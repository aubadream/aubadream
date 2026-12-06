# Checking the score before it sounds

A song is data: `name -> [(beat, beats, pitch, velocity)]`, with
`"drums"` using General MIDI drum names and `"melody"` holding the tune.
These checks read that data. A finding is fixed, or kept on purpose and
said to the user (a chromatic passing note, a rough low cluster as an
effect).

The low interval limits are the lowest bottom note at which an interval
still reads clearly, from the chart taught at Berklee (C4 = 60; texts
differ by a step or two,
https://quizlet.com/144457106/lower-interval-limits-berklee-flash-cards,
https://robin-hoffmann.com/dfsb/low-interval-limits).

`studio.produce` runs them first. Alone:
`checks.check(song, beats, tonic, scale, meter, loop)` returns the
findings (empty when none). It reports: notes outside the cue or the
velocity range, flat velocities, notes outside the key, intervals under the
low limits, a melody range over 19 semitones or under the chords, bars that
repeat note for note, and an ending without the bass tonic on the last
downbeat.

## What it does not see

- Whether the tune can be sung, whether a bar surprises, whether the
  groove moves: read [melody.md](melody.md) and [rhythm.md](rhythm.md)
  against your data, then ask the user.
- Wrong chords that stay in the key: print the pitch names of each bar
  and compare them with the chord you meant ([theory.md](theory.md)).
- A minor key: pass `scale=checks.MINOR` (or `Cue(scale=checks.MINOR)`);
  the raised 7th of a V chord is then reported, which is expected.
- Pickups before beat 0: shift the whole song and start the film's cue
  accordingly.

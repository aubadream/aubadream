# You wrote / do instead

Read this against your draft before handing anything over.

## Composition

| You wrote | Do instead |
|---|---|
| the same four chords, block, every bar, to the end | one harmonic rhythm change: a bar of two chords, a suspension, a borrowed chord at the lift, a different last two bars |
| chords all in root position, jumping | voice leading: hold common tones, move the rest by step ([harmony.md](harmony.md)) |
| a melody of random scale notes in equal eighths | one motif with a long note and a rest, treated 3 ways ([melody.md](melody.md)) |
| a melody inside the pad's octave | tune an octave up, or pad down; check `margin` |
| thirds in the bass under C3 | single notes, octaves, fifths |
| every part playing from bar 1 to the end | enter and leave; subtract before the climax |
| no climax, or five | one, where the picture's is |
| the loop just stops at the last frame | a written ending and a fade ([form.md](form.md)) |
| a 12 s tune for a 10 s film | count bars first; the cue is a whole number of them |

## Performance

| You wrote | Do instead |
|---|---|
| every velocity 100 | accent map ([rhythm.md](rhythm.md)); 15-30 points of spread in a part |
| every note exactly on the grid, same sample | jitter a few ms off the downbeats; a new noise seed per hit |
| random jitter on picture hits | hits stay exact |
| notes of 100 % length everywhere | 60-95 % for rhythm, over 100 % only for legato pads |

## Sound

| You wrote | Do instead |
|---|---|
| bare sine beeps for every part | the recipes of [instruments.md](instruments.md): harmonics, a filter that moves, an envelope |
| `np.sin(...)` cut with no envelope: clicks | `adsr` or `edges` on every voice; let `place` refuse |
| a bell, chime, glockenspiel or celesta, in a cue or an effect | none by default: an ending is a rolled tonic chord; bells the user chose are declared in `sound/meant.json` ([instruments.md](instruments.md)) |
| a naive saw or `np.sign` square up high | band-limited `saw`, `square` |
| mono, everything centred | pan harmony, arpeggio, hats; one shared reverb |
| reverb on kick and bass | send 0 for both |
| normalised to 0 dBFS | loudness target, limiter, true peak at or under -1 dBTP |
| `np.clip` or `tanh` on the mix to get loud | lower the loud stem, then limit gently |
| music at full level under speech | `under`, 12 LU or more ([mixing.md](mixing.md)) |
| a picture event with no sound | `spot.lay` takes them all: give the name a sound, or `None` to mean silent ([spotting.md](spotting.md)) |
| a sound nobody can hear under the music | `python -m aubadream.audio verify out/mix.wav` |
| a whoosh starting on the cut | its peak on the cut: start earlier |

## Process

| You wrote | Do instead |
|---|---|
| "the music sounds great" | you did not hear it: report the measurements, give the file, ask |
| handed over without opening the PNGs | open `roll.png` and `spectrum.png` after every change |
| fixed the audio by hand-editing the WAV | fix the score or the recipe, render again |
| only a `.mid` when sound was asked | MIDI holds no sound: synthesize it, and ship the `.mid` beside it |
| retyped event frames from memory | read `events.json` |
| `aubadream` on PATH behaves oddly | it may be another program: set `AUBADREAM_CLI` to the right binary |

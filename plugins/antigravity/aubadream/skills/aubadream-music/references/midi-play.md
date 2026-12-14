# Playing a MIDI file

A score you wrote with `ad.Midi`, or any `.mid` file you were given, plays
through the package's own instruments: no samples, no model, the same
synthesis as `studio.produce`. Use it when the notes already exist as a file
(a public-domain score, a song you wrote track by track); to write the notes
as a Python dict and mix them part by part, use `studio.produce`
([synth.md](synth.md)).

```python
import aubadream as ad
from aubadream.audio import play, master

mix = play.play_midi("score.mid", out="score.wav")      # stereo, 48 kHz, in a hall
score = ad.read_midi("score.mid")                       # MidiScore: notes sorted by start
score.notes[0]                                          # MidiNote: track, channel, pitch,
                                                        # velocity, start, length (beats),
                                                        # release, program, volume
score.seconds(8.0)                                      # a beat on the file's tempo map
```

Times are beats (quarter notes). `ad.read_midi` takes a path or bytes, formats
0 and 1, and follows every tempo change. A note's `release` is where the
sustain pedal lets it go (never before `length`).

## Who plays what

A track's **name** decides first (`Oboe`, `Violoncellos`, `Horn in F`,
`Harp`, `Timpani`, `Choir`), then the General MIDI **program** of the note.
Channel 10 is drums. A second track named "violin" plays as `violin2`
(another seat). Programs 120-127 are silent; so is any program no part
claims. `Performance.skipped` counts the notes nobody played: read it.

Fix a wrong casting with `override={track_index_or_name: part}`, where part
is one of `play.cast.SEATS` (the voices of [instruments.md](instruments.md)).
`transpose={track_index, name or part: semitones}` moves a part; a file
written for violin in a range the voice does not reach is moved here, not in
the file.

## Options

| Option | Default | Does |
|---|---|---|
| `tempo` | the file's tempo map | a function beats -> seconds: a film's own clock is `lambda b: b * ad.BEAT / ad.FPS`, so the notes land on its frames |
| `pedal` | True | the sustain pedal (control 64) holds piano, celesta, harp, keys |
| `humanize` | 0.004 | the players land a few milliseconds apart, in seconds; 0 for none |
| `samples` | to the last note + 3 s | exact length: pass the film's (`frames * 2000` at 24 fps) |
| `rt60`, `wet` | 2.4, 0.6 | the hall; `render_midi(...).mix(rt60, wet)` is the same call split |
| `seed` | 11 | the players' spread and the voices' noise |

Velocity sets level and brightness; control 7 (volume, default 100) scales a
part. `render_midi` stops before the hall and returns a `Performance` with
`dry`, `send` (the reverb bus), `parts` (notes played per part) and
`skipped`: use it to mix a film's own reverb or to stem a part.

## After it plays

`play_midi`'s mix is **not mastered**: its level is whatever the file's
velocities made it. Master it (`master.master(mix)`), measure it
([verify.md](verify.md)), and lay it under the voice with `bed`
([mixing.md](mixing.md)). Write it with `play.save_wav(path, wave)`.

## Known limits

- Harp rolled chords and glissandi read as piano: each note is struck alone.
- A four-part choir reads as chant: it sings one vowel, no words.
- Pitch bend, pan and SMPTE timing are not read; the hall places the parts.
- A voice outside its instrument's range is not refused: look at the piano
  roll ([pictures.md](pictures.md)) and `transpose` it.
- You cannot hear it: the numbers find faults, the user judges.

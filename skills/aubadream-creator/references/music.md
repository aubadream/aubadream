# Music: multi-track MIDI

A film's music as MIDI: a song of tracks, one instrument on one channel
each. It is written on your machine by `aubadream midi` (no server): write
the song in Python (`ad.Midi`) or as JSON for the CLI. It is a score for a
synthesizer or a DAW: MIDI holds no sound. The sound itself is made with
`aubadream.audio` (`studio.produce`: synth, effects, mix, master,
measures): load the `aubadream-music` skill.

A `.mid` file (yours, or one you were given) is read and played in Python,
no CLI: `ad.read_midi(path)` gives a `MidiScore` (notes in beats, tempo map,
`seconds(beat)`), and `aubadream.audio.play` plays it with the package's own
instruments (piano, harp, choir, timpani, the orchestra's winds, brass and
strings), picking the instrument from each track's name or program:

```python
from aubadream.audio import master, play
mix = play.play_midi("music.mid", samples=frames * 48000 // ad.FPS,
                     tempo=lambda beat: beat * ad.BEAT / ad.FPS)   # on the film's clock
final = master.master(mix)          # play_midi's mix is not mastered
```

`tempo` (beats to seconds) puts the notes on the film's frames; leave it out
to follow the file's own tempo. `transpose=` and `override=` fix a track's
range or instrument; `render_midi` stops before the hall. All of it, and its
limits (harp glissandi read as piano, no pitch bend or pan): the
`aubadream-music` skill, `references/midi-play.md`. `catalogue=True` (or
`instruments={track: "acoustic.violin"}`) plays tracks through the defined
instruments of `aubadream.instrument` instead: real articulations, velocity
as timbre, the pedal and legato kept by the instrument; the
`aubadream-music` skill, `references/defined-instruments.md`.

## In Python

```python
import aubadream as ad

song = ad.Midi.from_score(ad.SCORE, "dawn")         # the film's tempo and meter at 0
song.key("D", minor=True).marker("chorus", 16)
piano = song.track("piano", instrument="acoustic_grand_piano")   # channel 0
piano.chord(["D4", "F4", "A4"], 0, 2, velocity=80).note("C#5", 2, 1)
piano.sustain(True, 0).sustain(False, 3.5)
bass = song.track("bass", instrument="fretless_bass", bend_range=12)  # channel 1
bass.note(38, 0, 4).bend(4096, 2)
drums = song.drums()                                 # channel 9
for beat in range(16):
    drums.note("bass_drum_1" if beat % 2 == 0 else "acoustic_snare", beat, .25)
song.write(".aubadream/music.mid")
```

- Time and duration are in **beats** (quarter notes, floats). A film's
  frame `f` is `ad.SCORE.to_beats(f)` beats (10 frames a beat by
  default): an event at frame 25 is at beat 2.5.
- A note is a pitch (`60` is middle C) or a name: `C4`, `F#3`, `Bb2`,
  `C-1` (0) to `G9` (127); on the drums track, a General MIDI drum:
  `bass_drum_1`, `acoustic_snare`, `closed_hi_hat`, `crash_cymbal_1`...
- `instrument=` is a General MIDI name: `violin`, `string_ensemble_1`,
  `flute`, `pad_2_warm`... `ad.instruments()` (or
  `aubadream midi instruments`) lists the 128 instruments and 47 drums
  with the names to give. `program(n, time)` changes it later, by number
  (0-127, General MIDI's 1 is 0).
- `song.track(name)` takes the lowest free channel, never 9 (the drums'):
  15 melodic tracks at most; give `channel=` to share one.
- Every track verb returns the track: `note`, `chord`, `program`,
  `control`, `volume`, `pan`, `sustain`, `bend` (-8192 to 8191),
  `pressure`, `parameter` (RPN/NRPN), `text`, `lyric`, `sysex`. The song:
  `tempo`, `meter`, `key`, `marker`, `track`, `drums`, `to_bytes`,
  `write`.
- `Midi(title, bpm, meter, length=, ticks_per_beat=960, keep_duplicates=,
  keep_overlaps=, adjust_origin=)`: by default, identical events are
  removed and a note ends where the next of its pitch starts on its
  track; `adjust_origin=True` allows negative times (a pickup) and shifts
  the song so its first event is at 0; `length` (beats) pads the end.

## With the CLI

```bash
aubadream midi write song.json -o music.mid     # - reads stdin
aubadream midi instruments
aubadream midi click --bpm 144 --bars 12 -o click.mid   # also ad.click(144, 12)
```

`song.json` is the body `ad.Midi.row()` builds:

```json
{"title": "dawn", "tempos": [{"time": 0, "bpm": 144}],
 "meters": [{"time": 0, "numerator": 4, "denominator": 4}],
 "tracks": [{"name": "piano", "channel": 0, "instrument": "acoustic_grand_piano",
             "notes": [{"time": 0, "duration": 1, "note": "C4", "velocity": 90}]}]}
```

A track also takes `programs`, `controls`, `bends`, `pressures`,
`parameters`, `texts` and `sysex`; an unknown field is refused, and an
error names the field.

## Gotchas

- `velocity` is 1 to 127: 0 is refused (a silent note is no note).
- A note gives `pitch` or `note`, never both.
- The music follows the film's clock: keep `from_score`, or the same BPM
  as the score, or it drifts from the picture. Tempo changes in the song
  do not move the film.
- The file is format 1: track 0 is the conductor (tempo, meter, key,
  markers), then the tracks in order.

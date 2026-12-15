# Defined instruments

`aubadream.instrument` is a catalogue of instruments defined as data and
synthesised by the engine: piano, harpsichord, celesta; violin, viola,
cello, double bass; nylon and steel guitar, harp, mandolin, banjo; flute,
clarinet, oboe, bassoon; trumpet, trombone, tuba, horn; accordion,
harmonica; pipe and Hammond organ; snare, bass drum, crash; xylophone,
vibraphone, timpani; Rhodes, Wurlitzer, clavinet; synth leads, basses, pad,
pluck, FM bell; alto voice, choir; and fictional ones. No sample: every
sound is computed.

```python
from aubadream import instrument

instrument.catalogue()                          # ids, families, ranges
cello = instrument.Instance("acoustic.cello")
cello.note_on("C3", 70, at=0.0, articulation="legato")
cello.note_off("C3", at=1.2)
cello.note_on("G3", 85, at=1.15, articulation="legato")   # overlaps: joined
cello.note_off("G3", at=2.6)
cello.set_expression(0.6, at=2.0)               # control 11: level and timbre
wave = cello.render()                           # (frames, 2), 48 kHz, dry
cello.report                                    # notes, voices stolen, outside the range, peak
```

`Instance.play([(start_s, length_s, pitch, velocity), ...], articulation=...)`
plays a phrase at once. The sound is dry: put it in the film's hall like
any part (`space.send` in the definition says how much).

## From a MIDI file

```python
from aubadream.audio import play
mix = play.play_midi("score.mid", catalogue=True)                  # every program a catalogue instrument claims
mix = play.play_midi("score.mid", instruments={"Violin I": "acoustic.violin", 3: "synth.pad"})
```

Each chosen track is one instance: its pedal, legato joins and sympathetic
strings belong to the instrument. Drums and tracks no instrument claims
keep the package's older voices ([midi-play.md](midi-play.md)).

## Playing it like a player

- **Velocity is timbre**, not only level: a soft trumpet is round, a loud
  one brassy; write velocities as dynamics, 30 to 120.
- **Articulations** (`instance.definition.articulations()`): legato
  (overlapping notes join, a short slide), staccato, marcato, accent,
  tenuto, tremolo (restrikes), trill, portamento, glissando, and each
  instrument's own (pizzicato, spiccato, sourdine, harmonics on strings;
  palm_mute, slap on guitars; motor on vibraphone; una_corda on piano; oo,
  mm on voices). Give one per note or `set_articulation(name, at=)`.
- **Expression** (`set_expression`) swells a held note: winds, brass,
  strings, organs brighten with it.
- **The pedal** (`set_pedal(True, at=)`) holds piano, harp, vibraphone and
  lets the piano's other strings ring.
- Stay in the range: `definition.playable_range()`; outside it the
  instrument plays, folds, clamps or keeps silent as its definition says, and
  `report["outside"]` counts it.

## Your own instrument

```python
dark = instrument.load("acoustic.cello").derive("film.dark_cello",
    graph=[{"name": "tone", "tilt": -0.8}], body=[{"hz": 175, "q": 13, "gain_db": 8}])
dark.validate()          # [] when sound; errors name the key
dark.check()             # played and measured: pitch, dynamics, clicks, range, decay...
instrument.Instance(dark).play(...)
```

`python -m aubadream.instrument show <id>` prints a whole definition to
start from; `validate` names any key or parameter the engine does not read. A definition is saved as JSON (`dark.save(path)`) and loaded
back with `instrument.Definition(Path(path))`.

## Before you keep it

Run `python -m aubadream.instrument check <id or file>`: a warning that a
loud note is only louder, an articulation that sounds like normal playing, a
level step across the range, a chord that clips, are each a defect to fix in
the definition, not to route around in the mix. Then listen, or have a model
listen: realism is not measured.

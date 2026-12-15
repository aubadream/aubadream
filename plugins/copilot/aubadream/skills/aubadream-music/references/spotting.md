# A film's sound on its events

`aubadream.audio.spot` gives every event of the film a sound, on its frame.
Order, in the film's folder:

```bash
python -m aubadream events                      # the picture's dates
python sound/mix.py                             # out/mix.wav (below)
python -m aubadream.audio verify out/mix.wav    # is each event heard?
python -m aubadream render --audio out/mix.wav -o out/film.mp4
```

## sound/mix.py

```python
import numpy as np
from aubadream.audio import bed, beds, foley, master, sfx, spot, timing
from aubadream.audio.play import save_wav               # the engine writes the WAV
from aubadream.audio.synth import SR, edges, place

SOUNDS: spot.Table = {
    "land": spot.sound(foley.thud, foley.slam, db=-16, keep=True),
    "pass": spot.sound(foley.whoosh, db=-22, at="peak", pan=(-0.6, 0.6)),
    "charge": spot.shaped(lambda hit: sfx.riser(1.5, hit.seed), db=-20, at="end"),
    "drip": spot.sound(foley.drop, db=-28, vary=True),
    "rain": spot.shaped(lambda hit: beds.rain(hit.seed, hit.seconds(4.0)), db=-30),
    "say": None,                                # the voice, placed below
}
PLACES = (beds.Place("s01", "s02", (beds.Layer(beds.room_tone, -48),
                                    beds.Layer(beds.scattered(foley.sparrow, 1.9), -38))),)

picture = timing.read()                         # .aubadream/events.json
track = spot.lay(SOUNDS, picture, rooms={"s02": "hall"})
music = bed.read("out/cue.wav")[: picture.length]     # the score's output
music = np.pad(music, ((0, picture.length - len(music)), (0, 0)))
voice = np.zeros_like(music)
for e in picture.events:
    if e.name == "say":
        place(voice, edges(bed.read(f"out/{e.data['line']}.wav")), picture.sample(e.frame))
talk = bed.talking(voice)
music = bed.dip(bed.under(music, voice), track.punch(), 5)
air = bed.dip(beds.lay(PLACES, picture), talk, 8)
mix = master.master(music + voice + air + track.mix(talk))
save_wav("out/mix.wav", mix)
```

The cue under it (`out/cue.wav`) is `studio.produce` **without** `hits=`: the
effects are laid here, once. No voice: drop `voice`, `talk` and `bed.under`,
and call `track.mix()`.
Mix the stem `track.mix` returns: `verify` looks for it in the file.

## The table

One entry per event name; the names are yours. A name missing from the
table stops the script, as does a sound that falls wholly outside the film;
`None` means silent on purpose.

| Argument | Says | Usual |
|---|---|---|
| makers | candidates `(seed) -> wave`; the first plays until another is picked | 1 to 3 |
| `db` | loudness of its loudest 100 ms (LUFS) | big hit -12 to -16, effect -20, foley -28; a voice sits near -13 |
| `at` | what falls on the frame: `"start"` (hits), `"peak"` (whoosh, flash, swell), `"end"` (riser) | `"start"` |
| `pan` | -1..1, or `(from, to)`; balances a stereo sound | the event's data `pan` wins |
| `send`, `room` | share that rings, and in which room | .2, the shot's |
| `keep` | a blow of the picture: barely ducked under speech, the music steps aside | False |
| `vary` | a new take on every event: drips, ticks, knocks | False |

`spot.shaped` is for a maker that reads the event: `hit.seed`,
`hit.seconds(default)` (data `dur`, in frames), `hit.number(key)`. The data
`db` raises or lowers one event. Rooms: `dry`, `open`, `small`, `room`,
`hall`, `arena`, `dream`, `void`.

## The makers

`aubadream.audio.foley` (`python -m pydoc aubadream.audio.foley`):

- hits: thud, slam, impact, crash, explosion, taiko, rumble, heartbeat
- air: whoosh, swish, heavy_swing, gust
- things: wood, knock, ceramic, tink, glass_break, sliding_door, bang
- water: drop, drips, splash, sizzle, steam
- writing, fire: pencil, chalk, fire
- animals and places: sparrow, warbler, crow, gull, cicada, crickets, surf
- machines: alarm, toaster, camera, static, projector, blip, warning, tick_tock, firework
- crowd: applause

Not there, because the synthesis was not heard as what it claimed:
footsteps, cloth, creaks, crowds of voices, paper torn or turned. Do not
rename another sound into one of them: leave the event silent (`None`), or
tell the user and ask for a recording.

`aubadream.audio.sfx` has the motion-design marks (riser, pop, click, swipe,
stamp, title...); those that take a length (`whoosh`, `riser`, `ambience`) go
through `spot.shaped`. A sound of the film's own genre is a function `(seed:
int) -> wave` in its folder. Beds (`(seed, seconds)`): `beds.wind`, `room_tone`,
`rain`, `scattered(maker, every)`, and foley's surf, cicada, crickets, fire.
Typing tires quickly: few, low. No bell, chime, glockenspiel or celesta
unless the user wants them, then listed in `sound/meant.json` (see
[instruments.md](instruments.md)); an unlisted one may be refused at delivery.
A listed span excuses a bell only where it (and 1 s of ring-out after it)
covers at least 80 % of the 5 s window the bell is heard in, never for the
smallest overlap: list the whole stretch the bell rings in.

## Let the user choose by ear

```python
spot.board(SOUNDS, under="out/cue.wav", names=["land", "pass"])
```

writes `out/board/board.html`: 3 takes of each maker, numbered, alone and in
the film. Ask the user to answer by name and number ("land 4"), write
`sound/picks.json` as `{"land": 4}`, run the mix again: `spot.lay` reads it.
Takes of anything else (voice lines): `aubadream.audio.board.write([...])`.

## verify

| Verdict | Means | Do |
|---|---|---|
| heard | what the mix holds of it, in its best band, stands within 3 dB of everything else there, or above | nothing |
| faint | 3 to 9 dB under | raise `db`, pick a brighter or lower take, or thin the music there |
| masked | further under; or the rest of the mix is too loud there to tell (a sound under the music's floor is masked, not missing) | move the event off the music's hit, cut music notes, or raise it |
| missing | the mix holds less than half the usual gain of the effects stem there, surely | mix `track.mix()`; rerun after any change |
| late | heard over 60 ms after its frame, or 40 ms before, the delivered file's own shift included | `at="peak"` or `"end"` for a swell, a sharper maker for a hit |

The margin is measured on the mix itself: the stem's coherent energy in the
sound's strongest bands over the rest of the mix there. `verify` also finds
the delivered file's shift against the stem (a decoder, a delay in the chain),
takes it out and adds it to every `late`; "usual gain" is what three quarters
of the sounds hold, the master's.

It reads `.aubadream/spot.json` and `spot.wav`, written by the mix script,
exits 1 on a masked, missing or late sound, and refuses a mix laid before the
last `events`. It measures; only the user says it sounds right.

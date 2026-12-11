# Seeing the sound: piano roll and spectrogram

Write both PNGs and open them with your image viewer after every change.
The piano roll shows what you wrote; the spectrogram what came out.

`studio.produce` writes `roll.png` and `spectrum.png`. Alone:
`pictures.piano_roll(song, path, beats)`, `pictures.spectrogram(x, path)`.

## What to look for

| In the picture | Means | Do |
|---|---|---|
| piano roll: the same shape bar after bar | a loop, not a cue | vary bars 2, 4; change the last |
| piano roll: all blocks as bright as each other | flat velocities | accent beats, soften offbeats |
| piano roll: melody blocks inside the chord blocks | masked melody | move it an octave up or the pad down |
| spectrogram: a solid slab below 200 Hz | mud | fewer low notes, high-pass the other stems |
| spectrogram: thin vertical lines through all frequencies at note edges, no drum there | clicks | longer attack or release |
| spectrogram: nothing above 5 kHz | dull | hats, brighter attacks |
| spectrogram: a diagonal that mirrors back down | aliasing | band-limited oscillators |
| spectrogram: black before the end, or bright to the last column | cut or missing tail | [form.md](form.md), endings |
| spectrogram: no vertical line on a bar line where a hit is written | the hit is missing or buried | check the sample it was placed at |

Zoom on a doubt: `pictures.spectrogram(mix[at(16):at(20)], "bar5.png")`
(`from aubadream.audio.synth import at`).

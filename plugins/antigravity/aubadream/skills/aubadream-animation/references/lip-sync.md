# Lip sync from the voice's tracks

Making the voice (IPA, presets, SSML) is the **aubadream-voice** skill (and
aubadream-creator, `voice.md`). Here: the mouth.

## What a take gives

`ad.say(..., artic="out/line.json")` returns a `Take`: `phonemes` (ipa,
kind, start, end in seconds), `words`, and `take.mouth()` with 17
articulators every 10 ms (`m.at(seconds)`). The useful ones, as measured
on a female French line:

| Track | Values |
|---|---|
| `lipAp` (lip opening) | -0.24 closed (m b p); 0.2-0.9 narrow vowels; 1.9 open "a" |
| `lipProt` (rounding) | 0.0 spread; 1.2-1.3 "o", "u" |
| `labiodental` | rises on f, v (and spills into the vowels around: use the phoneme) |
| `jaw` | 0.3 shut-ish to 1.6 open |

## The mouth sheet

Build one drawing per frame in `setup()`, then swap it in `frame(f)`. The
humanoid chart is `rest m a e o` (plus `smile`, `frown`).

```python
def viseme(take: ad.Take, m: ad.Mouth, t: float) -> str:
    """The mouth drawing at second t of the take."""
    said = next((p for p in take.phonemes if p.start <= t < p.end), None)
    if said is None:
        return "rest"
    if said.ipa in ("f", "v"):                       # no lip-on-teeth drawing: teeth showing
        return "e"
    a = m.at(t)
    if a["lipAp"] < 0.0:                             # lips pressed
        return "m"
    if a["lipProt"] > 0.6:                           # rounded
        return "o"
    return "a" if a["lipAp"] > 1.2 else "e"          # wide open, else spread

def mouth_sheet(take: ad.Take, n: int, start: int, lead: int = 2) -> list[str]:
    """One drawing per frame of an n-frame shot, the line starting at frame start."""
    m = take.mouth()
    sheet = [viseme(take, m, (f - start + lead) / ad.FPS) for f in range(n)]
    for p in take.phonemes:                          # a closure reads 2 frames: borrow the one before
        if p.ipa in ("m", "b", "p"):
            held = [f for f in range(n) if p.start <= (f - start + lead) / ad.FPS < p.end]
            if len(held) == 1 and held[0] > 0:
                sheet[held[0] - 1] = "m"
    return sheet
```

In the shot: `self.mouth = mouth_sheet(take, self.n, AT)` in `setup()`,
`pose.swapped({"mouth": self.mouth[f]})` in `frame(f)`, and the line in
`EVENTS` at `AT`.

## The rules

- **The picture leads the sound**, by 1-2 f (lead 2). Viewers notice sound
  early from about 45 ms but late sound only from 125 ms (ITU-R BT.1359):
  a mouth late by one frame is already wrong.
- **M, B, P close**, at least 2 frames, borrowed from before, never after
  (Williams, *Survival Kit*, on lip sync).
- Vowels pop open, ease closed. Do not in-between every sound: the shape of
  the word, not of every letter. Under 2 f, a shape is lost: merge it.
- The jaw does the big work; consonants between vowels barely show.
- Silence is `rest`, with a breath and a blink in the pause.

## The performance carries the line

A mouth alone is a puppet. Put the action on the words:

- the head accents the stressed word, **3-4 f before** it: a small dip,
  then up past, then settle;

```python
for a in self.accents:                       # frames where words start (AT + round(word.start * ad.FPS))
    pose = pose.turned({"head": ad.kf(f, [(a - 7, 0.0), (a - 5, 4.0), (a - 3, -6.0), (a + 5, 0.0)], ad.smooth)})
```

- brows up on a question or surprise, one gesture per phrase (not per
  word), a hand that prepares and strokes on the key word;
- blink at phrase ends and before a new idea;
- anime style: 3 mouths on threes ([limited.md](limited.md)).

## Singing

Held vowels: open wide at the note's start, hold with a slight jaw
vibrato (1 drawing every 4-6 f), close on the final consonant. The
phrase's breath is visible: shoulders up 6-8 f before.

Printing IPA on Windows needs `PYTHONIOENCODING=utf-8`.

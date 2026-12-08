# Checking a take you cannot hear

Numbers and pictures prove faults are absent. They never prove the voice is
good, natural or moving: that is the user's ear. Say which checks you ran.

## 1. The take's JSON

| Field | Check |
|---|---|
| `warnings` | empty, or each line explained: [warnings.md](warnings.md) |
| `phonemes[].ipa` | join them and read them: every intended sound, in order, nothing spelled. Diphthongs appear as two parts, `ɚ` as `ɝ` |
| `phonemes[].stress` | 1 on the vowels you meant (in the JSON only: `ad`'s `take.phonemes` carry no stress) |
| `words` | count and texts; gaps between them are your pauses; first start, last end against the plan |
| `duration` | equals the plan (0.11 s + speech + 0.55 s for one breath group) |
| `peak` | speech .2-.75. Exactly `.750`: the engine's limiter; above `.9`: soft-clipped |
| `marks` | each present, at the expected time |

```python
t = take
print(" ".join(p.ipa for p in t.phonemes))
print([(w.text, round(w.start, 2), round(w.end, 2)) for w in t.words], t.duration, t.peak, t.warnings)
```

## 2. Pitch

Run the pitch script ([verify-pitch.md](verify-pitch.md)): semitones from
the voice's pitch, per vowel and as a picture.

| Intent | Expect |
|---|---|
| statement | accents above 0, last vowel ending near -3 |
| question | last vowel ending +4 or more |
| continuation | +3 to +6 on a group's last vowel |
| monotone | all within 1 st |
| song | each vowel flat at its note, apart from vibrato and bends |

A lone dot an octave off, next to a consonant, is a tracker error. Whisper
and heavy fry have no readable pitch.

## 3. Pictures (FFmpeg)

```bash
ffmpeg -y -loglevel error -i out/line.wav -lavfi "showwavespic=s=1200x240:colors=white" -frames:v 1 wave.png
ffmpeg -y -loglevel error -i out/line.wav -lavfi "showspectrumpic=s=1200x500:legend=1:stop=5000" spec.png
ffmpeg -y -loglevel error -i out/song.wav -lavfi "showspectrumpic=s=1200x500:legend=1:stop=1500:fscale=lin" low.png
```

Open each PNG. Read it so:

- waveform: pauses where planned; one word much smaller than the rest means
  a weak or dropped syllable; a flat-topped block means limiting;
- spectrogram: vowels are stacked bright bands, `s ʃ f` are high noise,
  stops a gap then a vertical stroke; continuous noise with faint bands
  means hiss (tiny folds, very low pitch, heavy breathiness);
- low band (songs, intonation): the lowest bright line is the pitch; waves
  are vibrato, steps are notes.

## 4. Compare, do not guess

Change one thing, render beside the first (`out/line-b`), compare duration,
peak, pitch table. The engine is deterministic: any difference is yours.

## 5. Hand over

Give the WAV path, what you intended, what you measured (duration, warnings,
pitch at the key words), what you could not check (naturalness, accent,
emotion), and two variants when taste decides. Wait for the user's ear.

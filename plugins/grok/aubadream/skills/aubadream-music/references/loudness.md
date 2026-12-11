# Delivery loudness

Loudness is LUFS (ITU-R BS.1770, integrated, gated); peaks are true peak
(dBTP). 1 dB of gain is 1 LU.

| Delivery | Integrated | True peak | Source |
|---|---|---|---|
| web, social, YouTube-like, unknown (default) | -14 LUFS | -1 dBTP | Spotify's figures, below; YouTube publishes none we could cite |
| Spotify | -14; if louder than that, keep peaks under -2 | -1 dBTP | https://support.spotify.com/us/artists/article/loudness-normalization/ |
| streaming and on-demand, music | -16 track, -14 loudest track of an album | -1 dBTP before lossy encoding | AES TD1008, https://aes.org/community/technical-council/technical-document-aestd1008 |
| streaming speech and mixed content | -18 | -1 dBTP | AES TD1008 |
| European broadcast | -23.0 LUFS (+-1 only where it cannot be hit, as live) | -1 dBTP | EBU R 128, https://tech.ebu.ch/publications/r128 |
| European broadcast, ads and promos | -23.0, short-term never above -18 | -1 dBTP | EBU R 128 s1, https://tech.ebu.ch/docs/r/r128s1.pdf |

A client's delivery sheet beats this table: ask for it when the film goes
to TV or cinema. Louder than the target gains nothing: platforms turn it
down.

## Master

`studio.produce` masters to `Cue(target=-14.0)`. Alone:
`master.master(mix, target, ceiling, finish)` levels, limits and corrects
until the integrated loudness and the true peak hold. Any WAV, measured:

```bash
python -m aubadream.audio out/cue.wav
```

## When the target cannot be reached

The limiter eats more and more and the mix flattens: the crest (peak over
loudness) is too high or the balance is wrong.

| Symptom | Do |
|---|---|
| one hit far above everything | lower that hit; its size comes from the hole before it |
| low end eats headroom | high-pass at 30, less sub, shorter kick tail |
| quiet piece (solo piano, ambience) pushed to -14 | deliver it quieter (-16 to -18) and say so: loud is not its job |
| very short file (under 3 s) | integrated loudness is unreliable: match peaks to your other effects, say it |
| effects only, much silence | gate hides the silence: check each effect's level against the others |

## Format

48 kHz stereo WAV, 16-bit with dither (or 24-bit for a post house); AAC
in the MP4 at 48 kHz. Measure again after encoding
([deliver.md](deliver.md)). Mono check: `x.mean(axis=1)` must not lose a
part (out-of-phase width cancels).

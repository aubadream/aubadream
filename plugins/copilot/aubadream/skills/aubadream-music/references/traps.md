# Traps of the tools

- The `aubadream` on PATH may not be Aubadream's current CLI: if
  `ad.Midi` fails oddly, set `AUBADREAM_CLI` to the right binary.
- `studio.produce` does not fail without that CLI: it prints
  `no .mid written: ...` and goes on. Check that `cue.mid` is there.
- The mix must be exactly `frames * 48000 / fps` samples (`frames * 2000` at 24 fps): `--audio` is
  cut at the video's end, and a short one leaves silence.
- A film's render has no sound until `--audio`; only `preview` and
  `master` take it.
- Every voice starts and ends at zero. `place` raises otherwise: fix the
  voice, never loosen the guard.
- Numbers drift after encoding: measure the delivered file.
- Reuse a library theme before writing one only if the user wants it:
  `aubadream dreams list --type music --no-code`.

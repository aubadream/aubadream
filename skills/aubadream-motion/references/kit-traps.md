# Traps of the kit

- `ad.kf`'s ease applies to every segment: `overshoot` passes every key.
  One ease per move: separate keys, or `tween` ([easing.md](easing.md)).
- `EVENTS` is required on every `Shot` (write `[]`), or the film refuses
  the shot.
- `ad.cache(key, ...)` is keyed by the key alone: two shots using `"bg"`
  share one plate. Name what is drawn: `"title-bg"`.
- `Segoe UI Black`, `Semibold`, `Light` and `Arial Black` are not families
  here: `ad.type` refuses a missing font, raw cairo draws it as Arial with
  no error. `set_variations` slants text.
- No per-frame mask in the kit ([shapes-reveals.md](shapes-reveals.md)).
  A placed plate fades with `im.layer(placed, k=a)`.
- Shader uniforms cannot be named `k`, `turn`, `rect`, `screen`; `f` is
  already the frame.

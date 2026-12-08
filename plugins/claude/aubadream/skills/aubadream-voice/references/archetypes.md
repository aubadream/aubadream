# Character voices

Starting points, not finished characters. Save as `cast.json`, pass
`--cast cast.json`, name one in `voice`. In Python build the same with
`ad.Voice(name, extends=..., pitch=..., scale=...)` (flat keywords).

```json
{"voices": [
  {"name": "narrator", "extends": "male", "gender": "male", "anatomy": {"scale": 1.04, "pharynx": 1.06, "fold_length": 1.1}, "folds": {"breathiness": 0.2, "tension": 0.45, "pressure": 7.5}, "delivery": {"pitch": 105, "range": 1.1, "rate": 0.95}},
  {"name": "hero", "extends": "male", "folds": {"tension": 0.6, "brightness": 0.4, "pressure": 7.5, "breathiness": 0.08}, "posture": {"twang": 0.35}, "delivery": {"pitch": 128, "range": 1.25, "rate": 1.05, "accent": 0.17}},
  {"name": "villain", "extends": "bass", "anatomy": {"scale": 1.14, "pharynx": 1.18, "fold_length": 1.3}, "folds": {"tension": 0.6, "brightness": 0.3, "roughness": 0.25, "fry": 0.12, "pressure": 6.5}, "posture": {"larynx": -0.6, "ventricular": 0.3}, "delivery": {"pitch": 92, "range": 0.8, "rate": 0.85, "accent": 0.2, "gain": 2}},
  {"name": "kid", "extends": "child", "folds": {"brightness": 0.3}, "delivery": {"pitch": 275, "range": 1.4, "rate": 1.05}},
  {"name": "oldman", "extends": "elder", "folds": {"drift": 30, "vibrato_depth": 25, "vibrato_rate": 5, "roughness": 0.4}, "delivery": {"pitch": 135, "rate": 0.82}},
  {"name": "oldwoman", "extends": "female", "gender": "female", "age": 78, "folds": {"breathiness": 0.35, "roughness": 0.35, "drift": 28, "vibrato_depth": 25, "vibrato_rate": 5}, "delivery": {"pitch": 180, "range": 0.85, "rate": 0.82}},
  {"name": "machine", "extends": "robot", "folds": {"tension": 0.55, "brightness": 0.55, "pressure": 6.5, "glide": 0.01}, "posture": {"nasality": 0.3, "twang": 0.5}, "delivery": {"pitch": 120}},
  {"name": "beast", "extends": "bass", "anatomy": {"scale": 1.25, "pharynx": 1.3, "fold_length": 1.4}, "folds": {"roughness": 0.75, "tension": 0.55, "pressure": 7.5}, "posture": {"ventricular": 0.8, "larynx": -1}, "delivery": {"pitch": 65, "range": 0.9, "rate": 0.75, "gain": 2}},
  {"name": "imp", "extends": "toon", "anatomy": {"scale": 0.66}, "folds": {"tension": 0.7}, "posture": {"nasality": 0.35}, "delivery": {"pitch": 380, "range": 2, "rate": 1.2}},
  {"name": "asmr", "extends": "female", "folds": {"whisper": true, "pressure": 6}, "delivery": {"rate": 0.8, "gain": 9}},
  {"name": "softclose", "extends": "female", "folds": {"breathiness": 0.75, "tension": 0.2, "pressure": 5, "brightness": 0.05}, "delivery": {"pitch": 180, "range": 0.7, "rate": 0.85, "gain": 8}},
  {"name": "announcer", "extends": "male", "folds": {"tension": 0.62, "brightness": 0.5, "pressure": 7.2, "breathiness": 0.05, "drift": 3}, "posture": {"twang": 0.4}, "delivery": {"pitch": 125, "range": 1.5, "rate": 1.05, "accent": 0.2}}]}
```

## Measured on one short English line (no warnings)

| Voice | Median pitch | Level (RMS) | Peak | Write for it |
|---|---|---|---|---|
| narrator | 110 Hz | -21 dB | .43 | unhurried groups, pauses .4-.8 s |
| hero | 137 Hz | -16 dB | .75 | clear accents, firm falls |
| villain | 92 Hz | -18 dB | .65 | long pauses, one stressed word a group |
| kid | 289 Hz | -24 dB | .22 | short sentences, rises |
| oldman, oldwoman | 137, 185 Hz | -21, -24 dB | .46, .28 | breaths every few words |
| machine | 120 Hz, flat | -20 dB | .56 | equal pauses, no schwa reduction |
| beast | 68 Hz | -21 dB | .55 | few words, open vowels, long `ː` |
| imp | 410 Hz | -20 dB | .46 | fast, wide, exclamations |
| asmr | whisper | -30 dB | .51 | slow, soft consonants, long pauses |
| softclose | 186 Hz | -25 dB | .36 | close, breathy confidences |
| announcer | 142 Hz | -15 dB | .75 | big contours, pause before the name |

## Notes

- A `.75` peak means the limiter is holding: lower `pressure` or `tension`
  a step if the line sounds squeezed to the user.
- Match levels between characters when mixing, not with `gain` alone
  ([mixing.md](mixing.md)).
- A whisper has no pitch: emotion comes from timing and loudness.
- Distinguish two characters of one scene by at least two of: pitch (4 st
  or more apart), size (`scale`), timbre (breathy, pressed, rough), rate.
- A real person's voice is never imitated: design a character.

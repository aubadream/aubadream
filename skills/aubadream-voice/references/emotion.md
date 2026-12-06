# Emotion

## What speech research reports

Juslin & Laukka's meta-analysis of 104 vocal studies (Psychological
Bulletin 129, 2003, brainmusic.org/EducationalActivities/Juslin_emotion2003.pdf):

| Emotion | Rate | Level | High-frequency energy | Pitch | Pitch variation | Contour |
|---|---|---|---|---|---|---|
| anger | fast | high | high | high | high | rising |
| fear | fast | mostly high | high in many studies | high | mixed, often low | rising |
| happiness | fast | high | high | high | high | rising |
| sadness | slow | low | low | low | low | falling |
| tenderness | slow | low | low | low | low | falling |

## Voices to use

Each is a cast entry on `female` (pitch 200). Save as `emotions.json`, run
with `--cast emotions.json`, pick with `"voice"`.

```json
{"voices": [
  {"name": "happy", "extends": "female", "folds": {"pressure": 8.5, "tension": 0.55, "brightness": 0.4}, "delivery": {"pitch": 235, "range": 1.6, "accent": 0.18, "rate": 1.15}},
  {"name": "angry", "extends": "female", "folds": {"pressure": 11, "tension": 0.75, "brightness": 0.6, "roughness": 0.2}, "posture": {"twang": 0.3}, "delivery": {"pitch": 235, "range": 1.5, "accent": 0.22, "rate": 1.15}},
  {"name": "coldanger", "extends": "female", "folds": {"pressure": 9, "tension": 0.8, "brightness": 0.5, "breathiness": 0.05}, "delivery": {"pitch": 185, "range": 0.6, "rate": 0.92}},
  {"name": "anxious", "extends": "female", "folds": {"pressure": 7, "breathiness": 0.35, "drift": 35, "vibrato_depth": 35, "vibrato_rate": 7.5}, "delivery": {"pitch": 250, "range": 0.7, "rate": 1.25}},
  {"name": "panic", "extends": "female", "folds": {"pressure": 10, "tension": 0.7, "breathiness": 0.25, "drift": 45, "vibrato_depth": 40, "vibrato_rate": 7.5}, "delivery": {"pitch": 275, "range": 1.2, "rate": 1.35}},
  {"name": "sad", "extends": "female", "folds": {"pressure": 5.8, "tension": 0.4, "breathiness": 0.1, "brightness": 0, "glide": 0.12}, "delivery": {"pitch": 180, "range": 0.5, "accent": 0.1, "rate": 0.8, "gain": 3}},
  {"name": "tender", "extends": "female", "folds": {"pressure": 5.8, "tension": 0.3, "breathiness": 0.3, "brightness": 0, "glide": 0.09}, "delivery": {"pitch": 195, "range": 0.8, "rate": 0.85, "gain": 3}}]}
```

## Measured against `female`, one English sentence

| Voice | Pitch | Pitch spread | Duration | Level | High vs low band |
|---|---|---|---|---|---|
| happy | +4.0 st | x1.7 | .87 | +3.6 dB | +5 dB |
| angry | +4.7 st | x1.8 | .87 | +5 dB | +13 dB |
| coldanger | -1.6 st | x0.6 | 1.09 | +4 dB | +12 dB |
| anxious | +3.7 st | x0.6 | .80 | -1.5 dB | +3 dB |
| panic | +5.3 st | x1.1 | .74 | +6 dB | +7 dB |
| sad | -2.3 st | x0.5 | 1.25 | -4.5 dB | about 0 |
| tender | -0.5 st | x0.8 | 1.18 | -4 dB | about 0 |

The directions match the table above, except that the quiet voices do not
lose high-frequency energy by this measure. Whether a listener hears the
feeling is the user's call.

## On another voice

Keep the ratios: multiply its pitch (happy 1.18, angry 1.18, fear 1.25 to
1.35, sad .9, tender .97), copy `range`, `rate`, and `folds`. On low male
voices raise pressure less (angry 10): loud takes already reach the limiter.

## The writing carries half of it

| Feeling | In the script |
|---|---|
| anger | short groups, strong accents, `ʔ` before vowels, little pause |
| fear | broken groups, uneven 0.1-0.5 s pauses, a pause mid-sentence |
| joy | accents on several words, a rise before the last fall |
| sadness | long pauses 0.7-1.2 s, final vowel lengthened `ː` |
| tenderness | few accents, soft consonants, slow final fall |

Change feeling inside a speech by giving items different voices of the
same body: each item names its `voice`. A change of voice starts a new
sentence (about 0.45 s of silence).

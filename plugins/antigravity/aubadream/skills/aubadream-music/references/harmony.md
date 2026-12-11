# Harmony: progressions by mood, voicing, the low limit

## Progressions (one chord a bar; pad voicing low to high, bass apart)

| Mood | Key, numerals | Chords | Pad voicing, bar by bar | Bass |
|---|---|---|---|---|
| hopeful | D: I V vi IV | D A Bm G | F#3 A3 D4 / E3 A3 C#4 / F#3 B3 D4 / G3 B3 D4 | D2 A1 B1 G2 |
| tender | F: Imaj7 iii7 IVmaj7 V7sus | Fmaj7 Am7 Bbmaj7 C7sus4 | A3 C4 E4 / G3 C4 E4 / A3 D4 F4 / G3 Bb3 F4 | F2 A1 Bb1 C2 |
| triumph | C: I bVI bVII I | C Ab Bb C | E3 G3 C4 / Eb3 Ab3 C4 / F3 Bb3 D4 / G3 C4 E4 | C2 Ab1 Bb1 C2 |
| wistful | Am: i VI III VII | Am F C G | A3 C4 E4 / A3 C4 F4 / G3 C4 E4 / G3 B3 D4 | A1 F2 C2 G2 |
| lament | Am: i VII VI V | Am G F E | A3 C4 E4 / G3 B3 D4 / F3 A3 C4 / E3 G#3 B3 | A2 G2 F2 E2 |
| drive, action | Em: i VI VII i | Em C D Em | G3 B3 E4 / G3 C4 E4 / A3 D4 F#4 / B3 E4 G4 | E2 C2 D2 E2 |
| nostalgia | G: I III7 IV iv | G B7 C Cm | G3 B3 D4 / A3 B3 D#4 / G3 C4 E4 / G3 C4 Eb4 | G2 B1 C2 C2 |
| playful | C: I VI7 ii7 V7 | C A7 Dm7 G7 | E3 G3 C4 / G3 C#4 E4 / F3 A3 C4 / F3 B3 D4 | C2 A1 D2 G1 |
| wonder | F Lydian: I II over I | F G/F | A3 C4 F4 / B3 D4 G4 | F2 F2 |
| suspense | Dm: i bII over i | Dm Eb/D | A3 D4 F4 / Bb3 Eb4 G4 | D2 D2 |
| mystery | Cm: i bvi | Cm Abm | G3 C4 Eb4 / Ab3 B3 Eb4 | C2 Ab1 |
| calm | D Mixolydian: I bVII IV I | Dadd9 C G D | F#3 A3 E4 / G3 C4 E4 / G3 B3 D4 / F#3 A3 D4 | D2 C2 G2 D2 |

(Abm's third, Cb, is written B3.) Transpose a row by adding the same
number of semitones to every note, then recheck the low limit.

## Endings (cadences)

| Last two chords (in C) | Says |
|---|---|
| G7 -> C (V I) | done, certain |
| Gsus4 -> G -> C | done, after a breath of suspense |
| F -> C (IV I) | gentle, amen |
| Bb -> C (bVII I), Ab Bb C | heroic |
| G -> Am (V vi) | surprise: more to come |
| ending on G (V) | a question, a cliffhanger |
| minor cue ending on C major | light at the end |

## Voice leading

1. Keep the notes two chords share on the same pitch.
2. Move the others to the nearest chord tone: 0 to 2 semitones mostly,
   4 at most inside a phrase.
3. Bass and top voice move in opposite directions when both move.
4. A chord's seventh falls by step into the next chord; the key's seventh
   degree rises to the tonic at a cadence.
5. The bass carries the root (an inversion makes a smooth bass line:
   D/F#, F#2 in the bass). The pad may drop the root and the fifth, never
   the third (unless a sus or a bare fifth is the point).
6. Two voices moving in parallel fifths or octaves thicken into one:
   fine for power chords, weak between melody and bass.
7. Change something every bar or two: an inversion, a suspension
   (sus4 -> third), a passing bass note on beat 3.5.

## Low interval limits

Below these, an interval turns to mud (bottom note, from the chart taught
at Berklee; C4 = 60; texts differ by a step or two,
https://quizlet.com/144457106/lower-interval-limits-berklee-flash-cards):

| Interval | Lowest bottom note | Interval | Lowest bottom note |
|---|---|---|---|
| minor 2nd | E3 | minor 6th | G2 |
| major 2nd | Eb3 | major 6th, 7ths | F2 |
| minor 3rd | C3 | minor 9th | E2 |
| major 3rd, 4th, tritone | Bb2 | major 9th | Eb2 |
| 5th | Bb1 | minor 10th | C2 |
| octave | none | | |

In practice: below C3 write single bass notes, octaves or a fifth; thirds
and sevenths live from C3 to C5. `checks.py` tests this
([score-checks.md](score-checks.md)).

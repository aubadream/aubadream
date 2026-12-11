# Worked French sentences

All rendered with `"language": "fr-FR"`, no warnings. `ˈ` sits on each
rhythm group's last vowel.

| Text | `ipa` | Why |
|---|---|---|
| Bonjour, je m'appelle Léa. | `bɔ̃ˈʒuʁ , ʒə maˈpɛl leˈa` | comma pause; elided m' joins its verb |
| Les enfants sont allés à l'école. | `le zɑ̃ˈfɑ̃ , sɔ̃ taˈle a leˈkɔl` | obligatory liaison z; optional t kept (careful) |
| Il est huit heures et demie. | `i lɛ ɥi ˈtœʁ e dəˈmi` | l and t move forward; no liaison after et |
| Tu veux un café ou un thé ? | `ty vø œ̃ kaˈfe , u œ̃ ˈte` | needs `"intonation": "question"` |
| Le petit chat dort sur le grand fauteuil. | `lə pti ˈʃa ˈdɔʁ , syʁ lə gʁɑ̃ foˈtœj` | e muet dropped in petit; grand's d silent |
| Ils ont deux amis anglais. | `il zɔ̃ dø zaˈmi ɑ̃ˈglɛ` | two liaisons z; none after amis |
| C'est un grand homme. | `sɛ tœ̃ gʁɑ̃ ˈtɔm` | d of grand said `t` |
| Il a neuf ans. | `i la nœ ˈvɑ̃` | f becomes `v` |
| Les héros sont fatigués. | `le eˈʁo , sɔ̃ fatiˈge` | aspirated h: no liaison |
| Je ne sais pas, vraiment. | `ʒə nə sɛ ˈpa , vʁɛˈmɑ̃` | careful register |
| Vendredi, nous partons à la montagne. | `vɑ̃dʁəˈdi , nu paʁˈtɔ̃ , a la mɔ̃ˈtaɲ` | e kept after two consonants; ɲ |

## From text to script

1. Say it aloud in your head as a Parisian would; delete silent letters.
2. Cut it into rhythm groups: `[Les enfants] [sont allés] [à l'école]`.
3. Add liaisons and move linked consonants to the next word.
4. Put `ˈ` on each group's last vowel; commas where a breath is wanted.
5. One item per sentence, the written sentence as `text`:

```json
{"language": "fr-FR", "voice": "female", "speech": [
  {"ipa": "lə pti ˈʃa ˈdɔʁ , syʁ lə gʁɑ̃ foˈtœj", "text": "Le petit chat dort sur le grand fauteuil."},
  {"pause": 0.4},
  {"ipa": "ty vø œ̃ kaˈfe , u œ̃ ˈte", "text": "Tu veux un café ou un thé ?", "intonation": "question"}]}
```

6. Render, then compare `phonemes[].ipa` joined with what you meant.

# Worked English sentences (General American)

All rendered with `"language": "en-US"`, no warnings.

| Text | `ipa` | Why |
|---|---|---|
| The quick brown fox jumps over the lazy dog. | `ðə kwɪk bɹaʊn ˈfɑks ˈdʒʌmps ˌoʊvɚ ðə ˈleɪzi ˈdɔg` | accents on fox, jumps, lazy, dog; weak the |
| I've been waiting for you since eight o'clock. | `aɪv bɪn ˈweɪɾɪŋ fɚ ˈju , sɪns ˈeɪt əˈklɑk` | flap in waiting; weak for |
| What a beautiful day! | `ˌwʌɾ ə ˈbjuɾəfəl ˈdeɪ` | flap across words; last accent on day |
| Could you open the door, please? | `kʊdʒu ˈoʊpən ðə ˈdɔɹ , ˈpliz` | joined could you; a request falls |
| A bottle of water, and a little butter. | `ə ˈbɑɾəl əv ˈwɔɾɚ , ən ə ˈlɪɾəl ˈbʌɾɚ` | flaps, syllabic l as `əl` |
| She walked to the station and waited. | `ʃi ˈwɔkt tə ðə ˈsteɪʃən , ən ˈweɪɾɪd` | -ed as `t`, then `ɪd` |
| Thirty-three thousand people thought otherwise. | `ˌθɝɾi ˈθɹi ˌθaʊzənd ˈpipəl ˌθɔt ˈʌðɚˌwaɪz` | numbers written as words; no hyphen |
| The world is yours. | `ðə ˈwɝld ɪz ˈjɔɹz` | nurse vowel, plural-like z |

## From text to script

1. Rewrite numbers, symbols and abbreviations as words.
2. Mark the content words; decide the one word the sentence is about and
   put the last `ˈ` there.
3. Weaken the function words; flap t and d.
4. One item per sentence, the written sentence as `text`:

```json
{"language": "en-US", "voice": "male", "speech": [
  {"ipa": "aɪv bɪn ˈweɪɾɪŋ fɚ ˈju , sɪns ˈeɪt əˈklɑk", "text": "I've been waiting for you since eight o'clock."},
  {"pause": 0.5},
  {"ipa": "kʊdʒu ˈoʊpən ðə ˈdɔɹ , ˈpliz", "text": "Could you open the door, please?"}]}
```

5. A yes/no question that must rise takes `"intonation": "question"`; a
   wh-question ("Where are you going?" `ˈwɛɹ ˌaɹ ju ˈgoʊɪŋ`) usually falls,
   which is the default.

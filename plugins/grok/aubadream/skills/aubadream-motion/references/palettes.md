# Palettes by mood

Roles: **ground** (about 60 %), **second** ground or surface (about 30 %),
**ink** (text, main shapes), **accent 1** (the focal point), **accent 2**
(support, data). Ratios are WCAG contrast, computed from these hex values:
ink on ground, then accent 1 and accent 2 on ground. Every ink is at least
11:1 on its ground and 9:1 on the second; every accent is 4.5:1 or more on
the ground, so it may colour text.

| Mood | ground | second | ink | accent 1 | accent 2 | ink / a1 / a2 |
|---|---|---|---|---|---|---|
| night signal: tech, calm | #0e1726 | #1d2b45 | #f2efe8 | #ffb454 | #5fd0c5 | 15.6 / 10.2 / 9.7 |
| paper editorial: clear, serious | #f4efe6 | #e4dccd | #1c1a17 | #b3361b | #1f4e79 | 15.2 / 5.3 / 7.6 |
| sunday morning: warm, friendly | #fff1dc | #ffd9a8 | #3b2416 | #b23a1e | #2f6f62 | 13.0 / 5.4 / 5.3 |
| deep forest: nature, trust | #0f241c | #1e3d30 | #eef3e6 | #e8c468 | #8fcf9b | 14.4 / 9.7 / 9.0 |
| neon arcade: energy, night club | #120a24 | #2a1650 | #f6f2ff | #ff4fa3 | #31e1f7 | 17.4 / 6.3 / 12.1 |
| poster riot: loud, bold | #ffd23f | #ffb81f | #111010 | #b51d14 | #1b3fa0 | 13.2 / 4.6 / 6.4 |
| cold dawn: quiet, wistful | #dfe7ee | #c3d0dd | #1f2a37 | #8a4b6b | #2d5d7b | 11.6 / 5.1 / 5.7 |
| noir amber: tense, cinematic | #0b0b0d | #1c1b1f | #e9e4da | #e39b2d | #7b8794 | 15.5 / 8.4 / 5.4 |
| candy pop: playful, young | #ffe3ee | #ffc7dc | #2a1236 | #7a1fa2 | #00786e | 14.1 / 6.9 / 4.5 |
| luxury ivory: refined | #16130f | #2a241c | #efe6d2 | #c9a45c | #8d8271 | 14.9 / 7.9 / 4.9 |

Accents on the **second** ground lose contrast: measure before putting text
there.

## Choosing

| The brief sounds like | Start with |
|---|---|
| product, software, data | night signal, paper editorial |
| explainer, news, report | paper editorial, cold dawn |
| food, home, community | sunday morning |
| environment, health, finance trust | deep forest |
| music, game, launch party | neon arcade (only if neon is asked: it is the look a lazy model picks for everything) |
| sale, event, manifesto | poster riot |
| memory, loss, slow story | cold dawn, luxury ivory |
| thriller, night, mystery | noir amber |

## Using one

```python
# palette.py
GROUND, SECOND, INK = "#0e1726", "#1d2b45", "#f2efe8"
ACCENT, SUPPORT = "#ffb454", "#5fd0c5"
```

Import these names in every shot and in `setup()` paintings. A hex typed
inline in a shot is how a palette drifts.

## Light and chapters

- A gradient ground stays within one hue family and a small value range
  (ground to second), so text contrast holds from top to bottom.
- A second chapter may swap ground and ink (night to paper): the swap is
  itself an event, on a bar line, but count it for flashing
  ([flashing.md](flashing.md)).

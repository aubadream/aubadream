# Traps of the engine

- In a `say` item's `ipa`, a dot starts a new word and `'` means stress.
- Without `language: fr-FR`, French `p t k` get English aspiration and the
  group-final accent is lost.
- One written `ˈ` in a French breath group turns the automatic final
  accent off: mark every group's last vowel, the last one included.
- Peak `0.750` means the engine's own limiter is working, silently.
- The same input gives the same samples, every time.

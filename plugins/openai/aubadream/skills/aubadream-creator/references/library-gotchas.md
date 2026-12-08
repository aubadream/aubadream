# Gotchas of the library, the CLI and the storage

- Every CLI answer is JSON on stdout; errors go to stderr (exit 1). A
  422 on a closed value lists every known value: read it, never guess.
- To reuse one element (a character's hair, a biome's snow), search
  parts, not dreams: `aubadream dreams parts --name character.hairs`.
  Part names are `<type>.<name>`, broadest word first; `character.eye`
  finds `character.eye_left` but not `character.eyes`: read the names in
  use in `dreams vocabulary --type <type>` (`parts`).
- To move a dream (a walk, a write-on, a stamp landing), look for an
  animation first: `aubadream animations list --type walk-cycle`; its
  shot imports the dream and moves its parts ([library.md](library.md)).
- `dreams list` returns each dream's code (up to 256 KiB): browse with
  `--no-code` and a small `--limit`; `dreams get <id> --code-out <file>`.
- The classification lists (types, traits, styles, emotions...) are the
  server's and change: read `aubadream dreams vocabulary` in the session,
  never from memory. Dream styles (`anime`, `ukiyo-e`) are a closed list;
  style facets (`medium=ink wash`) are free words: two different things.
- Buckets, identities and keys are the operator's: never create, delete
  or re-quota them unasked. `storage objects put` to an unknown bucket
  silently creates it: upload with `scripts/upload.sh`, which refuses.
  Deleting a dream deletes all its versions (its files stay).

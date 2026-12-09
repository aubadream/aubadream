# Gotchas of the library and the CLI

- Every CLI answer is JSON on stdout; errors go to stderr (exit 1). A
  422 on a closed value lists every known value: read it, never guess.
- To reuse one element (a character's hair, a biome's snow), search
  parts, not dreams: `aubadream dreams parts --name character.hairs`.
  Part names are `<type>.<name>`, broadest word first; `character.eye`
  finds `character.eye_left` but not `character.eyes`: read the names in
  use in `dreams vocabulary --type <type>` (`parts`). A plain word
  (`lantern`) is not a part name: search it with `--q lantern`.
- To move a dream (a walk, a write-on, a stamp landing), look for an
  animation first: `aubadream animations list --type walk-cycle`; its
  shot imports the dream and moves its parts ([library.md](library.md)).
- Lists carry cards, not code: retrieve the one you choose with
  `dreams get` ([recipes.md](recipes.md)). Keep `--no-code` and a small
  `--limit` anyway.
- The classification lists (types, traits, styles, emotions...) are the
  server's and change: read `aubadream dreams vocabulary` in the session,
  never from memory. Styles (`anime`, `ukiyo-e`) are a closed list: a
  word it lacks (`ghibli`) is refused, map it onto the nearest one.
- **Fonts.** Many dreams draw text with cairo in fonts a Windows machine
  has (Segoe UI, Segoe Print, Bahnschrift, Consolas, Georgia, Impact). On
  Linux or macOS cairo draws a fallback without an error, and the look is
  lost. When adapting such a dream elsewhere, list the fonts the machine
  has (`fc-list : family` on Linux, Font Book on macOS) and change each
  `select_font_face` to the closest one; check a `still` of the text.
- A dream is inspiration written for its own picture: its numbers,
  names and layout are a start, never the film's last word.

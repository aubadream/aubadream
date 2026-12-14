# The local MCP server

`aubadream mcp` serves the CLI as MCP tools over stdio, on the user's
machine: an agent with it connected needs no shell to make a whole film.
It needs no shell: its tools run the Python, the renders and the voice. It
is started by the agent's client, from either:

- `aubadream mcp`, when the CLI is installed;
- `uvx aubadream-mcp`, with nothing installed: PyPI's
  package downloads the binaries of its own version once and runs the
  server with its own Python, which has the package.

It signs in like the CLI: the user runs `aubadream login` in their
terminal (through uvx: `uvx aubadream-mcp login`), once, and the server
reuses that sign-in. Never ask for a password or a token, and never type
one yourself.

Start with `status`, then `guide`: without a path it lists the skills'
files, with one it answers the file (`aubadream-creator/SKILL.md`, then
every reference it marks mandatory). The references speak of CLI commands;
each has its tool:

| CLI or shell | Tool |
|---|---|
| `aubadream health`, `auth status` | `status` (also the Python, its package version, the voice, the working directory) |
| `styles list` | `list_styles` |
| `dreams vocabulary --type T` | `dream_vocabulary` (`type`) |
| `dreams list ... --no-code` | `list_dreams` (the same filters; a card per dream, never its code; 10 a page) |
| `dreams parts ... --download dir` | `list_parts` (`download`) |
| `dreams get <id> --code-out f --voice-out v` | `get_dream` (`code_out`, `voice_out`; the dream in `item`, the files in `wrote`) |
| `dreams versions <id>` | `dream_versions` |
| `animations vocabulary / list / get` | `animation_vocabulary`, `list_animations`, `get_animation` (`code_out`) |
| `storage objects get <bucket> <key> --out f` | `download` (`bucket`, `key`, `out`) |
| `midi write / click / instruments` | `midi_write` (`song`, `out`), `midi_click`, `midi_instruments` |
| `aubadream-voice <args>` | `voice` (`args`, `input` on its stdin for `-`) |
| `python -m aubadream new / info / still / look / check / events / render / master` | `film_new`, `film_info`, `film_still`, `film_look`, `film_check`, `film_events`, `film_render`, `film_master` |
| any other Python (`python -m aubadream.rig`, `aubadream.anatomy`, a script) | `run_python` (one of `code`, `file`, `module`; `args`) |
| opening a PNG | `view_image` |

## Paths and folders

Every tool that reads or writes files takes `folder`: relative paths start
there, else in the server's working directory (`status` says which). Give
the film's folder to every film tool, and as `folder` to `get_dream` so
`code_out: dreams/<name>.py` lands in the film.

## What comes back

- `film_still` and `film_look` write the PNG and show it in the answer:
  look at it, as [look-render.md](look-render.md) asks.
- `film_info`, `film_still`, `film_look`, `film_check`, `film_render` and
  `film_master` take `format: "9x16"`; `film_still` also `window`, `no_hud` and `zones`,
  `film_look` `zones` ([view.md](view.md)).
- A program run (`film_*`, `voice`, `run_python`) answers `exit`,
  `stdout`, `stderr` (their last 24 KB) and `seconds`. A non-zero exit is
  an answer, not a failure of the tool: read `stderr`. `film_check` exits 1
  on a fault.
- `film_render` prints its progress and report on stderr: exit 0 is a
  success.
- `run_python` runs `code` as `python -` in `folder`, so the film's
  modules import; it stops after `seconds` (600). `film_render` stops after
  `minutes` (120).

One render at a time on the machine ([look-render.md](look-render.md)).

# The skill's scripts

Bash calling the `aubadream` CLI, relative to this skill's folder: call
them by that path from the user's folder (`bash <this skill>/scripts/upload.sh
...`), so the film's paths stay relative to where the user works.

- `scripts/health.sh`: the CLI's version, the server it talks to, its
  health, how this machine is signed in (exit 3: not signed in, the user
  runs `aubadream login`).
- `scripts/fetch-dream.sh <id> <film-dir> <name> [version]`: writes the
  dream's code to `<film-dir>/dreams/<name>.py` (`dreams/` must exist; it
  adds `__init__.py`), prints the dream's JSON; version 0 is the latest.
- `scripts/upload.sh <bucket> <prefix> <file>...`: uploads each file to
  `<prefix>/<file name>`, prints the `{"bucket", "key"}` refs a dream's
  JSON takes. Refuses an unknown bucket and a key that already exists.

Each prints its usage when called without arguments.

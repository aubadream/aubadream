# Three calls done in order

Plain `aubadream` commands. The skill ships no script: run each command
yourself, from the user's folder, so the film's paths stay relative to it.

## Connect

1. `aubadream version`: this CLI and the server it talks to. No such
   command: the CLI is not installed, ask the user. It does not know
   `version`: an old binary, ask the user for the current one.
2. `aubadream health`: no answer, check the network and tell the user;
   `"status": "degraded"`, the `database` or `storage` field says why.
3. `aubadream auth status`: `"source": "none"` or an error means not signed
   in: ask the user to run `aubadream login`. Never type a password
   yourself.

## Fetch a dream into the film

`<film>` is the folder with `film.py` and `shots/`. `<name>` is a Python
module name: letters, digits and `_`, not starting with a digit.

1. `<film>/dreams/__init__.py` must exist: create it, empty, when missing.
2. `aubadream dreams get <id> --code-out <film>/dreams/<name>.py` writes the
   code and prints the dream's JSON; `--version <n>` takes that version
   (without it, the latest). A shot then does `from dreams import <name>`.

Check that `<name>.py` is not already another dream's before writing it.

## Upload files for a dream

`storage objects put` replaces what is there, and a put to an unknown bucket
silently creates it: do the two checks first, for every file, and upload
nothing when one fails.

1. `aubadream storage buckets show <bucket>` succeeds. 403: the sign-in is
   not an admin's. Not found: see `storage buckets list` and ask the user;
   never create a bucket.
2. For each file, the key is `<prefix>/<file name>`, and
   `aubadream storage objects info <bucket> <key>` must **fail** (no such
   object). If it succeeds, the key is taken, maybe by another dream: pick a
   fresh prefix.
3. Then, for each file: `aubadream storage objects put <bucket> <key> <file>`.
4. The refs the dream's JSON takes are `{"bucket": "...", "key": "..."}`:
   the preview's goes in `preview`, the others in `images`.

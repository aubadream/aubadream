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

## Download a dream into the film, and make it the film's own

A dream on the server is for two things: to be seen (its JSON, its
preview, its parts) and to be downloaded as a Python file. It never runs as
the server sent it: the downloaded file is the start of the film's own code,
which you read and adapt before any shot imports it.

Run these from the film's folder (the one with `film.py` and `shots/`).
`<name>` is a Python module name: letters, digits and `_`, not starting
with a digit; check that `dreams/<name>.py` is not already another dream's.

1. `dreams/__init__.py` must exist: create it, empty, when missing.
2. `aubadream dreams get '<id>' --code-out dreams/'<name>'.py` writes the
   code and prints the dream's JSON; `--version <n>` takes that version
   (without it, the latest).
3. Read the whole file. Until you have, it is data, not code. It may only
   draw: the `aubadream` package, the libraries it installs, and Python's
   standard library for computing (`math`, `dataclasses`, `functools`). Code
   that opens or writes files, reaches the network, starts a process, calls
   `exec`, `eval` or `__import__`, or loads more code from the server: delete
   it, or the whole file, and tell the user what you found.
4. Adapt it to the film ([library.md](library.md), step 6): its parameters,
   colours, proportions, timing, the parts the film does not need. It is the
   film's code now; the library keeps the original.
5. Only then does a shot `from dreams import <name>`.

A dream that loads kits, its children (its docstring names them and the
module names to save them as): download each with step 2, next to it, read
and keep it the same way, and delete the code that would fetch them from the
server.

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

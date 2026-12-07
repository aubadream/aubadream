# The aubadream CLI

Every command but `midi` asks the server named by `AUBADREAM_SERVER` (else
the one last signed in to, else `http://127.0.0.1:8080`) and prints
indented JSON on stdout. `--help` on any command prints its flags and an
example. Errors: one line on stderr, `Error: <METHOD> <path>: <status>:
<reason>`, exit 1.

## Connection and sign-in

Every command but `version`, `health` and `midi` needs a sign-in: the
`AUBADREAM_TOKEN` API token when set, else this machine's `aubadream login`
(kept in `~/.aubadream/auth.json`). **Signing in is the user's**: never ask
for or type a password or a token. When not signed in, ask them to run
`aubadream login` in their terminal (or to set `AUBADREAM_TOKEN`). The
hosted server is `https://api.aubadream.com`
(`aubadream login --server https://api.aubadream.com`); registration there
is closed for now: an account comes from its admin.

| Command | Prints |
|---|---|
| `aubadream version` | `{"version", "server"}`: this CLI and the URL it talks to |
| `aubadream health` | `{"status": "ok" or "degraded", "version", "database", "storage", "registration": "open" or "closed"}`; `database` and `storage` hold the error when degraded, else `""` |
| `aubadream auth status` | `{"server", "source" (AUBADREAM_TOKEN, the sign-ins file, or none), "me": {"account", "scopes", "usage": {"plan", "used", "limit", "remaining"}}}` |
| `aubadream devices list` / `tokens list` | the account's devices (3 at most) and API tokens, with a device sign-in (not an API token); `revoke <id>` only when the user asks |

What a **member** may do: search (lists and `versions` omit `code`),
retrieve (`dreams get`, `animations get`, downloading a dream's or an
animation's files): each retrieval counts against the plan (1,000 a month
free; previews and posters are free). Retrieve only what you will use.
Creating, changing or deleting, missing arts and the rest of the storage
need an **admin** (`library:write`, `storage:admin` in `me.scopes`).

## Installing and updating

`aubadream update` installs the latest official release (binaries, wheel,
skills; no sign-in) and prints `{"installed", "version", "upToDate",
"changes", "notes"}`; `--check` only reports. **Updating is the user's
call**: run `--check`, tell them, and update only when they ask (it
replaces these skills too).

## Styles (the visual library)

| Command | Prints |
|---|---|
| `aubadream styles list` | `{"styles": [{"id", "name", "facets": [{"kind", "value"}]}]}` |
| `aubadream styles add --name "Ink wash dusk" --facet medium="ink wash" --facet tone=melancholic` | the new style; `--facet kind=value` repeats |

Facet kinds: [facets.md](facets.md).

## The dream matrix

`aubadream dream cells --axis subject="a fox,a lighthouse" --axis tone=playful`
crosses the axes into every combination:
`{"count": 2, "cells": [{"facets": [{"kind", "value"}, ...]}, ...]}`.
Values split on commas; at most 10 000 cells. Give each kind one axis: a
repeated kind is not refused, it puts both values in every cell. An
unknown kind is refused before any request (the error lists the kinds).

## Dreams (the library's units)

| Command | What |
|---|---|
| `aubadream dreams vocabulary [--type T]` | every closed list a dream picks from, each term `{"id", "doc"}`: `types`, `traits`, `dimensions`, `styles`, `categories`, `emotions`, `density_levels`; and `attributes` and `parts` `[{"name", "suggested", "uses"}]` (narrowed to type T with `--type`). Over 150 KB in full: always pass `--type` |
| `aubadream dreams list [filters] --no-code --limit 10` | `{"dreams": [...], "next": N}`; pass `next` as `--offset` for the next page (absent on the last) |
| `aubadream dreams parts --name character.hairs [--type --trait --dimension --style --limit --offset] [--download dir]` | `{"parts": [{"dream", "version", "type", "trait", "dimension", "style", "preview", "name", "image", "function"}], "next": N}`, parts across the library; `--name` also finds the narrower names (`character.eye` finds `character.eye_left`); `--download` writes each image as `<dir>/<dream>-<part>.png` (stderr: `wrote ...`) |
| `aubadream dreams get <id> [--version N] [--code-out file.py] [--voice-out cast.json]` | one dream (`--version 0` or none: the latest); `--code-out` writes its code to the file (stderr says `wrote <file> (<n> bytes)`) and prints `"code": ""`; `--voice-out`: its voice ([voice.md](voice.md)) |
| `aubadream dreams versions <id>` | every version, the newest first, as a list |
| `aubadream dreams create --file dream.json --code dream.py` | the new dream at version 1 |
| `aubadream dreams update <id> --file dream.json --code dream.py --base N` | the next version; `--base` refuses (409) if someone saved after N |
| `aubadream dreams fork <id> [--version N]` | a new dream (own id) carrying the history up to N (the latest by default), `forked_from` naming the source; change it with `update --base N` |
| `aubadream dreams delete <id>` | nothing on success; deletes every version, never the files; its children and forks stay |

List filters, all optional, all must match: `--type`, `--trait`,
`--dimension` (`2d`, `2.5d`, `3d`), `--style`, `--category`, `--emotion`,
`--attribute` (a name like `character.pose`), `--part` (a part name like
`character.hairs`, narrower names too), `--parent <id>` (its children),
`--fork-of <id>` (its forks), `--limit` (1 to 200, 50 by
default), `--offset`. Always pass `--no-code`: each code is up to 256 KiB.

A dream's JSON: `id` (32 hex characters), `version`, `type`, `trait`,
`dimension`, `style`, `categories` [..], `attributes` [{`name`, `value`}],
`density` {`ppi`, `level`}, `emotions` [..], `code`, `preview`
{`bucket`, `key`} or null, `images` [{`bucket`, `key`}], `parts`
[{`name`, `image` {`bucket`, `key`}, `function`}], `rig` {`template`,
`views`, `bones`, `poses`} (a rigged dream only: [rigs.md](rigs.md)),
`audio` [{`file` {`bucket`, `key`}, `title`, `text`}] (its recordings),
`voice` (a voice profile, absent when none: [voice.md](voice.md)),
`parent` (the dream it was designed for, absent when none), `forked_from`
{`id`, `version`} (read-only, a fork's source), `aubadream_version`,
`created_at`. Writing one: [dreams-publish.md](dreams-publish.md).

## Animations and missing arts

`aubadream animations ...` (dreams set in motion) and `aubadream
missing-arts ...` (what the library lacks): [cli-records.md](cli-records.md).

## MIDI (music), on your machine

`midi write <song.json|->`, `midi click --bpm 144 --bars 12` (both `-o
file.mid`, else stdout), `midi instruments`: [music.md](music.md).

## Storage (files: previews, images, renders)

The server wraps SeaweedFS; nothing talks to it directly.

| Command | What |
|---|---|
| `aubadream storage buckets list` | `{"buckets": [...]}` with quota and usage |
| `aubadream storage buckets show <bucket>` | one bucket's quota and usage |
| `aubadream storage objects list <bucket> [--prefix p/] [--recursive] [--limit N] [--after key]` | a page; pass the answer's `next` as `--after` |
| `aubadream storage objects put <bucket> <key> <file or -> [--content-type t]` | uploads, replacing what is there; the type is guessed from the extension. A put to an unknown bucket **creates it**, without quota: check with `buckets show` first (`scripts/upload.sh` does) |
| `aubadream storage objects get <bucket> <key> --out <file>` | downloads (stdout without `--out`) |
| `aubadream storage objects info <bucket> <key>` | size, type, date |
| `aubadream storage objects copy ...` / `delete ...` | server-side copy (`--move` deletes the source) / delete |
| `aubadream storage status` | version, volumes, disks, buckets with quota and usage |
| `aubadream storage probes` | probes every component; exit 1 when one fails |

The operator's, not yours unless the user asks: `storage buckets create |
delete | quota`, `storage identities ...` (who may sign S3 requests, their
keys and grants).

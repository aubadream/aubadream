# The aubadream CLI

Every command here but `midi` asks `https://api.aubadream.com`: there is
no server to choose. It prints
indented JSON on stdout. `--help` on any command prints its flags and an
example. Errors: one line on stderr, `Error: <METHOD> <path>: <status>:
<reason>`, exit 1.

## Connection and sign-in

Every command but `version`, `health` and `midi` needs a sign-in:
this machine's `aubadream login`. **Signing in is the user's**: never ask
for or type a password. When not signed in, ask them to run
`aubadream login` in their terminal.
An account is made by the user at https://aubadream.com/start.

| Command | Prints |
|---|---|
| `aubadream version` | `{"version", "server"}`: this CLI and the URL it talks to |
| `aubadream health` | `{"status": "ok" or "degraded", "version", "database", "storage", "registration": "open" or "closed"}`; `database` and `storage` say `ok`, or the error when degraded; `version` is the server's |
| `aubadream auth status` | `{"server", "source" (how this machine is signed in, or none), "me": {"account", "scopes", "usage": {"plan", "used", "limit", "remaining"}}}` |
| `aubadream devices list` / `tokens list` | the account's devices (3 at most) and API tokens, with a device sign-in (not an API token); `revoke <id>` only when the user asks |

What the user's account does: search (lists and `versions` carry no
`code`) and retrieve (`dreams get`, `animations get`, downloading a
dream's or an animation's files): each retrieval counts against the plan
(1,000 a month free; previews and posters are free). Retrieve only what
you will use. The library is read only: nothing here writes to it.

## Installing and updating

The user's, from Aubadream's install page: [install.md](install.md). Never
run an install or an update yourself.

## Styles

| Command | Prints |
|---|---|
| `aubadream styles list` | `{"styles": [{"id", "doc", "dreams", "example"}], "dreams"}`: every style of the vocabulary, how many dreams of the library are drawn in it and the newest of them with a preview (`example`, absent when none), the most used first; `dreams` the whole library |

A style's `id` is what `dreams list --style` and a dream's `style` take.

## Dreams (the library's units)

| Command | What |
|---|---|
| `aubadream dreams vocabulary [--type T]` | every closed list a dream picks from, each term `{"id", "doc"}`: `types`, `traits`, `dimensions`, `styles`, `categories`, `emotions`, `density_levels`; and `attributes` and `parts` `[{"name", "suggested", "uses"}]` (narrowed to type T with `--type`). Over 150 KB in full: always pass `--type` |
| `aubadream dreams list [filters] --no-code --limit 10` | `{"dreams": [...], "next": N}`; give `next` as `--offset` for the next page (absent on the last) |
| `aubadream dreams parts --name character.hairs [--type --trait --dimension --style --limit --offset] [--download dir]` | `{"parts": [{"dream", "version", "type", "trait", "dimension", "style", "preview", "name", "image", "function"}], "next": N}`, parts across the library; `--name` also finds the narrower names (`character.eye` finds `character.eye_left`); `--download` writes each image as `<dir>/<dream>-<part>.png` (stderr: `wrote ...`) |
| `aubadream dreams get <id> [--version N] [--code-out file.py] [--voice-out cast.json]` | one dream (`--version 0` or none: the latest); `--code-out` writes its code to the file (stderr says `wrote <file> (<n> bytes)`) and prints `"code": ""`; `--voice-out`: its voice ([voice.md](voice.md)) |
| `aubadream dreams versions <id>` | every version, the newest first, as a list |

List filters, all optional, all must match: `--q` (words, each matching
an attribute, a part name, the type, style, a category or an emotion),
`--type`, `--trait`,
`--dimension` (`2d`, `2.5d`, `3d`), `--style`, `--category`, `--emotion`,
`--attribute` (a name like `character.pose`), `--part` (a part name like
`character.hairs`, narrower names too), `--parent <id>` (its children),
`--fork-of <id>` (its forks), `--limit` (1 to 200, 50 by
default), `--offset`. Always add `--no-code`: each code is up to 256 KiB.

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
`created_at`.

## Animations (dreams set in motion)

| Command | What |
|---|---|
| `aubadream animations vocabulary` | `{"families", "types", "timings"}`: each type with its `family`, `doc`, `fits` (the dream types it suits; absent: all) and `uses` |
| `aubadream animations list [--dream --type --family --timing --limit --offset]` | `{"items": [...], "total": N, "next": N}`, the newest first; `next` absent on the last page |
| `aubadream animations get <id>` | one animation, its code included (a retrieval) |

An animation's JSON: `id`, `dream` {`id`, `version`}, `type`, `family`,
`timing`, `loop`, `title`, `brief` (how it moves, in frames), `moves`
(the dream's part names it moves), `code` (a shot that does `import
dream`: [film.md](film.md), "A library animation"), `frames`, `fps`,
`width`, `height`, `video`, `poster`, `sheet` (each {`bucket`, `key`}),
`aubadream_version`, `created_at`, `updated_at`.

## MIDI (music), on your machine

`midi write <song.json|->`, `midi click --bpm 144 --bars 12` (both `-o
file.mid`, else stdout), `midi instruments`: [music.md](music.md).

## A dream's files

`aubadream storage objects get '<bucket>' '<key>' --out <folder>/<file>` downloads a
file a dream or an animation names (`preview`, `images`, a part's
`image`, `audio`, `video`, `poster`, `sheet`): the `bucket` and `key`
come from its JSON, the folder and file name from you.

## The local MCP server

`aubadream mcp` serves these commands, the film's Python and the voice as
MCP tools over stdio, started by an agent's client, never by hand:
[local-mcp.md](local-mcp.md).

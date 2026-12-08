# The CLI: animations and missing arts

Same conventions as [cli.md](cli.md): JSON on stdout, errors on stderr.

## Animations (dreams set in motion)

| Command | What |
|---|---|
| `aubadream animations vocabulary` | `{"families", "types", "timings"}`: each type with its `family`, `doc`, `fits` (the dream types it suits; absent: all) and `uses` |
| `aubadream animations list [--dream --type --family --timing --run --limit --offset]` | `{"items": [...], "total": N, "next": N}`, the newest first; `next` is 0 on the last page |
| `aubadream animations get <id>` | one animation |
| `aubadream animations create --file a.json` / `update <id> --file a.json` / `delete <id>` | record (the video uploaded first), replace, delete (files stay) |

An animation's JSON: `id`, `dream` {`id`, `version`}, `type`, `family`,
`timing`, `loop`, `title`, `brief` (how it moves, in frames), `moves`
(the dream's part names it moves), `code` (the shot; `import dream`),
`frames`, `fps`, `width`, `height`, `video`, `poster`, `sheet` (each
{`bucket`, `key`}), `aubadream_version`, `source` {`run`, `model`},
`created_at`, `updated_at`. `animations create --help` shows the file.

## Missing arts (what the library lacks)

A gap the dream factory found in a video it studied, or one written by
hand: a term a closed list lacks (`kind` `vocabulary`), a family of terms
(`classification`), a dream the library lacks (`art`). Read them before
improvising: what you need may be known as missing, maybe filled since.

| Command | What |
|---|---|
| `aubadream missing-arts list [--kind --status --type --run --parent --limit --offset]` | `{"items": [...], "total": N, "next": N}`, the highest `priority` (1 to 5) first; `--status` `open`, `filled` or `dismissed`; `--type` a dream type the gap pins; `next` is 0 on the last page |
| `aubadream missing-arts show <id>` | one gap |

A gap's JSON: `id`, `kind`, `title`, `brief` (the technique, never a
work), `term` {`axis`, `id`, `doc`, `family`, `members`} or absent, `pin`
{axis: [values]} (the corner of the matrix a dream filling it lives in),
`attributes`, `parts`, `references` [{`image`, `at`, `note`}], `moments`
[{`at`, `note`}], `priority`, `source` {`video` (absent for a run's
suggestion), `run`, `model`}, `parent` (a child's: the dream it is for),
`status`, `fills` [{`run`, `dream`, `at`}] (the dreams published for it:
fetch them with `dreams get`), `waiting` (pinned values the vocabulary
lacks yet, `axis=value`), `runnable`, `created_at`, `updated_at`.
`create`, `update`, `status` and `delete` are the factory's and the
owner's.

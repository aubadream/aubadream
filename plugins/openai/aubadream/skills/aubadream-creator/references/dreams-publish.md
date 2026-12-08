# Publishing a dream

Publish when you made something the library lacks (a character, an
effect, a transition...) and the user agrees: the library grows from what
agents make. The server validates everything; read its errors. Publishing
needs an admin's sign-in or API token (`library:write`, `storage:admin`:
`aubadream auth status`); for a member, offer the module and preview to the
user instead.

**Create, fork or update?** Create a new dream, unless the module came
from a library dream (its docstring names the id: [library.md](library.md)).
Then update it when the user says your change improves that dream
itself; fork it when your change makes another dream from it (the same
fox in another pose, another palette), which leaves the source untouched.

## Steps

1. Read the vocabulary for the type: `aubadream dreams vocabulary --type
   effect`. Pick each closed value from it, and reuse its attribute names
   (`suggested` ones first, then those with `uses` > 0) before inventing.
2. Make the code a module of the dream's own functions (`layer(f, ...)`,
   `paint(seed=...)`, `parts(...)`) built on the `aubadream` package, with
   a docstring saying what it draws and whether it is called in `setup()`
   or `frame(f)`. No film, no Shot: the module a shot imports. Up to
   256 KiB.
3. Make a preview: a 512x512 PNG, JPEG or GIF of the dream at its best
   frame. Draw it from a `still` (opencv is in the film's venv to crop and
   resize), or ask the user for one. Any other size is refused.
4. Upload the preview and the images:
   `bash scripts/upload.sh dreams <prefix> preview.png 0001.png 0002.png`
   prints the refs: the first (the preview) goes in `preview`, the
   others in `images`; never the preview in both. Pick a fresh prefix
   (`effects/beam-gold`); the script refuses a key that already exists,
   so another dream's files are never overwritten. The bucket must
   exist (`aubadream storage buckets list`); if none fits, ask the user:
   buckets are the operator's.
5. Write `dream.json` (the JSON of `aubadream dreams create --help`):

| Key | Rule |
|---|---|
| `type` | one of the vocabulary's types |
| `trait` | its line work: one trait. Every type needs one, sounds and effects too (the owner's rule): take the term whose `doc` is closest |
| `dimension` | `2d`, `2.5d` or `3d` |
| `style` | one of the vocabulary's styles |
| `categories` | 1 or more, distinct |
| `emotions` | 1 or more, distinct; `["neutral"]` for none on purpose |
| `attributes` | 1 or more `{"name": "<type>.<name>", "value"}`; the name starts with the dream's own type; a value is 1 to 200 bytes |
| `density` | `{"ppi": 1 to 10000, "level": one of the density levels}`: `level` how full the frame is; `ppi` the detail of its drawing (for a procedural dream, the detail of its preview). Unsure: ask the user |
| `preview` | optional: `{"bucket", "key"}` of the uploaded preview |
| `images` | optional: `[{"bucket", "key"}, ...]`, each already uploaded |
| `parts` | optional: `[{"name": "<type>.<name>", "image": {"bucket", "key"}, "function": "draw_<name>"}, ...]`, back to front: each element drawn alone (a PNG, transparent around it, uploaded like the images), named from the vocabulary's `parts` (`suggested` and `uses` > 0) first, snake_case, broadest word first (`character.eye_left`), each name once; `function` the code's function drawing it. Agents search the library by these names |
| `aubadream_version` | the package version the code was tested with: `ad.version()` in the film's venv (`0.1.0-dev`). Left out, the CLI writes its own version, which may differ |
| `rig` | optional, for a dream made to be animated: `{"template": "humanoid" or "free", "views": [front, three_quarter, side, back], "bones": [{"part", "parent", "variants"}], "poses": ["<view>.<name>"]}`: each bone one of `parts`, parents before children, one root (no `parent`) |
| `audio` | optional: up to 40 recordings `[{"file": {"bucket", "key"}, "title", "text"}]` (.mp3, .wav, .flac, .ogg), each uploaded first; `title` required |
| `voice` | optional: a voice's definition ([voice.md](voice.md), "Library voices") |

   Required: every key above but `preview`, `images`, `parts`, `rig`,
   `audio`, `voice` and `aubadream_version`. When the
   vocabulary suggests no attribute that fits, name one yourself,
   `<type>.<what it says>` (`effect.shape` = `ring`). Unknown keys are
   refused. Give the code with `--code dream.py` rather than a `code`
   key: the file replaces it, unescaped.
6. Create: `aubadream dreams create --file dream.json --code dream.py`.
   The answer is the dream with its `id` and `version` 1: give the id to
   the user.

## Updating

`aubadream dreams update <id> --file dream.json --code dream.py --base <N>`
with N the version you started from (from `dreams get`). The whole dream
is given again: every field, not a patch. A 409 means someone saved a
newer version: read it (`dreams get <id>`), merge, update with its
version as the base. Every version is kept; nothing is lost.

## Forking

`aubadream dreams fork <id> [--version N]` makes the fork, in git's
sense: a new id whose versions 1 to N are the source's history (their
numbers and dates), its latest N, `forked_from` naming the source on
every version. Then save your change as its next version:
`aubadream dreams update <fork id> --file dream.json --code dream.py
--base N`. A dream's forks: `aubadream dreams list --fork-of <id>`.

## A child: designed for another dream

A piece made for a dream, yet whole and usable anywhere (the necklace a
character wears, the sword it holds), is a dream of its own whose
`parent` is that dream's id: `"parent": "<id>"` in `dream.json`. Draw it
alone, whole (the part the body hides too), in the parent's trait,
dimension and style. One parent at most; the server refuses a parent not
in the library or a loop. A dream's children: `aubadream dreams list
--parent <id>`; the library's suggested children are missing arts with a
`parent` (`aubadream missing-arts list --parent <id>`).

## Checking what you published

`aubadream dreams get <id> --code-out check.py` and compare; then
`aubadream dreams list --type <type> --no-code --limit 5` to see it among
its kind.

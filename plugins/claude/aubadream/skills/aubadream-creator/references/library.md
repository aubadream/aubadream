# Finding what to imitate

The library has two kinds of examples. Search both, styles first.

| | A style | A dream |
|---|---|---|
| What | a named look, classified by free-word facets | one generated unit (a character, a transition, a grain...) with the Python code that draws it |
| Classified by | facets: subject, medium, palette, tone, light, framing, motion, era ([facets.md](facets.md)) | closed lists from the server: type, trait, dimension, style, categories, emotions, density; open attributes |
| Read with | `aubadream styles list` | `aubadream dreams vocabulary`, `dreams list`, `dreams get` |
| You take | its facets, as the brief of your shots | its code, imported by your shots |

## Procedure

1. Read the vocabulary once per session, for the types you need:
   `aubadream dreams vocabulary --type character`. Each term has a `doc`:
   map the user's words onto the server's ids (a "watercolour fox" is type
   `animal`, style `watercolor`). Never use a term the vocabulary lacks.
2. List the styles: `aubadream styles list`. Keep those whose facets match
   the brief; name them to the user with the reason.
3. Search dreams from narrow to wide: start with every filter that the
   brief fixes, then drop the least important one at a time until you get
   results.
   `aubadream dreams list --type animal --style watercolor --emotion curiosity --no-code --limit 10`
4. Compare the candidates on their classification (and their preview:
   `aubadream storage objects get <bucket> <key> --out preview.png`, then
   open the PNG). Keep the closest one per element of the film.
5. Download each kept dream into the film, then read it before anything
   imports it: `aubadream dreams get '<id>' --code-out dreams/'<name>'.py`
   from the film's folder ([recipes.md](recipes.md)).
6. Adapt it, do not rewrite it: change its parameters, colours, timing.
   Note the dream's `id` and `version` in the shot's docstring and in the
   first line of the fetched module's docstring, so the film says what it
   imitates and a later publish knows its origin.
7. If a dream's `aubadream_version` differs from `ad.version()`, it may
   use a verb that changed: run `info` and a `still` at once; the error
   names what to adapt.

## Searching by part

When the film needs one element, not a whole dream (a character's hair,
eyes, an outfit; a biome's snow), search the parts across the library:

1. The part names in use: `aubadream dreams vocabulary --type character`,
   its `parts` (`{"name", "suggested", "uses"}`; `uses` > 0 are found).
   A name is `<type>.<name>`, broadest word first (`character.eye_left`).
2. `aubadream dreams parts --name character.hairs --style anime --limit 10`:
   each answer is one part, `{"dream", "version", "type", "trait",
   "dimension", "style", "preview", "name", "image", "function"}`. A name
   also finds the narrower ones: `character.eye` finds `eye_left` and
   `eye_right` (not `eyes`: another word).
3. Look at them: add `--download parts/` (writes `<dream>-<part>.png`
   each), open the PNGs, keep the closest.
4. Take its dream's code into the film ([recipes.md](recipes.md)),
   then use only its `function` (`draw_hairs_back(size)`, an RGBA uint8
   array, straight alpha) and the helpers it calls. In `setup()`:
   `ad.cache("hairs", lambda: ad.piece(hair.draw_hairs_back(900)))`
   (`ad.piece` makes it the kit's premultiplied layer), then pose it in
   `frame(f)` (`plate.pose`, [kit.md](kit.md)).

`aubadream dreams list --part character.hairs` lists the whole dreams
that have the part.

## Animations: dreams set in motion

An animation is a dream at one version set in motion: a shot (`class
Shot`) that imports the dream's code as `dream` and moves its parts,
classified by a `type` of a closed list grouped in families (entrance,
exit, emphasis, idle, cycle, acting, secondary, transform, camera, fx)
and a `timing` (ones, twos...). Before animating a dream yourself, look
for how the library already moves one like it:

1. `aubadream animations vocabulary`: the families, the types (`doc`, the
   dream types each suits, `uses`), the timings.
2. `aubadream animations list --family cycle` or `--type walk-cycle`, or
   `--dream <id>` for one dream's animations. Each has a `brief` (the
   beats in frames, the eases, what leads and follows) and a `video`.
3. Start from one: download its dream at its `dream.version`
   (`--version`, [recipes.md](recipes.md)), read the animation's `code`,
   and write your shot in `shots/` from it, importing that module
   (`from dreams import hero as dream`) and adapting its keys.

When nothing matches, check what the library is known to lack:
`aubadream missing-arts list --type effect --status open` (gaps the dream
factory will fill; a `filled` one names its dreams in `fills`). Then say
so to the user before improvising, and propose to publish what you make
as a new dream ([dreams-publish.md](dreams-publish.md)).

## Reading a dream

What its `code`, `attributes`, `images`, `parts`, `rig`, `audio` and the
`shader` and `interface` types give you: [library-reading.md](library-reading.md).

## From Python

Inside a film the package reads the same library:
`ad.styles()`, `ad.dream_vocabulary(dream_type)`,
`ad.dreams(dream_type, style, emotion, part, parent, fork_of, limit,
offset)` (only these six filters: `parent` lists a dream's children,
`fork_of` its forks), `ad.dream(id, version)` (its `.code`, `.parts`,
`.rig` or None, `.audio`, `.voice` or None, `.parent` id or "",
`.forked_from` `DreamRef(id, version)` or None) and
`ad.parts(name, dream_type, style, limit, offset)` (`.parts`, each with
`.dream` and `.part.function`). They raise
`aubadream.Error` with the server's answer when a call fails.

## Planning variations

To explore, never ask for "something creative": cross explicit axes and
pick cells. `aubadream dream cells --axis subject="a fox,a heron" --axis
light="golden hour,neon"` lists the 4 combinations; each cell is one
explicit brief ("a fox, in golden hour").

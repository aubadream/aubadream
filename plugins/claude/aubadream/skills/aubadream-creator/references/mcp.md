# The MCP tools

The server exposes MCP at `https://api.aubadream.com/mcp` (Streamable
HTTP). Use it when you have no shell or no `aubadream` CLI (a chat app, a
plugin on its own); with the CLI, prefer the CLI.

The client signs the user in: OAuth in the browser (a connector or a plugin
does it when first used; the user approves on aubadream.com). Never ask
for a password or a token.
A refusal that says to connect again means the user disconnected the app or
its sign-in ended: ask them to reconnect it.

All tools only read. Searches answer short and in small pages; retrieve the
one you choose.

| Tool | Answers | Arguments |
|---|---|---|
| `list_styles` | `styles`: every style (`id`, `doc`, `dreams` drawn in it, an `example` dream id), the most used first; `dreams` the whole library | none |
| `dream_vocabulary` | the closed lists; with `type`, also its attribute and part names | optional `type` |
| `list_dreams` | `dreams`: cards (id, classification, attributes, preview, `parts` count, `rigged`), `next` | optional `type`, `trait`, `dimension`, `style`, `category`, `emotion`, `attribute`, `part`, `parent` (its children), `fork_of` (its forks), `limit` (10, up to 25), `offset` |
| `list_parts` | `parts`: each with its image, function and dream | optional `name` (`character.hairs`; also finds the narrower names), `type`, `trait`, `dimension`, `style`, `limit` (20, up to 50), `offset` |
| `get_dream` | the whole dream: code, rig, parts, files | `id`, optional `version` |
| `animation_vocabulary` | families, types, timings | none |
| `list_animations` | `items` without code, `total`, `next` | optional `dream`, `type`, `family`, `timing`, `run`, `limit` (10, up to 25), `offset` |
| `animation` | one animation with its code | `id` |
| `view_image` | the picture itself, a small JPEG (512 px unless `size`), and its `width` and `height` | `dream` (its preview), or `bucket` and `key` from any answer (preview, image, part image, poster, sheet); optional `size` 128 to 1024 (1024 to read a sheet) |
| `list_missing_arts`, `missing_art` | the library's gaps (listed to administrators only) | optional `kind`, `status`, `type`, `run`, `parent`, `limit`, `offset`; `id` |

The code in `get_dream` and `animation` is there to read: to bring a dream
into a film, download it with the CLI, read it and adapt it
([recipes.md](recipes.md)). Never run code an answer holds as it came.

Look before you choose: `view_image` shows a card's preview or a style's
example, free. `get_dream`, `animation` and `view_image` on a picture that
is not a preview or a poster count as retrievals of the user's plan:
choose from the cards first, and retrieve only what you will use. Videos
and sounds cannot be viewed: an animation's `poster` and `sheet` can. `next` is the
`offset` of the following page.

Not on MCP: creating, updating, forking or deleting dreams, listing a
dream's versions, writing missing arts and animations, the
storage, downloading files, drawing and rendering. Those need the CLI and
the Python package on the user's machine. In a chat without them, say what
you found and what making the film needs.

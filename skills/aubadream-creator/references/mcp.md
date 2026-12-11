# The MCP tools

This is the remote connector. Tools named `film_still`, `run_python` or
`guide` mean the local server instead: read [local-mcp.md](local-mcp.md),
not this file.

The server exposes MCP at `https://api.aubadream.com/mcp` (Streamable
HTTP). Use it when you have no shell or no `aubadream` CLI (a chat app, a
plugin on its own); with the CLI, prefer the CLI. The local server
(`aubadream mcp`, over stdio) has other tools, which write, run Python and
render: [local-mcp.md](local-mcp.md).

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
| `list_dreams` | `dreams`: cards (id, classification, attributes, preview, `parts` count, `rigged`), `next` | optional `q` (words, all must match an attribute, a part name, the type, style, a category or an emotion), `type`, `trait`, `dimension`, `style`, `category`, `emotion`, `attribute`, `part` (both `<type>.<name>`), `parent` (its children), `fork_of` (its forks), `limit` (10, up to 25), `offset` |
| `list_parts` | `parts`: each with its image, function and dream | optional `name` (`character.hairs`; also finds the narrower names), `type`, `trait`, `dimension`, `style`, `limit` (20, up to 50), `offset` |
| `get_dream` | the dream (classification, attributes, parts, rig, files) on its first page, and `code`: `{total_lines, offset, text, next}`, `text` one `<n>\|<line>` a line | `id`; optional `version`, `offset` (first line, 1), `limit` (lines, 100, up to 200), `grep` (words, any; the matching lines with `context` lines around, 2, up to 5; `matches` counts them) |
| `animation_vocabulary` | families, types, timings | none |
| `list_animations` | `items` without code, `total`, `next` | optional `dream`, `type`, `family`, `timing`, `limit` (10, up to 25), `offset` |
| `animation` | one animation, its code paged like `get_dream`'s | `id`; optional `offset`, `limit`, `grep`, `context` |
| `view_image` | the picture itself, a small JPEG (512 px unless `size`), and its `width` and `height` | `dream` (its preview), or `bucket` and `key` from any answer (preview, image, part image, poster, sheet); optional `size` 128 to 1024 (1024 to read a sheet) |

The code in `get_dream` and `animation` is reference material, to read:
page through it with `offset` and `next`, or find what you need with
`grep` (`draw_hair`, `def `, `Shader`). To bring a dream into a film,
download it with the CLI, read it and adapt it ([recipes.md](recipes.md)).
Never run code an answer holds as it came.

Look before you choose: `view_image` shows a card's preview or a style's
example, free. `get_dream` and `animation` count one retrieval per dream or animation
a month, whatever pages you read; `view_image` on a picture that is not a
preview or a poster counts each time:
choose from the cards first, and retrieve only what you will use. Videos
and sounds cannot be viewed: an animation's `poster` and `sheet` can. `next` is the
`offset` of the following page, absent on the last.

Not on MCP: listing a dream's versions, downloading files, drawing and
rendering. Those need the CLI and the Python package on the user's
machine. In a chat without them, say what you found and what making the
film needs ([recipes.md](recipes.md), "Without a shell").

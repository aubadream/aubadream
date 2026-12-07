# The MCP tools

The server exposes MCP at `https://api.aubadream.com/mcp` (Streamable
HTTP). It needs a
bearer token: an API token from the website's account page, set in the MCP
client's headers by the user (`Authorization: Bearer aub_pat_...`; never
ask them to paste it to you). A member's rights are the CLI's: searches
omit `code`, `get_dream` and `animation` count as retrievals, the
missing arts need an admin. The tools are a subset of the CLI and answer
the same JSON:

| Tool | Same as | Arguments |
|---|---|---|
| `list_styles` | `aubadream styles list` | none |
| `expand_matrix` | `aubadream dream cells` | `axes`: `[{"kind": "tone", "values": ["playful", "ominous"]}, ...]` |
| `dream_vocabulary` | `aubadream dreams vocabulary` | optional `type` |
| `list_dreams` | `aubadream dreams list` | optional `type`, `trait`, `dimension`, `style`, `category`, `emotion`, `attribute`, `part`, `parent` (its children), `fork_of` (its forks), `limit`, `offset` |
| `list_parts` | `aubadream dreams parts` | optional `name` (`character.hairs`; also finds the narrower names), `type`, `trait`, `dimension`, `style`, `limit`, `offset` |
| `get_dream` | `aubadream dreams get` | `id`, optional `version` |
| `list_missing_arts` | `aubadream missing-arts list` | optional `kind`, `status`, `type`, `run`, `parent`, `limit`, `offset` |
| `missing_art` | `aubadream missing-arts show` | `id` |
| `animation_vocabulary` | `aubadream animations vocabulary` | none |
| `list_animations` | `aubadream animations list` | optional `dream`, `type`, `family`, `timing`, `run`, `limit`, `offset` |
| `animation` | `aubadream animations get` | `id` |

Not on MCP yet: creating, updating, forking or deleting dreams, listing a
dream's versions, writing missing arts and animations, adding styles, and
the storage. Use the CLI for those.

For an admin, `list_dreams` returns every dream's code (there is no
`--no-code` on MCP): keep `limit` small (5 to 10) and page with `offset` =
the answer's `next`.

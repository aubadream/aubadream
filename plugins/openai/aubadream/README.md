# Aubadream

Make animated videos by imitating a library of classified examples instead
of inventing from nothing. Website: <https://aubadream.com>.

## What it adds

- **MCP server**: Aubadream's library at `https://api.aubadream.com/mcp`
  (dreams with the code that draws them, their parts, their animations).
  Read only.
- **Skills**: `aubadream-creator`, `aubadream-motion`,
  `aubadream-animation`, `aubadream-music`, `aubadream-voice`, and three
  roles: `aubadream-librarian` (find references), `aubadream-director`
  (plan a film), `aubadream-reviewer` (look at frames with fresh eyes).

## Set up

1. An [Aubadream account](https://aubadream.com/start). The free plan
   retrieves 1,000 assets a month.
2. Connect when asked: your browser opens aubadream.com and you approve.
   Disconnect on your account page.
3. To draw and render, install the programs on your computer
   ([instructions](https://aubadream.com/resources/documentation)), then
   `aubadream login`. Without them you can search and plan.

## What it runs and sends

The MCP server receives your searches and the ids you retrieve, signed with
your account, not your conversation. The skills are instructions; their
shell scripts call the `aubadream` command only. No hooks, no telemetry.

Support: <contact@aubadream.com> ·
[privacy](https://aubadream.com/privacy) ·
[terms](https://aubadream.com/terms).

# Aubadream

Make animated videos with Grok Build by imitating a library of classified
examples instead of inventing from nothing. Website:
<https://aubadream.com>.

## What it adds

- **MCP server**: Aubadream's library at `https://api.aubadream.com/mcp`:
  dreams (classified visual references, each with the Python code that
  draws it), their parts and their animations. Read only.
- **Skills**: `aubadream-creator` (a film end to end), `aubadream-motion`,
  `aubadream-animation`, `aubadream-music`, `aubadream-voice`.
- **Agents**: `aubadream-librarian` finds references, `aubadream-director`
  plans a film, `aubadream-reviewer` looks at frames with fresh eyes. The
  librarian and the reviewer cannot write or edit files.

## Install

From the xAI plugin marketplace, once listed there: `/plugins`, the
Marketplace tab, then `aubadream`. Or straight from its repository folder:

```sh
grok plugin install Aubadream/Aubadream#plugins/grok/aubadream --trust
```

Then `grok plugin details aubadream` shows what it added.

## Set up

1. An [Aubadream account](https://aubadream.com/start). The free plan
   retrieves 1,000 assets a month; paid plans retrieve more.
2. Sign in when the MCP server connects: your browser opens aubadream.com
   (OAuth), you approve, and you can disconnect it on your account page.
   No API key or environment variable is needed.
3. Only to draw and render films on your computer: install Aubadream's
   programs yourself from its
   [install page](https://aubadream.com/resources/documentation/install).
   Searching the library and planning films need nothing installed.

## Try

- "Which visual styles does Aubadream's library have? Describe three."
- "Find gothic characters in Aubadream's library and tell me what each shows."
- With Aubadream installed: "Make a 10 second loop of a paper lantern
  swaying, and show me stills."

## Network endpoints and what it sends

- One endpoint: `https://api.aubadream.com/mcp` (the MCP server), signed in
  by OAuth at `aubadream.com`. It receives your searches and the ids you
  retrieve, signed with your account, not your conversation.
- A dream's code is reference material: the agent reads it and writes your
  film's own code from it, never runs it as the server sent it.
- The skills and agents are instructions and hold no script. Where you
  installed the programs, they run the `aubadream` and `aubadream-voice`
  commands and your film's Python code, in your film folder.
- The plugin installs nothing: you install Aubadream's programs and Python
  package yourself. Nothing in this plugin writes to the library.
- No hooks, no local server, no telemetry. Your films, voices and renders
  stay on your machine.

No generative image, video or audio model is used: films are drawn by
Python code on your GPU, voices and music are synthesized by code from
scores and phonetic text.

## Support and terms

Published by Aubadream, the service's maker.
<contact@aubadream.com> · [privacy](https://aubadream.com/privacy) ·
[terms](https://aubadream.com/terms) · license: see `LICENSE` (free to
use, not open source).

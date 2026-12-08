# Aubadream

Make animated videos with Claude by imitating a library of classified
examples instead of inventing from nothing. Website:
<https://aubadream.com>.

## What it adds

- **Connector**: Aubadream's library at `https://api.aubadream.com/mcp`
  (dreams with the code that draws them, their parts, their animations).
  Read only.
- **Skills**: `aubadream-creator` (a film end to end), `aubadream-motion`,
  `aubadream-animation`, `aubadream-music`, `aubadream-voice`.
- **Agents**: `aubadream-librarian` finds references, `aubadream-director`
  plans a film, `aubadream-reviewer` looks at frames with fresh eyes.

## Install

In Claude Code:

```text
/plugin install aubadream --marketplace Aubadream/Aubadream
```

In claude.ai and Cowork, add it from the plugins page. Claude's chat loads
the skills and the connector; the agents run in Cowork and Claude Code.

## Set up

1. An [Aubadream account](https://aubadream.com/start). The free plan
   retrieves 1,000 assets a month.
2. Connect the connector when asked: your browser opens aubadream.com, you
   approve, and you can disconnect it on your account page.
3. To draw, animate and render, install the programs on your machine
   ([instructions](https://aubadream.com/resources/documentation)): the
   `aubadream` command, `aubadream-voice` and the Python package (3.12+,
   OpenGL 3.3), then `aubadream login`. In Claude's chat, without them, you
   can search the library and plan films, not render them.

## Try

- "What does Aubadream have for a fox in a snowy forest at dusk?"
- "Plan a 15 second intro for my podcast, with the references to imitate."
- "Make a 10 second loop of a paper lantern swaying, and show me stills."

## What it runs and sends

- The connector sends your searches and the ids you retrieve to
  `api.aubadream.com`, signed with your account. It does not receive your
  conversation.
- The skills are instructions. Where Claude has a shell and you installed
  the programs, they have it run the `aubadream` and `aubadream-voice`
  commands and your film's Python code, and write files in your film folder.
- The three shell scripts of `aubadream-creator` call the `aubadream`
  command only: check the sign-in, fetch a dream into your film folder,
  upload files to the library.
- The `aubadream` command talks to `api.aubadream.com`. It sends files and
  entries there only when you publish to the library, which needs the rights
  to do so.
- Installing or updating is on request only: `aubadream update` and
  `aubadream skills install` download Aubadream's releases, and
  `pip install aubadream` the Python package from PyPI.
- No hooks, no local server, no telemetry. Your films, voices and renders
  stay on your machine.

No AI model generates images, video or audio here: your films are drawn by
Python code on your GPU, and voices and music are synthesized by code.

## Support and terms

<contact@aubadream.com> · [privacy](https://aubadream.com/privacy) ·
[terms](https://aubadream.com/terms) · license: see `LICENSE`.

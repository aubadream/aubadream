# Aubadream

Make animated videos with Claude by imitating a library of classified
examples instead of inventing from nothing. Website:
<https://aubadream.com>.

## What it adds

- **Connector**: Aubadream's library at `https://api.aubadream.com/mcp`:
  dreams (classified visual references, each with the Python code that
  draws it), their parts and their animations. Read only.
- **Skills**: `aubadream-creator` (a film end to end), `aubadream-motion`,
  `aubadream-animation`, `aubadream-music`, `aubadream-voice`.
- **Agents**: `aubadream-librarian` finds references, `aubadream-director`
  plans a film, `aubadream-reviewer` looks at frames with fresh eyes.

## Install

Add Aubadream from Claude's plugin directory: claude.ai, Cowork and
Claude Code. Claude's chat loads the skills and the connector; the agents run in Cowork
and Claude Code.

## Set up

1. An [Aubadream account](https://aubadream.com/start). The free plan
   retrieves 1,000 assets a month.
2. Connect the connector when asked: your browser opens aubadream.com, you
   approve, and you can disconnect it on your account page.
3. Only to draw and render films on your computer: install Aubadream's
   programs yourself from its
   [install page](https://aubadream.com/resources/documentation/install).
   Searching the library and planning films need nothing installed.

## Try

These work in Claude's chat with the connector alone:

- "Which visual styles does Aubadream's library have? Describe three."
- "Find gothic characters in Aubadream's library and tell me what each shows."
- "Find an idle animation in Aubadream and explain how it moves."

With Aubadream installed on your computer, in Claude Code or Cowork:
"Make a 10 second loop of a paper lantern swaying, and show me stills."

## What it runs and sends

- The connector sends your searches and the ids you retrieve to
  `api.aubadream.com`, signed with your account. It does not receive your
  conversation.
- A dream's code is reference material: Claude reads it and writes your
  film's own code from it. Claude never runs code the server returns as
  it came.
- The skills are instructions. Where Claude has a shell and you installed
  Aubadream's programs, they have it run the `aubadream` and
  `aubadream-voice` commands and your film's Python code, and write files
  in your film folder.
- The `aubadream` command and the Python package read the library at
  `api.aubadream.com`, with your sign-in, and download the files of the
  dreams you choose into your film folder. Nothing in this plugin writes
  to the library.
- On your machine they may run FFmpeg, open a preview window when you ask
  for one, and keep a cache in your film's `.aubadream/` folder.
- The plugin installs nothing and holds no script or program: you install
  Aubadream's programs and Python package yourself, from the install page.
- No hooks, no local server, no telemetry. Your films, voices and renders
  stay on your machine.

No generative image, video or audio model is used: your films are drawn
by Python code on your GPU, and voices and music are synthesized by code
from scores and phonetic text.

## Support and terms

<contact@aubadream.com> · [privacy](https://aubadream.com/privacy) ·
[terms](https://aubadream.com/terms) · license: see `LICENSE`.

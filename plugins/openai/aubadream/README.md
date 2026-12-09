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
3. Only to draw and render films on your computer: install Aubadream's
   programs yourself
   ([instructions](https://aubadream.com/resources/documentation/install)).
   Searching the library and planning films need nothing installed.

## Install

- **ChatGPT**: from the plugin directory.
- **Codex**: the same directory, or our own marketplace:
  `codex plugin marketplace add Aubadream/Aubadream`, then
  `codex plugin add aubadream@aubadream`.

## What it runs and sends

- The MCP server receives your searches and the ids you retrieve, signed
  with your account, not your conversation.
- The skills are instructions and hold no script. Where there is a shell and
  you installed the programs, they run the `aubadream` and `aubadream-voice`
  commands and your film's Python code, in your film folder.
- The plugin installs nothing: you install Aubadream's programs and Python
  package yourself, from <https://aubadream.com/resources/documentation/install>.
- A dream's code is reference material: the model reads it and writes your
  film's own code from it, never runs it as the server sent it.
- Nothing in this plugin writes to the library.
- No generative image, video or audio model is used: films are drawn by
  Python code on your GPU, voices and music are synthesized by code from
  scores and phonetic text.
- The `aubadream` command and the Python package read the library with
  your sign-in and download the dreams you choose into your film folder;
  they may run FFmpeg and keep a cache in `.aubadream/`.
- No hooks, no local server, no telemetry.

Support: <contact@aubadream.com> ·
[privacy](https://aubadream.com/privacy) ·
[terms](https://aubadream.com/terms).

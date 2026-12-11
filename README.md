# Aubadream

An ecosystem for AI agents to make animated videos: quality visual data
generated upstream, imitation as the system. Website: <https://aubadream.com>.

**Follow Aubadream:** [YouTube](https://www.youtube.com/@aubadream) · [TikTok](https://www.tiktok.com/@aubadream) · [Instagram](https://instagram.com/aubadream) · [Facebook](https://www.facebook.com/Aubadream/) · [Discord](https://discord.aubadream.com) · [Made with Aubadream](https://aubadream.com/made-with-aubadream)

This repository is the public door of Aubadream. It holds:

- **`install.sh`** and **`install.ps1`**: the install scripts.
- **`docs/`**: [the documentation](docs/README.md), also at
  <https://aubadream.com/resources/documentation>.
- **`skills/`**: the agent skills (the [agentskills.io](https://agentskills.io) format)
  that teach an AI agent to make films with Aubadream
  ([install them](#install-the-skills)).
- **`render/`**: the source of the render worker, free software under the
  GPL ([why](#license)).
- **`plugins/`**: the Claude plugin and the ChatGPT/Codex plugin
  ([install them](#plugins)).
- **Issues**: bug reports, requests and skill feedback. Please use the
  [issue forms](../../issues/new/choose).

The rest of Aubadream's code is not published here.

## Install

Linux and macOS (x86-64 and ARM64):

```sh
curl -fsSL https://raw.githubusercontent.com/Aubadream/Aubadream/main/install.sh | sh
```

Windows (x86-64), in PowerShell:

```powershell
irm https://raw.githubusercontent.com/Aubadream/Aubadream/main/install.ps1 | iex
```

The scripts install, without an account:

| What | Where |
|---|---|
| `aubadream`, `aubadream-voice`, and on Windows `aubadream-render` | `~/.local/bin` |
| the agent skills below | `~/.claude/skills` |

Every file is checked against the release's SHA-256. On macOS, rendering a
film needs FFmpeg on your `PATH`; on Linux the package brings what it needs,
and `pip install aubadream` alone is a complete install. The Python package
(Python 3.12+) is published on PyPI only: `pip install aubadream` in your
film's virtual environment. To choose other
folders, a given version or to skip the skills, read the head of each script.

Then sign in:

```sh
aubadream login
```

## Update

```sh
aubadream update            # the latest release
aubadream update --check    # only say what would change
```

## Plugins

The library, the skills and three agents in one install. In claude.ai,
Cowork and ChatGPT: from their plugin directories. Claude Code, from this
repository:

```text
/plugin marketplace add Aubadream/Aubadream
/plugin install aubadream@aubadream
```

Codex:

```sh
codex plugin marketplace add Aubadream/Aubadream
codex plugin add aubadream@aubadream
```

Their sources are in [`plugins/`](plugins).

## Python and MCP

- **The Python package** writes and renders films:
  [how to install it](docs/install.mdx#the-python-package) and
  [your first film](docs/first-film.mdx), or
  <https://aubadream.com/resources/python>.
- **MCP**: the library by Streamable HTTP, at
  `https://api.aubadream.com/mcp`, for an agent without a command line:
  [how to connect](docs/mcp.mdx), or <https://aubadream.com/resources/mcp>.
- **The local MCP server**, over stdio, for an agent on your machine: the
  whole of Aubadream as tools. It searches the library and downloads it where
  the agent says, writes MIDI, speaks with the voice, runs the film's Python,
  shows its frames, renders, and serves the skills as a guide. Nothing to
  install first, with [uv](https://docs.astral.sh/uv/):

  ```sh
  claude mcp add aubadream -- uvx --from aubadream aubadream-mcp
  ```

  With the command line installed: `claude mcp add aubadream -- aubadream mcp`.
  Sign in once with `aubadream login` (through uv: `uvx --from aubadream
  aubadream-mcp login`). [More](docs/mcp.mdx#local-server-stdio).

## The skills

| Skill | For |
|---|---|
| [`aubadream-creator`](skills/aubadream-creator) | making a film end to end: the library, the film in Python, directing, look, render, publishing dreams |
| [`aubadream-motion`](skills/aubadream-motion) | motion design and film craft: story, composition, type, colour, easing, editing |
| [`aubadream-animation`](skills/aubadream-animation) | animating characters, creatures, objects and drawn effects |
| [`aubadream-music`](skills/aubadream-music) | composing, synthesizing and mixing music and sound effects |
| [`aubadream-voice`](skills/aubadream-voice) | writing and fixing synthetic voices, narration and songs |

Each skill's `SKILL.md` states its requirements in its `compatibility` field.

### Install the skills

The install scripts above already put them in `~/.claude/skills`. For another
agent or a single project, use the `aubadream` command. Claude Code reads
`.claude/skills`; agents that follow the `.agents/` convention read
`.agents/skills`:

```sh
aubadream skills install --agent claude-code     # ./.claude/skills
aubadream skills install --agent agents          # ./.agents/skills
aubadream skills install --agent agents --global # ~/.agents/skills
aubadream skills update                          # what is installed here
aubadream skills update --global                 # what is in your home folder
```

Or with [`npx skills`](https://github.com/vercel-labs/skills) (Node.js), which
knows many more agents:

```sh
npx skills add Aubadream/Aubadream
npx skills update
```

The skills drive Aubadream's programs, so install those too. More in
[the documentation](docs/skills.mdx).

## License

- **`render/`** is under the [GNU GPL v3](render/COPYING): the render worker
  includes the x264 and x265 encoders, which are GPL, so it can only be
  distributed with its source.
- **The command line, the voice and the Python package** are free to use,
  commercially too; what you make with them is yours. No modification; copies
  may be redistributed only unmodified. Terms:
  [LICENSE-SOFTWARE](LICENSE-SOFTWARE); the third-party software they include:
  [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt).
- **Everything else here** (skills, scripts, documentation) is free to use
  with Aubadream; no modification or redistribution.

The exact terms are in [LICENSE](LICENSE).

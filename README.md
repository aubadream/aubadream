# Aubadream

An ecosystem for AI agents to make animated videos: quality visual data
generated upstream, imitation as the system. Website: <https://aubadream.com>.

This repository is the public door of Aubadream. It holds:

- **`install.sh`** and **`install.ps1`**: the install scripts.
- **`docs/`**: [the documentation](docs/README.md), also at
  <https://aubadream.com/resources/documentation>.
- **`skills/`**: the agent skills (the [agentskills.io](https://agentskills.io) format)
  that teach an AI agent to make films with Aubadream.
- **`render/`**: the source of the render worker, free software under the
  GPL ([why](#license)).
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
| the Python package's wheel (Python 3.14+) | `~/.aubadream/python` |
| the agent skills below | `~/.claude/skills` |

Every file is checked against the release's SHA-256. On Linux and macOS,
rendering a film needs FFmpeg on your `PATH`. To choose other folders, a
given version or to skip the skills, read the head of each script.

Then sign in:

```sh
aubadream login --server https://api.aubadream.com
```

## Update

```sh
aubadream update            # the latest release
aubadream update --check    # only say what would change
```

## The skills

| Skill | For |
|---|---|
| [`aubadream-creator`](skills/aubadream-creator) | making a film end to end: the library, the film in Python, directing, look, render, publishing dreams |
| [`aubadream-motion`](skills/aubadream-motion) | motion design and film craft: story, composition, type, colour, easing, editing |
| [`aubadream-animation`](skills/aubadream-animation) | animating characters, creatures, objects and drawn effects |
| [`aubadream-music`](skills/aubadream-music) | composing, synthesizing and mixing music and sound effects |
| [`aubadream-voice`](skills/aubadream-voice) | writing and fixing synthetic voices, narration and songs |

Each skill's `SKILL.md` states its requirements in its `compatibility` field.

## License

- **`render/`** is under the [GNU GPL v3](render/COPYING): the render worker
  includes the x264 and x265 encoders, which are GPL, so it can only be
  distributed with its source.
- **Everything else** is free to use with Aubadream; no modification or
  redistribution.

The exact terms are in [LICENSE](LICENSE).

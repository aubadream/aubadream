# Aubadream

An ecosystem for AI agents to make animated videos: quality visual data
generated upstream, imitation as the system. Website: <https://aubadream.com>.

This repository is the public door of Aubadream. It holds:

- **`skills/`**: the agent skills (the [agentskills.io](https://agentskills.io) format)
  that teach an AI agent to make films with Aubadream.
- **Issues**: bug reports, requests and skill feedback. Please use the
  [issue forms](../../issues/new/choose).

The Aubadream code itself is not published here.

## The skills

| Skill | For |
|---|---|
| [`aubadream-creator`](skills/aubadream-creator) | making a film end to end: the library, the film in Python, directing, look, render, publishing dreams |
| [`aubadream-motion`](skills/aubadream-motion) | motion design and film craft: story, composition, type, colour, easing, editing |
| [`aubadream-animation`](skills/aubadream-animation) | animating characters, creatures, objects and drawn effects |
| [`aubadream-music`](skills/aubadream-music) | composing, synthesizing and mixing music and sound effects |
| [`aubadream-voice`](skills/aubadream-voice) | writing and fixing synthetic voices, narration and songs |

The skills need the `aubadream` command line on your `PATH`, an Aubadream
server and a sign-in. Each skill's `SKILL.md` states its requirements in its
`compatibility` field.

### Install

Copy the folders of `skills/` into your agent's skills folder, for example
for Claude Code:

```sh
git clone https://github.com/Aubadream/Aubadream.git
cp -r Aubadream/skills/* ~/.claude/skills/
```

## License

Free to use with Aubadream; no modification or redistribution. See [LICENSE](LICENSE).

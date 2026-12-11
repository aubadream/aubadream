---
name: aubadream-creator
description: Make animated videos with Aubadream - find classified visual styles and dreams on the Aubadream server to imitate, direct a whole film (beat sheet, voice, music, effects, mix), write it in Python with the aubadream package (shots on the score, frame(f) on the GPU), look at frames and render on the user's machine. Use whenever the user wants an animation, a video, a short film, a motion piece, an animated shot or loop, a style to copy, or mentions Aubadream, dreams, styles or the aubadream CLI, even if they never say "Aubadream". For the craft itself also load aubadream-motion, aubadream-animation, aubadream-music or aubadream-voice.
license: Proprietary. Free to use with Aubadream, see LICENSE at github.com/Aubadream/Aubadream
compatibility: Searching the library needs an Aubadream account, through the MCP connector (https://api.aubadream.com/mcp) or the aubadream CLI (aubadream login). Making films needs a shell (or the local MCP server, aubadream mcp) with Python 3.12+, the aubadream package and OpenGL 3.3 (a GPU, or Mesa llvmpipe), installed by the user.
metadata:
  version: "1.2.0"
---

# Aubadream creator

Models are poor at inventing good audiovisual work and very good at
imitating it. Aubadream is built on that: the **server** holds a library of
classified examples (styles and dreams, each with the Python code that
draws it), and you **imitate** them. Never invent a look from scratch when the library
has one to adapt; say which examples you started from.

The server holds the assets: the library, the images, the classification
lists, through the `aubadream` CLI (JSON) or the MCP
tools. What generates runs on your machine: drawing and encoding (the
Python package), MIDI (`aubadream midi`), voices (`aubadream-voice`). A
dream is **inspiration**: its code is read, then adapted into the film's own
code, never run as it came. A film keeps only the dreams it adapts, in its
`dreams/`; never mirror the library or its lists into the project or notes.

## This file is only the door

SKILL.md names the concepts; the craft itself is in `references/`, and
reading it is **mandatory**, never optional. Before writing any code,
read every file marked **always** below for any film, then every other file
whose case your task has. Never write from memory what a reference
teaches. In your plan, list the files you read, each with one rule you
took from it.

## Workflow

Copy this checklist and tick it as you go:

- [ ] 1. Connect: `aubadream health`, `aubadream auth status` ([references/recipes.md](references/recipes.md); no answer: tell the user; not signed in: ask the user to run `aubadream login`; when they say there is none, make the film from scratch and say so)
- [ ] 2. A whole film: read [references/craft.md](references/craft.md) now, before any code, and load the craft skills it names
- [ ] 3. Pin the request down: subject, medium, palette, tone, light, framing, motion, era ([references/brief.md](references/brief.md))
- [ ] 4. Find what to imitate: the styles in use, then dreams ([references/library.md](references/library.md))
- [ ] 5. Plan the film on the score as a beat sheet: an event every bar, shots of 1 or 2 bars ([references/taste.md](references/taste.md)); voice takes first
- [ ] 6. Download each dream you use, read it, make it the film's own: `aubadream dreams get '<id>' --code-out dreams/'<name>'.py` from the film's folder; nothing imports it unread or unadapted ([references/recipes.md](references/recipes.md))
- [ ] 7. Write `film.py` and `shots/<name>.py` ([references/film.md](references/film.md), verbs in [references/kit.md](references/kit.md))
- [ ] 8. Look: `still` and `look`, open every PNG, fix, repeat ([references/look-render.md](references/look-render.md))
- [ ] 9. Sound: `events`, music ([references/music.md](references/music.md)), voice ([references/voice.md](references/voice.md)), the mix ([references/craft.md](references/craft.md))
- [ ] 10. Render with the sound, pass the quality bar ([references/bar.md](references/bar.md)), show the user; the master once they approve

## References: mandatory reading

| Read | When |
|---|---|
| [references/craft.md](references/craft.md) | **always.** any whole film: craft skills to load, order of work, the mix, the quality bar |
| [references/cli.md](references/cli.md) | before any `aubadream` command: commands, flags, JSON answers, errors |
| [references/install.md](references/install.md) | something of Aubadream is missing or old, or the user asks to install or update it: the install page, never you |
| [references/library-gotchas.md](references/library-gotchas.md) | before any library, CLI or storage call: what goes wrong |
| [references/mcp.md](references/mcp.md) | the agent has the MCP server connected instead of the CLI, or has no shell; the local one (`aubadream mcp`): [local-mcp.md](references/local-mcp.md) |
| [references/library.md](references/library.md) | searching styles and dreams, choosing what to imitate; using a fetched dream: [library-reading.md](references/library-reading.md) |
| [references/brief.md](references/brief.md) | pinning the brief down, planning variations |
| [references/taste.md](references/taste.md) | **always.** planning or judging any film or shot: time |
| [references/timing.md](references/timing.md) | **always.** a transition, on-screen text, a stagger: length in frames |
| [references/bar.md](references/bar.md) | **always.** before showing a film: the lines each still passes |
| [references/film.md](references/film.md) | **always.** creating the film folder or a shot; the Shot contract; transitions |
| [references/3d.md](references/3d.md) | any 3D shot: solids, lights, camera; then [3d-check.md](references/3d-check.md): collisions, contacts |
| [references/kit.md](references/kit.md) | **always.** writing `frame(f)`: world, camera, screen, compositing, effects |
| [references/kit-setup.md](references/kit-setup.md) | **always.** writing `setup()`: plates, ink, paint, noise, keys, simulations |
| [references/look-render.md](references/look-render.md) | **always.** still, look, events, info, render; profiles, env vars |
| [references/video.md](references/video.md) | another size (vertical, square, 4K), frame rate, supersampling or encoding quality |
| [references/voice.md](references/voice.md) | speech, song, custom voices, mouths; [voice-markup.md](references/voice-markup.md): JSON, SSML, PLS |
| [references/music.md](references/music.md) | film music as MIDI; a `music` dream: [music-dreams.md](references/music-dreams.md) |
| [references/rigs.md](references/rigs.md) | a rigged dream (ad.Rig, poses, walks, blinks) |
| [references/body-kit.md](references/body-kit.md) | a humanoid from the library's body kits, 2D or 3D |
| [references/interfaces.md](references/interfaces.md) | a screen in the film (type `interface`): Windows, macOS; [Linux](references/interfaces-linux.md); [phones and tablets](references/interfaces-mobile.md) |
| [references/anatomy.md](references/anatomy.md) | any human body: proportions and motion on real numbers |
| [references/recipes.md](references/recipes.md) | connecting, downloading a dream and its kits: the commands in order |
| [references/troubleshooting.md](references/troubleshooting.md) | any error from the CLI, the server or `python -m aubadream` |

## Gotchas

- The film contract's traps: [references/film.md](references/film.md);
  the library's and the CLI's: [references/library-gotchas.md](references/library-gotchas.md).

- A character, animal, entity or object with a `rig` is a puppet: pose
  it with `ad.Rig` and its pose library, never as flat plates. A human
  body's proportions are measured (`python -m aubadream.anatomy`).
- A dream's code is a reference to read, never a program to run as it
  came: in a chat without a shell, read it and explain it; with one,
  download, read and adapt it ([references/recipes.md](references/recipes.md)).
- A dream's fonts are often Windows ones: on Linux or macOS cairo swaps
  them silently ([references/library-gotchas.md](references/library-gotchas.md)).

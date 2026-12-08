---
name: aubadream-creator
description: Make animated videos with Aubadream - find classified visual styles and dreams on the Aubadream server to imitate, direct a whole film (beat sheet, voice, music, effects, mix), write it in Python with the aubadream package (shots on the score, frame(f) on the GPU), look at frames, render, and publish new dreams back to the library. Use whenever the user wants an animation, a video, a short film, a motion piece, an animated shot or loop, a style to copy, or mentions Aubadream, dreams, styles or the aubadream CLI, even if they never say "Aubadream". For the craft itself also load aubadream-motion, aubadream-animation, aubadream-music or aubadream-voice.
license: Proprietary. Free to use with Aubadream, see LICENSE at github.com/Aubadream/Aubadream
compatibility: Needs the aubadream CLI on PATH, access to https://api.aubadream.com (MCP at /mcp) and a sign-in (aubadream login, or AUBADREAM_TOKEN). Films need Python 3.12+ with the aubadream package and OpenGL 3.3 (a GPU, or Mesa llvmpipe).
metadata:
  version: "0.22.0"
---

# Aubadream creator

Models are poor at inventing good audiovisual work and very good at
imitating it. Aubadream is built on that: the **server** holds a library of
classified examples (styles and dreams, generated upstream by "the dream"),
and you **imitate** them. Never invent a look from scratch when the library
has one to adapt; say which examples you started from.

The server holds the assets: the library, the images, the classification
lists and the dream matrix, through the `aubadream` CLI (JSON) or the MCP
tools. What generates runs on your machine: drawing and encoding (the
Python package), MIDI (`aubadream midi`), voices (`aubadream-voice`). A
film copies only the code of the dreams it uses, into its `dreams/`; never
mirror the library or its lists into the project or notes: ask each time.

## This file is only the door

SKILL.md names the concepts; the craft itself is in `references/`, and
reading it is **mandatory**, never optional. Before writing any code,
read every file marked **always** below for any film, then every other file
whose case your task has. Never write from memory what a reference
teaches. In your plan, list the files you read, each with one rule you
took from it.

## Workflow

Copy this checklist and tick it as you go:

- [ ] 1. Connect: `bash scripts/health.sh` (no answer: tell the user; not signed in: ask the user to run `aubadream login`; when they say there is none, make the film from scratch and say so)
- [ ] 2. A whole film: read [references/craft.md](references/craft.md) now, before any code, and load the craft skills it names
- [ ] 3. Pin the request down: subject, medium, palette, tone, light, framing, motion, era ([references/facets.md](references/facets.md))
- [ ] 4. Find what to imitate: styles, then dreams ([references/library.md](references/library.md))
- [ ] 5. Plan the film on the score as a beat sheet: an event every bar, shots of 1 or 2 bars ([references/taste.md](references/taste.md)); voice takes first
- [ ] 6. Fetch each dream you use: `bash scripts/fetch-dream.sh <id> <film> <name>`
- [ ] 7. Write `film.py` and `shots/<name>.py` ([references/film.md](references/film.md), verbs in [references/kit.md](references/kit.md))
- [ ] 8. Look: `still` and `look`, open every PNG, fix, repeat ([references/look-render.md](references/look-render.md))
- [ ] 9. Sound: `events`, music ([references/music.md](references/music.md)), voice ([references/voice.md](references/voice.md)), the mix ([references/craft.md](references/craft.md))
- [ ] 10. Render with the sound, pass the quality bar, show the user; the master once they approve
- [ ] 11. Give back: publish a new dream when you made something the library lacks ([references/dreams-publish.md](references/dreams-publish.md))

## The bar, before showing a film

Open full-size stills and check each line:

- The hero stands at least half the frame's height when it acts, in the
  title shot too; ears, paws and feet are never cut by an edge unless a
  close-up is chosen, and a closer shot is painted at its size (an
  upscaled plate turns soft).
- Raised arms clear the head; joints overlap; no light merges with the
  head; no posts or bars framing the shot; no glow with a rim.
- Something new every 1 to 2 s, the last bar too; a title reads still 24+
  frames; the camera stays still unless asked.
- Sound made with `aubadream.audio`: -14 LUFS, true peak under -1 dBTP,
  silent first and last samples (`python -m aubadream.audio mix.wav`).

## References: mandatory reading

| Read | When |
|---|---|
| [references/craft.md](references/craft.md) | **always.** any whole film: craft skills to load, order of work, the mix, the quality bar |
| [references/cli.md](references/cli.md) | before any `aubadream` command: commands, flags, JSON answers, errors; animations and gaps: [cli-records.md](references/cli-records.md) |
| [references/install.md](references/install.md) | the user asks to update Aubadream or to install or update these skills |
| [references/library-gotchas.md](references/library-gotchas.md) | before any library, CLI or storage call: what goes wrong |
| [references/mcp.md](references/mcp.md) | the agent has the MCP server connected instead of the CLI, or has no shell |
| [references/library.md](references/library.md) | searching styles and dreams, choosing what to imitate; using a fetched dream: [library-reading.md](references/library-reading.md) |
| [references/facets.md](references/facets.md) | writing a style's facets or a matrix axis |
| [references/taste.md](references/taste.md) | **always.** planning or judging any film or shot: time |
| [references/timing.md](references/timing.md) | **always.** a transition, on-screen text, a stagger: length in frames |
| [references/film.md](references/film.md) | **always.** creating the film folder or a shot; the Shot contract |
| [references/kit.md](references/kit.md) | **always.** writing `frame(f)`: world, camera, screen, compositing, effects |
| [references/kit-setup.md](references/kit-setup.md) | **always.** writing `setup()`: plates, ink, paint, noise, keys, simulations |
| [references/look-render.md](references/look-render.md) | **always.** still, look, events, info, render; profiles, env vars |
| [references/voice.md](references/voice.md) | speech, song, custom voices, mouths; [voice-markup.md](references/voice-markup.md): JSON, SSML, PLS |
| [references/music.md](references/music.md) | film music as MIDI; a `music` dream: [music-dreams.md](references/music-dreams.md) |
| [references/dreams-publish.md](references/dreams-publish.md) | adding or updating a dream, uploading files |
| [references/rigs.md](references/rigs.md) | a rigged dream (ad.Rig, poses, walks, blinks) |
| [references/body-kit.md](references/body-kit.md) | a humanoid from the library's body kits, 2D or 3D |
| [references/interfaces.md](references/interfaces.md) | a screen in the film (type `interface`): Windows, macOS; [Linux](references/interfaces-linux.md); [phones and tablets](references/interfaces-mobile.md) |
| [references/anatomy.md](references/anatomy.md) | any human body: proportions and motion on real numbers |
| [references/scripts.md](references/scripts.md) | calling `scripts/health.sh`, `fetch-dream.sh`, `upload.sh` |
| [references/troubleshooting.md](references/troubleshooting.md) | any error from the CLI, the server or `python -m aubadream` |

## Gotchas

- The film contract's traps (whole bars, a pure `frame(f)`, one
  `Screen`, pixels, `dreams/__init__.py`): [references/film.md](references/film.md).
The library's, the CLI's and the storage's traps are in
[references/library-gotchas.md](references/library-gotchas.md).

- A character, animal, entity or object with a `rig` is a puppet: pose
  it with `ad.Rig` and its pose library, never as flat plates. A human
  body's proportions are measured (`python -m aubadream.anatomy`).
- Buckets, identities and keys are the operator's: never create or delete
  them unasked; upload only with `scripts/upload.sh`.

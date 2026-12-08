# Look, events, render

Run in the film's folder, in its venv. Every command prints the path it
wrote (`info` prints JSON). Everything lands in `.aubadream/`.

## The loop: look at what you made

| Command | Writes |
|---|---|
| `python -m aubadream info` | JSON: `clock` (fps, bpm, beat, bar, frames, seconds), `video` (width, height, density, quality) and `shots` (name, start, n, bars). Run it first: it loads and checks every shot |
| `python -m aubadream still <shot> <f> [--scale .5] [-o file.png]` | one finished frame: `.aubadream/still/<shot>-<ffff>.png` |
| `python -m aubadream look [<spec>...] [--columns 4] [--width 480] [-o file.png]` | a contact sheet, each frame labelled with the shot, its frame and the film's frame: `.aubadream/look/look-<stamp>.png` |

Specs: `g3` (8 frames spread over the shot, first and last included),
`g3:0,20,40` (those frames), `g3:0-80:10` (a range with a step, its end
excluded), none (every shot of the film, 4 frames each). Frames are the
shot's own, from 0.

Open every PNG you write and judge it before the next change: the
composition against the style you imitate, the read of the action, the
cut with the shot before. For motion, a sheet of 8 to 16 frames of one
shot shows the spacing; check the cuts on a sheet of every shot.

## The 3D check

`python -m aubadream check [<spec>...] [--step N]`: for shots that use
`aubadream.sdf`, what passes through what, what floats, a camera inside a
solid, frame by frame; exit 1 on a fault ([3d-check.md](3d-check.md)).
`render` runs it first for such films (one frame in six, every frame for the
master), and refuses the master while a fault remains.

## Events: the sound's contract

`python -m aubadream events [-o folder]` writes, in `.aubadream/`:

- `events.json`: `{"clock": {fps, bpm, beat, meter, bar, frames},
  "shots": [{name, start, n}], "events": [{frame, time, bar, beat, tick,
  shot, local, name, data}]}`, sorted by frame; `frame` is the film's,
  `local` the shot's, `time` in seconds.
- `click.mid`: the click track of the score, from `aubadream midi click`.

The sound pipeline reads these two files and nothing else; the image's
code never makes sound. Music: [music.md](music.md). A voice: [voice.md](voice.md).

## Render

`python -m aubadream render [--profile P] [--jobs 3] [--audio mix.wav] [-o file]`

| Profile | Encoder | Writes | Use |
|---|---|---|---|
| `preview` (default) | hevc_vulkan, QP 22, one stream | `.aubadream/film.mp4` | every check with the user |
| `master` | libx265 slow, CRF 16, shots in parallel, joined | `.aubadream/film.mp4` | the delivery, once approved |
| `intermediate` | libx265 veryfast, CRF 6, 4:4:4 | `.aubadream/shots/<shot>.intermediate.mkv` | near-lossless shots to assemble elsewhere |
| `lossless` | FFV1, RGB | `.aubadream/shots/<shot>.lossless.mkv` | exact frames, to regrade |

Size, frame rate, density and the `quality` that replaces the QP and CRF
of `preview` and `master` come from `film.py`: [video.md](video.md).

Both `preview` and `master` write `.aubadream/film.mp4`: give the master
its own file (`-o .aubadream/master.mp4`) so the approved preview stays.
If the preview fails to encode (no Vulkan Video on this GPU or in this
FFmpeg), render `--profile master`: libx265 runs on any CPU.

`--audio` lays a mix under a preview or the master (AAC in MP4, FLAC in
MKV, cut at the video's end). `--jobs` is how many shots encode at once.
`.aubadream/render.json` reports the cost: size, density, quality, frames, seconds, fps,
`frame_ms` (Python per frame: keep it under 1), the GPU used, the output.

## Environment

| Variable | Default | What |
|---|---|---|
| `AUBADREAM_CLI` | beside the venv's Python (Linux wheel), `~/.local/bin`, else on PATH | MIDI and the click track |
| `AUBADREAM_VOICE` | the same places, for `aubadream-voice` | the voices |
| `AUBADREAM_RENDER` | `aubadream-render` on PATH | the encoder binary (static FFmpeg) |
| `AUBADREAM_FFMPEG` | `ffmpeg` on PATH, else imageio-ffmpeg's (Linux) | the fallback encoder when `aubadream-render` is absent |
| `AUBADREAM_GL` | EGL on Linux (else the wheel's llvmpipe), the platform default elsewhere | the OpenGL backend of moderngl; `mesa`: the wheel's llvmpipe |

Speed, as measured on an RTX 4060: a frame costs about 2 ms on the GPU;
previews encode near 90 frames a second, masters near 20. Without a GPU,
Mesa llvmpipe draws a frame in 20 to 60 ms.
A preview whose Vulkan encoder does not run is encoded with libx265, and
`render.json` names the encoder used.

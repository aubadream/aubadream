# Look, events, render, master

Run in the film's folder, in its venv. Every command prints the path it
wrote (`info` prints JSON). Everything lands in `.aubadream/`.
`still`, `look`, `check`, `render`, `master` and `info` take `--format 9x16`:
the vertical film through each shot's `tall` window ([view.md](view.md)).
`still`, `look`, `check`, `render` and `master` are jobs: each prints its id
first; `python -m aubadream status` shows what runs, who holds the GPU's
places (2, `AUBADREAM_GPU_SLOTS`) and who waits; `python -m aubadream wait
<job>` blocks until it ends (exit: its code; 124 still running, wait again;
125 it died). Run them in the foreground with a long timeout; never a loop,
a `sleep` or a `tail` to wait. One `render` or `master` at a time.

## The loop: look at what you made

| Command | Writes |
|---|---|
| `python -m aubadream info` | JSON: `clock`, `video` and `shots` (name, start, n, bars, `plan`: an edit's cuts, a fixed layer, events). Run it first: it loads and checks every shot |
| `python -m aubadream still <shot> <f> [--scale .5] [--window CX,CY,W] [--no-hud] [--zones] [--draft] [-o file.png]` | one finished frame: `.aubadream/still/<shot>-<ffff>.png` (`-tall` upright) |
| `python -m aubadream look [<spec>...] [--columns 4] [--width 480] [--zones] [--full] [-o file.png]` | a contact sheet, each frame labelled with the shot, its frame and the film's frame, drawn at half definition (a quarter of the GPU; `--full`): `.aubadream/look/look-<stamp>-<pid>-<n>.png` (two agents never share one) |

Specs: `g3` (8 frames spread over the shot, first and last included),
`g3:0,20,40` (those frames), `g3:0-80:10` (a range with a step, its end
excluded), none (every shot of the film, 4 frames each). Frames are the
shot's own, from 0.

Open every PNG you write and judge it before the next change: the
composition against the style you imitate, the read of the action, the
cut with the shot before. For motion, a sheet of 8 to 16 frames of one
shot shows the spacing; check the cuts on a sheet of every shot.

## `check`: what no still shows

`python -m aubadream check [<shot>...]` (none: the whole film), exit 1 on a
fault; run it before showing anything.

| Fault | Means | Fix, or say it is meant |
|---|---|---|
| `slate` | planned, not drawn yet | write `shots/<name>.py` |
| `broken` | the shot does not load: `setup()` refused it (a text nobody can read...) | the message says what |
| `flash` | over 3 flashes in a second, plain or saturated red, over enough of the picture turning together on one frame | keep the change smaller or slower |
| `dead` | nothing changes for over 2 s | an event there, or `holds = [(first, end)]`: a hold excuses only the frames it covers, what is left of the stretch must be 2 s or under |
| `flash` (to white) | over 85 % of the picture goes white to change (past 215 grey; past 190 when it comes up in under 0.13 s) | cut on action, or move there |
| `fade`, `dissolve` | through a flat colour (dark pictures too: a fade through black between two night shots), or one picture into another: the `Fade` and `CrossZoom` transitions and any plain mix included (the opening fade in is free; the lights coming up to a pale, low-contrast picture is a relight, not a dissolve) | a cut, a move, a designed transition |
| `window` | 9:16: the `tall` window changes where the 16:9 picture does not cut, or a `view` pans the window inside a scene (a push in is fine) | one window per cut, a `view` that holds ([view.md](view.md)) |
| `ending` | the film's last 2 s are words or a mark on a still ground (a vignette or a gradient is ground); stars twinkling or a ground drifting is not a card | end on a living picture |
| `margin` | a box of the shot's `keep` leaves the safe zone (the app's buttons on a phone) | frame it wider, move it |
| `through`, `floats`, `camera`, `radius` | 3D: [3d-check.md](3d-check.md) | |

A shot with `keep = {"face": (x, y, w, h)}` (stage pixels, or `keep(self, f)`)
is checked through its windows; without it `check` cannot see your subject.
Words through `ad.type` are checked already. It draws every frame of each shot
asked, once: a shot unchanged is not drawn again (`--fresh`). Frames
(`s03:24-72`) or `--step 4` make a quick pass with no screening of pictures.
`meant = [(first, end)]` in a shot says a flash, fade, dissolve, pan of the 9:16 window or bare card
there was asked for (the user's words or the brief, never to silence the
check); it must cover three quarters of the fault's frames. An object popping in is not seen: `look` at every entrance.
The screening is an aid, not a certified flash test.
`render` runs the 3D part first for 3D films (one frame in six, every frame for
the master) and refuses a master with a slate or a 3D fault.

## Events: the sound's contract

`python -m aubadream events [-o folder]` writes, in `.aubadream/`:

- `events.json`: `{"clock": {fps, bpm, beat, meter, bar, frames},
  "shots": [{name, start, n}], "events": [{frame, time, bar, beat, tick,
  shot, local, name, data}]}`, sorted by frame; `frame` is the film's,
  `local` the shot's, `time` in seconds.
- `click.mid`: the click track of the score, from `aubadream midi click`.

The sound script reads these two files and nothing else; the image's
code never makes sound. Effects on events: `aubadream.audio.spot`
([craft.md](craft.md)). Music: [music.md](music.md). A voice: [voice.md](voice.md).

## Render

`python -m aubadream render [--profile P] [--jobs 3] [--audio mix.wav] [-o file]`

| Profile | Encoder | Writes | Use |
|---|---|---|---|
| `preview` (default) | hevc_vulkan, QP 22, one stream | `.aubadream/film.mp4` | every check with the user |
| `master` | libx265 slow, CRF 16, shots in parallel, joined | `.aubadream/film.mp4` | a plain H.265 file (the delivery: `master`, below) |
| `intermediate` | libx265 veryfast, CRF 6, 4:4:4 | `.aubadream/shots/<shot>.intermediate.mkv` | near-lossless shots to assemble elsewhere |
| `lossless` | FFV1, RGB | `.aubadream/shots/<shot>.lossless.mkv` | exact frames, to regrade |

Size, frame rate, density and the `quality` that replaces the QP and CRF
of `preview` and `master` come from `film.py`: [video.md](video.md).

Both `preview` and `master` write `.aubadream/film.mp4`: give the latter
its own file (`-o .aubadream/master.mp4`) so the approved preview stays.

`--audio` lays a mix under a preview or the master (AAC in MP4, FLAC in
MKV, cut at the video's end). `--jobs` is how many shots encode at once.
`.aubadream/render.json` reports the cost: size, density, quality, frames, seconds, fps,
`frame_ms` (Python per frame: keep it under 1), the GPU used, the output.

## The delivery: `master`

Once the user approves the preview, `python -m aubadream master --audio
mix.wav` delivers the film, refused while `check` reports a fault: its
options, parts and gates are in [master.md](master.md).

## Environment

| Variable | Default | What |
|---|---|---|
| `AUBADREAM_CLI` | beside the venv's Python (Linux wheel), `~/.local/bin`, else on PATH | MIDI and the click track |
| `AUBADREAM_VOICE` | the same places, for `aubadream-voice` | the voices |
| `AUBADREAM_RENDER` | `aubadream-render` on PATH | the encoder binary (static FFmpeg) |
| `AUBADREAM_FFMPEG` | `ffmpeg` on PATH, else imageio-ffmpeg's (Linux) | the fallback encoder when `aubadream-render` is absent |
| `AUBADREAM_CACHE_GB` | 6 | the plate cache's size on disk: past it the oldest paintings are deleted |
| `AUBADREAM_BANDS` | 6 | horizontal bands a layer is drawn in, two queued at most, the CPU asleep while they run: a heavy ray march neither freezes the desktop nor keeps a core spinning (1: one call; a draw past 2 s resets the driver) |
| `AUBADREAM_GPU_SLOTS` | 2 | processes of the machine drawing frames at once; the others wait in turn |
| `AUBADREAM_PRIORITY` | below normal | `normal` keeps drawing at the desktop's priority |

Speed, as measured on an RTX 4060: a frame costs about 2 ms on the GPU;
previews encode near 90 frames a second, masters near 20. Without a GPU,
Mesa llvmpipe draws a frame in 20 to 60 ms.
A preview whose Vulkan encoder does not run is encoded with libx265, and
`render.json` names the encoder used.

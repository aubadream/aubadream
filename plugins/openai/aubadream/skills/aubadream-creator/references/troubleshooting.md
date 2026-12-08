# Errors and their fixes

## The CLI and the server

| Error | Cause | Fix |
|---|---|---|
| `aubadream: command not found` | not installed, or not on PATH | set PATH to `~/.local/bin`; else send the user to the install page ([install.md](install.md)) |
| `dial tcp ...: connect` refused / no such host | no network, or the server is down | tell the user; `aubadream version` shows the URL used |
| `health` says `"degraded"` | the database or the storage is down: the field names the error | tell the user; library reads may fail, storage surely does |
| `401 ... unauthorized`, `this machine is not signed in`, `invalid_grant` | no sign-in, or a device revoked, expired or bound to another MAC | ask the user to run `aubadream login`; never type secrets |
| `402 ... retrievals are used up` | the plan's month of retrievals is spent | stop retrieving; tell the user (`aubadream auth status`) |
| `403 ... does not carry the scope ...` | a member's sign-in asked an admin's right (writing, storage, missing arts) | tell the user: that needs an admin account or token |
| `404 ... no file of the library at ...` | a member may download only dreams' and animations' files | take the file's ref from the dream or animation |
| `the account already has its active devices` | 3 devices are active | the user revokes one (website account page, or `aubadream devices revoke <id>`) |
| `422 ... unknown style "x" (known: ...)` | a closed value not in the list | pick from the list in the message, or from `dreams vocabulary` |
| `422 ... expected length >= 32 (path.id)` | not a dream id | ids are 32 hex characters, from `dreams list` |
| `404` on a dream | deleted | find another with `dreams list` |
| `409` on `dreams update` | a newer version was saved since `--base` | `dreams get <id>`, merge, update with that version as base |
| `unknown facet kind "x"` | not one of the 8 facet kinds | [facets.md](facets.md) |
| an attribute name refused | it does not start with the dream's own type | `effect.color`, not `color` or `character.color` on an effect |
| preview refused | not 512x512, not PNG/JPEG/GIF, or not uploaded | resize, upload, then create |
| image refused | the object is not in the storage | upload it first ([recipes.md](recipes.md)); check with `storage objects info` |
| huge output, truncated | `dreams list` without `--no-code` | add `--no-code --limit 10` |
| `422 ... animation type x suits [...], not a y` | the type does not suit the dream's type | pick one whose `fits` holds it (`animations vocabulary`) |
| `422 ... moved part x: not a part of dream ...` | `moves` names a part that version lacks | the part names of that very version (`dreams get <id> --version N`) |
| `note "x": not a name like C4 ..., nor a General MIDI drum` | `midi write`: a bad note name | `C4`, `F#3`, `Bb2`; drums from `aubadream midi instruments` |
| `time -1 is before the start` | a negative time in a song | start at 0, or `adjust_origin=True` for a pickup |
| `every melodic channel is taken` | a 16th melodic track | give `channel=` to share one ([music.md](music.md)) |
| `aubadream is not installed on this machine` | Python found no binary (MIDI, the click track) | set `AUBADREAM_CLI` (voices: `AUBADREAM_VOICE`) to its path |
| `unknown command "midi" ...` or no `midi click` | an older `aubadream` on PATH | ask the user for the current one; set `AUBADREAM_CLI` |
| a shot copied from an animation fails on `import dream` | the animation imports its dream's module as `dream` | download the dream at its version ([recipes.md](recipes.md)), `from dreams import <name> as dream` |

## python -m aubadream

| Error | Cause | Fix |
|---|---|---|
| `has no film.py and no shots/*.py: run in the film's folder` | wrong directory | `cd` to the film's folder |
| `film.py must define FILM = aubadream.film(...)` | `FILM` missing or of the wrong kind | `FILM = ad.film("g1", ...)` |
| `ModuleNotFoundError: dreams` | `dreams/__init__.py` missing | create it, empty |
| `ModuleNotFoundError: aubadream` | not the film's venv, or not installed | activate the venv where the package is installed; none: [install.md](install.md) |
| `<shot>: n = 70 is not whole bars of 40 frames (try 80)` | `n` not a multiple of the film's bar | `n = k * ad.BAR` (it follows the film's score) |
| `<shot>: event 'x' at 90 is outside 0..79` / `needs a dict of data` | an `EVENTS` entry out of the shot, or without its dict | date it inside the shot; `{}` for no data |
| `<shot>.frame(f) returned a numpy array` | `frame(f)` built the image with numpy | return the `Screen` (or a `Plate`) |
| `<shot>: <verb> is a numpy pass over pixels, and frame(f) runs on the GPU only` | numpy painting per frame | move it to `setup()` and `ad.cache` it, or write it as a `Shader` |
| `a second Screen in the same frame would erase the first` | two screens in one frame | one screen: `World.shoot(cam, onto=im)`, `over(im, ...)` |
| `this frame is already finished` | `ad.finish` called twice in one `frame(f)` | call it once, last (a `finish` dict is skipped when `frame(f)` finished itself) |
| `Shot.finish knows [...]` | a key the dict does not take | call `ad.finish(im, f, ...)` for the others |
| `this dream has no rig(): it is not rigged` | `ad.Rig` on a dream without a rig | pick one whose JSON has `rig`, or pose its parts' plates |
| `pose '...': not in this rig; known: [...]` / `name it <view>.<name>` | a misspelled pose, or a view not asked of `ad.Rig(views=)` | take a name of the list; build the view |
| warning `rig: <view> <bone> asked to turn ..., past its range` | `turned` or `aimed` beyond the joint: it is held at the end | ask less; `rig.clamped(pose)` lists the held joints |
| warning `smear: the trail (...) is cut at the edge` | a sprite smaller than the screen | `smear(..., grow=True)` ([kit.md](kit.md)) |
| `aubadream.Error` | a library call failed (server down, unknown id) | the message is the server's answer |
| `no OpenGL here` | no system OpenGL 3.3 and no bundled one | tell the user: on Linux the package from PyPI carries llvmpipe ([install.md](install.md)); a source install needs `libegl1 libgl1 libegl-mesa0` |
| `the encoder failed (exit ...)` | read the encoder's message above it; often too little memory for x265 on several shots at once | `--profile master --jobs 1` |
| warning `numpy was imported before aubadream on a CPU with SME` (arm64) | wrong matrix products: the 3D world can vanish | `import aubadream` before numpy, or set `OPENBLAS_CORETYPE=ARMV8` |
| `no encoder: put aubadream-render or ffmpeg on PATH` | neither is found | set `AUBADREAM_RENDER` or `AUBADREAM_FFMPEG`, or install FFmpeg |
| `frame_ms` above 1 in `render.json` | heavy Python per frame | precompute in setup (`ad.store`, `ad.bake`), fewer `settle` steps |

## aubadream-voice

| Error | Fix |
|---|---|
| `no pronunciation for: a, b` | add each word to a lexicon, or give `ipa` / `<phoneme>`; in SSML a document's lexicon works only inside `<lookup>` |
| `unknown voice "x"; have ...` | a preset, or a voice of the script's `voices` / `--cast` |
| `voices[0] (x): anatomy.scale 3 out of 0.65 to 1.25` | keep the named field in its range ([voice.md](voice.md)) |
| `the name "x" is taken` | name your voice anew and `extends` the preset |
| `lyric "ui" has 2 vowels` | one vowel per note; split it over two notes, or write a glide (`wi`) |
| `lyric "_" holds a vowel, but none was sung` | `_` needs a note before it in the same phrase |
| `<x> is not an SSML element` | only SSML 1.1 elements ([voice-markup.md](voice-markup.md)) |
| `json: unknown field "x"` | a misspelled field: see the JSON in the references |
| `something follows the JSON object` | one object a script: merge them, or run twice |
| a take with `warnings` (also `warning:` lines on stderr) | it rendered, but not as meant (a symbol said differently than typed, a limited level...): fix each ([voice-markup.md](voice-markup.md)) |
| `dream <id> version N has no voice` (`--voice-out`) | the dream holds none | pick a dream whose JSON has `voice` |
| `N syllables for M notes` (`render notes`) | one syllable per note whose midi > 0; prefer `sing` |

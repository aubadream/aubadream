# The delivery: `master`

Once the user approves the preview:

`python -m aubadream master --audio mix.wav [--ending end.py -- ...] [-o film.mp4]`

It writes `out/<film folder>-final.mp4` (a vertical film: `-vertical.mp4`):
H.264 high, BT.709, CRF 14 (vertical: CRF 17, 12M at most), AAC 384k, the
`youtube` profile. The mix is cut or padded to the film's length.

- Each shot is drawn in a process of its own, exact (FFV1), under
  `.aubadream/master/`, and compressed with loss once. Run it again after a
  fix: only the shots whose code, shaders, data or read videos changed are
  drawn (it says which and why). A video is seen when the shot opens it with
  Python or `cv2.VideoCapture`, or gives it to a program as `-i`. A changed
  image, font or other data file redraws all; a picture cv2 reads counts, and a
  part is refused ("changed while drawn") when a source changed while it was
  drawn: run it again. A variable of the film that
  changes the picture starts with `FILM_`.
- `--only a b`: draws these again and keeps the others. A delivery is
  refused while a kept one is stale (or still a slate's card); a draft warns.
  `--fresh`: all.
- `--draft`: CRF 18's quality (on the GPU's NVENC where it runs, else
  libx264), no ending, `out/<film folder>.mp4`; its shots serve the final.
- `--ending end.py`: a script of the film that adds a closing sequence. It
  gets a lossless host, then `-o OUT --crf N --audio-bitrate R` (and
  `--maxrate M` when vertical) and what follows `--`; it writes OUT.
- `--variant short`: a shorter cut of the whole film declared in `film.py`
  (`ad.film(..., variants={"short": lambda n: ad.variant(n, ...)})`,
  [video.md](video.md)), written to `out/<film folder>-short-final.mp4`. The
  shots are the film's own parts (shared with its master); the cut picks the
  film frame each of its frames shows. `--audio` is the cut's own mix, made
  with `FILM.variant("short").events(...)`: the long mix does not fit.
- `--jobs 2` cores' worth of shots at once, each once `--room 5` GB of
  memory are free: a shot asleep on the GPU (a ray march) counts for the CPU
  it really uses, so another paints beside it, up to the GPU's places more. A
  shot stopped for memory is drawn again alone. Each part's time is kept
  (`costs.json` beside the parts): the next master starts the longest first
  and draws painting shots while the GPU's places are taken. One master,
  check or render runs at a time on a machine: another waits.
- **It refuses** slates, a `DIRECTION.md` whose `- Imitated:` names no library
  dream ([directing.md](directing.md)), and any fault `check` reports (read from the parts it
  drew: nothing twice; [look-render.md](look-render.md)); `--draft` prints
  them and goes on.
- A folder of films may share, one level up, `outro/outro.py` (taken as the
  ending unless `--ending` or `--no-ending`) and `gate.py`, run with the mix
  and again with the delivered file when an ending added sound: its exit 1
  refuses the delivery. A bell is excused only where the film's
  `sound/meant.json` spans (plus 1 s of ring-out) cover at least 80 % of the 5 s
  window it is heard in.
- An ending script's picture is screened like the film's own, from where the
  delivered file leaves the film (the shared outro included): a fault refuses
  the delivery and the file is deleted. Fix the ending, or say what is meant in
  the film's last shot; `--no-ending` leaves it out.
- No such command: the package is older; use `render --profile master`.

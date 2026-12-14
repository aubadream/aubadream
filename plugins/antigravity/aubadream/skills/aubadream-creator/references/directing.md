# Directing: the plan, the helpers, the contract

For a film of more than a few shots. You are the director: the story, the
look, the shared kit, the sound and the last word are yours, whether or not
helpers draw.

## Start the folder

```bash
python -m aubadream new <folder> a1:2 a2:4 b1:2     # name:bars, in order
```

It writes `film.py` with each shot as a slate, `kit/`, `DIRECTION.md` (what the
film is), `CONTRACT.md` (what a helper is given), `shots/`, `dreams/` and a
`.gitignore`. It refuses a folder that already has one of them. `--fps 30`
for another frame rate. Films side by side may share `every-film.md` one level
up (what every one of them reads first): it heads `DIRECTION.md` and
`CONTRACT.md`.

A slate is a shot planned, not drawn:

```python
FILM = ad.film("a1", ad.slate("a2", bars=4, what="She unplugs: the city goes dark, block by block."))
```

Its card (name, bars, time, `what`, a head running over the beats) plays
where the shot will be. Once `shots/a2.py` exists it is the shot, and must
last those 4 bars: change both together. The whole film therefore plays from
the first day, the sound can be written against it, and `check` lists what is
missing. `master` refuses a slate.

## Imitation: every film names a dream

Aubadream's premise is imitation: a film never invents its look alone. The
Look of `DIRECTION.md` holds the field `- Imitated: ...`: at least one
library dream, its **id in `backticks`**, and what the film takes from each
(a wrapped line stays indented by two spaces):

```text
- Imitated: `<dream id>` (its ink line and flat shadow), `<dream id>` (the
  slow pan over the roofs).
```

Find them before the beat sheet, with the library tools
([library.md](library.md): `styles list`, `dreams list --q ... --no-code`,
the previews), then read and adapt them into `kit/` or the shots
([library-reading.md](library-reading.md)). Films set side by side with a
shared `gate.py` one folder up ([master.md](master.md)) are held to it:
`master` looks each id up on the server (signed in) and refuses the film
while the field is a placeholder, names no `backticked` id, or names one the
library does not hold; `--draft` only warns. A film alone, or made from
scratch because there is no account, is not refused: say so in the field.

## The order

1. Beat sheet: fill `DIRECTION.md` (its Look names what the film imitates:
   below), then `film.py`'s slates, one line each in `what`
   ([taste.md](taste.md), [timing.md](timing.md)).
2. `kit/`: colours, fonts, the lead character, shared props and sets. Only
   you edit it.
3. One reference shot, the hardest kind, written and looked at by you: it is
   worth more to a helper than any rule.
4. `render` the slates with the shot: judge the tempo, start the music.
5. Fill `CONTRACT.md`: the read-first list with real paths, the film's own
   rules.
6. Hand out the shots.
7. Verify each shot yourself, then the whole film.

## Helpers, when your agent can start them

Worth it from about six shots, and only after the kit and the reference shot
exist. Without helpers, the same order alone.

- One helper per act or per 3 to 5 shots, files that never overlap. No two
  writers on a file.
- Before the first: the cast is frozen (a sheet of every character the
  user saw, or at least their API), the key frame of the film drawn and
  judged, the tools to wait and to message allowed, disk room, `status`
  empty.
- No more helpers drawing at once than the GPU's places (2); others write
  sound, words or research.
- Their brief, and nothing they must guess:

```text
Draw the shots <a1, a2, a3> of the film in <folder>. Read CONTRACT.md there
first and follow it. Your prefix is <a>. Run every command in the foreground
with a 10 minute timeout, or `python -m aubadream wait <job>`; never a loop
or a sleep. Sketches go in lab/. While you work, `check --step 4`; one full
`check` at the end. A fault of aubadream itself: tell me, never work around
it. Report as CONTRACT.md says.
```

- Drawing commands take turns on the GPU by themselves; no helper renders or
  masters. An engine fault is fixed between two waves, never under running
  processes.
- After the first pass, the whole film previewed with its sound and shown to
  the user before any second pass.
- A helper's model matters: give drawing to a strong one.

## Verify, never trust a report

For each shot handed back: `look <shot>:0-<n>:<step>`, one or two frames at
full size, the cut into and out of it, then `check <shots>`. Send back the
frame and what is wrong in it, in words. Then on the whole film:

```bash
python -m aubadream look                  # every shot: do they read as one film?
python -m aubadream check                 # no fault before showing
python -m aubadream check --format 9x16   # a vertical version too: its window must not move inside a scene
```

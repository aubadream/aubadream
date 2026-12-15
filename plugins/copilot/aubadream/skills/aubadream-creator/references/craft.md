# Directing a whole film

A film that feels made, not generated, is picture, voice, music and
effects locked to one score. Aubadream ships a skill for each craft; load
the ones the film needs before planning it (they sit beside this one):

| Skill | Load it for |
|---|---|
| `aubadream-motion` | the story's shape, composition, type, colour, easing, transitions, camera, editing: **every film** |
| `aubadream-animation` | anything that is alive or drawn moving: characters, animals, acting, walks, lip sync, effects |
| `aubadream-music` | a soundtrack, a jingle, sound effects, the mix and its loudness |
| `aubadream-voice` | speech, narration, dialogue, song, a custom voice, mouths |

Loading a skill is not reading it: each `SKILL.md` is only the door.
Before planning, open every file its table marks **always**, then those
your case needs; the numbers, recipes and checks are there, not in the
`SKILL.md`. In the plan, list what you read and one rule from each.

If one is not installed, say so, and work from this skill's references.

## The order of work

Sound that is decided last never fits. Work in this order:

1. **Brief**: what the viewer should feel and remember; length in bars;
   the one idea, then one idea and one feeling a shot. Ask the user only
   for what changes the film.
2. **Script**: every word that will be said or shown.
3. **Voice takes first** (if any): their measured durations set the
   timing. Never guess how long a line lasts.
4. **Beat sheet** on the score: per shot, frame by frame: picture events,
   the words, the music's hits, the effects ([taste.md](taste.md),
   [timing.md](timing.md)). Every bar has a line. It goes into `film.py` as
   slates: the film plays, sound and all, before a shot is drawn
   ([directing.md](directing.md); helpers too).
5. **Picture**: shot by shot, `still` then `look`, until each reads.
   Date every sound moment in the shot's `EVENTS`.
6. **Music and effects** written to the beat sheet: the same bars, the
   hits on the picture's frames.
7. **Mix** on the events, **render**, check, then show the user.

## Sound onto the picture

`python -m aubadream events` writes `.aubadream/events.json`: the clock and
each event's `frame`. The sound is a script of its own (`sound.py`), run
outside `frame(f)`: `aubadream.audio.spot` gives every event name its sound,
on its frame, and stops on a name it does not know.

```python
import numpy as np
import aubadream as ad
from aubadream.audio import bed, foley, master, spot, studio, timing
from aubadream.audio.play import save_wav               # the engine writes the WAV
from aubadream.audio.synth import SR, edges, place

picture = timing.read()                                  # events.json
SOUNDS = {"land": spot.sound(foley.thud, db=-16, keep=True),
          "line": None}                                  # the voice, below
track = spot.lay(SOUNDS, picture)

bars = picture.frames // picture.bar
SONG = {"pad": [(b * 4, 4, p, 62) for b in range(bars) for p in ("F#3", "A3", "D4")],
        "bass": [(b * 4, 3, "D2", 100) for b in range(bars)]}  # write real notes: aubadream-music
music = studio.produce(SONG, studio.Cue(bars=bars, tonic="D", bpm=picture.bpm), out="out")

take = ad.say("bɔ̃ʒuʁ / sa va", "out/line", voice="female", language="fr-FR")
voice = np.zeros_like(music)
line = bed.read(take.path)
at = next(e.frame for e in picture.events if e.name == "line")
place(voice, edges(line * (0.5 / np.abs(line).max())), picture.sample(at))

music = bed.dip(bed.under(music, voice), track.punch(), 5)    # ducked line by line
final = master.master(music + voice + track.mix(bed.talking(voice)))
save_wav("mix.wav", final)
```

Then `python -m aubadream.audio verify mix.wav` (is every event heard?),
`python -m aubadream render --audio mix.wav` (AAC in the MP4, cut at the
video's end: check that each take ends before it) and `python -m
aubadream.audio mix.wav` for its figures. Once the user approves: `python -m
aubadream master --audio mix.wav` ([look-render.md](look-render.md)). Beds,
rooms, the maker list, and the listening board the user chooses takes from:
the `aubadream-music` skill (spotting), with the music and the effects.

## The quality bar, before showing it

- [ ] The first second shows the subject and something moves by frame 12.
- [ ] One idea and one feeling at a time, with air: nothing stacks facts,
      captions and effects ([taste.md](taste.md)).
- [ ] Every bar has an event, the last bars too: a title being read
      still asks for life elsewhere (the character reacts, a light, a
      leaf); no two neighbours of a `look` every 20 frames are the same.
- [ ] The hero is big enough to act: a character who carries a moment
      stands at least half the frame's height, with a closer framing (a
      cut) when the face speaks, painted at its size, with headroom.
- [ ] Raised arms clear the head; no posts or bars along the edges; no
      light right behind the head.
- [ ] A cut keeps what the hero is doing: the first frame after it holds
      the pose of the last frame before, or carries the same action on
      (look at both frames of every cut side by side).
- [ ] Every glow fades to nothing: no visible rim around a light, a moon
      or a vignette at full size.
- [ ] Every frame is whole at full size: nothing broken, floating,
      clipped or unreadable; no camera drift without a reason.
- [ ] `python -m aubadream check` reports no fault.
- [ ] Every designed picture change has its sound on the same frame.
- [ ] The voice is never covered; no line is cut by the film's end.
- [ ] The music has a beginning, a shape and an ending on the last bar.
- [ ] The mix's peak is under -1 dBFS and nothing is silent by accident
      (measure each bar).
- [ ] You looked at every sheet and measured every take; you cannot see
      motion or hear sound, so you say what you checked and **let the user
      judge** it: never call your own work good.

## Report to the user

Short: the MP4's path; the bars and what happens on each; the voices, the
music and where they come from; what you measured; what you could not
check; the dreams you imitated.

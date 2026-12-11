# Editing: when to cut, and what carries across

## Why cut

Walter Murch ranks what a cut must serve: emotion first, then story,
rhythm, where the eye is, the 2D screen plane, then 3D space (*In the Blink
of an Eye*, the "rule of six"). A cut is right when the viewer is ready for
the next information: the current shot has been read and its change made.

## Cut on the beat

Shots are whole bars, so every cut falls on a bar line: use it. Make the
hits inside a shot fall on beats (0, 10, 20, 30). The sound is told with
`EVENTS`; the music itself: skill aubadream-music.

## Kinds of cut

| Cut | Do |
|---|---|
| on action | cut 2 to 4 frames into a movement and continue it in the next shot, same direction and speed, from the matching place |
| match (shape or place) | the outgoing and incoming subjects share position and size to the pixel |
| match (motion) | something leaving right is followed by something entering left, same speed |
| contrast | wide to extreme close, dark to light, loud to silent: for a turn |
| smash | cut at the peak of one action into calm, or the reverse |
| jump | same framing, time skipped: only as a deliberate rhythm |

## Carry the eye

Know where the viewer looks on the last frame. Put the next focal point
there, or lead the eye there before the cut. When a cut changes size on
the same subject, change it a lot (30 degrees or a clear size step,
[camera.md](camera.md)).

## Cut on action across two shots

Each shot's `frame(f)` is pure, so continue motion by computing it from
one function of **film** frames, shared in a root module.

```python
# path.py
def ball_x(t):
    """Pixels, for film frame t."""
    return 200.0 + 38.0 * t
```

```python
# in frame(f) of the second shot, which starts at film frame 40
x = ball_x(40 + f)
```

## Sound across the cut: J and L

- **J cut**: the next shot's sound starts before its picture. Date an event
  in the outgoing shot, 4 to 12 frames before its end.
- **L cut**: the outgoing sound runs on under the new picture: give that
  event a length in its data.

```python
# in the outgoing 1 bar shot
EVENTS: list[ad.Event] = [(ad.BAR - 8, "next_room_tone", {}), (20, "line", {"tail": 30})]
```

The names and data are a contract with whoever makes the sound: skills
aubadream-music and aubadream-voice.

## Rhythm

- Shots of 1 or 2 bars; accelerate toward the climax (2, 2, 1, 1, then
  hits every beat) and let one longer, quieter shot follow it.
- A run of equal lengths is a pulse; break it where the story turns.
- Montage of very short shots (1 beat each): one simple image per shot,
  centred on the same point, or nothing is read.
- Never end a shot on a half-finished entrance unless cutting on action.
- Never fade between ideas.

## Check a cut

`look` the last 4 frames of one shot and the first 4 of the next on one
sheet: `look a:36,38,39 b:0,2,4 --columns 6`. Ask: is it clear where to
look? did anything jump that should not (a title's position, a horizon)?

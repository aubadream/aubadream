# Worked example: she notices us and waves

A complete 2-bar shot on the kit's mannequin (runs anywhere: no server).
Save as `shots/hello.py` in a film folder, then `python -m aubadream look
hello:0-80:4` and stills at 12, 22, 26, 58, 70.

## Exposure sheet

| Frames | Action | Principle |
|---|---|---|
| 0-8 | stand, breathing | moving hold |
| 8-12 | eyes widen, brows up | eyes lead |
| 12-18 | head lifts toward us | head follows, ease out |
| 18-22 | knees dip, arm swings back | anticipation |
| 22-26 | arm flies up past the pose | fast, ease in, overshoot |
| 26-30 | back to the wave | settle |
| 36, 42, 48, 54 | wave down, up, down, up: forearm, torso, head | counter motion |
| 56-60 | blink | on twos |
| 66-78 | arm falls, forearm and hand 3 f late | follow-through |
| all | hair swings from the motion; one breath in 80 f | secondary |

## The shot

```python
import math

import aubadream as ad
import aubadream.rig.mannequin as dream

FACE = {"eye_left": "wide", "eye_right": "wide", "eyebrow_left": "raised", "eyebrow_right": "raised"}
BLINK = {56: "half", 58: "closed", 60: "half"}

class Shot:
    n = 2 * ad.BAR
    EVENTS: list[ad.Event] = [(8, "notice", {}), (26, "wave", {}), (66, "drop", {})]

    def setup(self) -> None:
        r = self.rig = ad.Rig(dream, size=900, views=["three_quarter"])
        self.ground = ad.Shader("return vec4(c * (p.y > 1000.0 ? 0.85 : 1.0), 1.0);", c="#efe6d8")
        stand = r.pose("three_quarter.stand")
        seen = stand.turned({"head": -6, "neck": -3}).swapped(FACE)
        dip = seen.turned({"torso": 3, "head": 7, "arm_right_upper": 16, "arm_right_lower": -12,
                           "leg_right_upper": -9, "leg_right_lower": 18, "leg_left_upper": -9, "leg_left_lower": 18})
        up = r.pose("three_quarter.wave_up").swapped({"mouth": "smile"}).turned({"head": -6, "torso": -3})
        down = r.pose("three_quarter.wave_down").swapped({"mouth": "smile"}).turned(
            {"arm_right_lower": -8, "hand_right": -14, "head": 5, "torso": 3})
        over = stand.lerp(up, 1.09)                    # an explicit overshoot key
        end = stand.swapped({"mouth": "smile"})
        # (frame, pose, ease of the segment that arrives there)
        self.keys = [(0, stand, ad.linear), (8, stand, ad.linear), (12, stand.swapped(FACE), ad.linear),
                     (18, seen, ad.ease_out), (22, dip, ad.smooth), (26, over, ad.ease_in), (30, up, ad.smooth),
                     (36, down, ad.smooth), (42, up, ad.smooth), (48, down, ad.smooth), (54, up, ad.smooth),
                     (66, up.turned({"head": 3}), ad.smooth), (74, end.turned({"head": 4}), ad.smooth),
                     (78, end, ad.smooth)]
        self.late = r.chain("arm_right_lower", "hand_right")

    def at(self, f: float) -> ad.Pose:
        for (a, pa, _), (b, pb, ease) in zip(self.keys, self.keys[1:]):
            if f < b:
                return self.rig.key(f, [(a, pa), (b, pb)], ease)
        return self.keys[-1][1]

    def motion(self, f: int) -> tuple[ad.Pose, float]:
        g = ad.ons(f, 2)
        p = self.at(g)
        if g >= 62:
            p = p.take(self.at(g - 3), self.late)       # follow-through on the way down
        b = math.sin(2 * math.pi * g / 80)             # one breath in 3.3 s
        return p.turned({"shoulder_right": -2 * b, "shoulder_left": 2 * b, "torso": 1.2 * b, "head": -1.2 * b}), 0.0

    def frame(self, f: int) -> ad.Screen:
        p = self.rig.alive(f, self.motion, ("hello",), blinking=False)   # hair swings from the motion
        shut = BLINK.get(ad.ons(f, 2))
        if shut:
            p = p.swapped({"eye_left": shut, "eye_right": shut})
        return self.rig.draw(ad.Screen().layer(self.ground), p, x=960, y=1000, scale=1.0)
```

## What the checks showed

- Joint steps of the waving hand: still, then 25, 24, 117, 288 px a
  drawing into the overshoot, then 19 and less: slow out of the
  anticipation, fast, settle.
- Every drawing changes pixels (breath alone about 5000 of them).
- The weakness to say to the user: the face is small at this scale; a
  closer framing or a bigger character would carry the acting.

Replace the mannequin by a library character, downloaded, read and adapted
first (aubadream-creator, `references/recipes.md`; `from dreams import hero`):
the same keys, its drawings.

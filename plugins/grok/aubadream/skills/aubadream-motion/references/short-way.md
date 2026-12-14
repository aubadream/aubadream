# The short way is the motion designer's way

When you take a shortcut, take the one a motion
designer would, in 2D and in 3D. A model's first idea is the cheapest thing
that technically shows the event: a swap, a flash, a fade, a pop, a disc.
A viewer reads each as cheap in the first second.

| The cheap way | The motion designer's way |
|---|---|
| a scroll made of pre-painted steps swapped | one tall plate offset every frame, eased: `plate.at(x, -y)`; on a 3D surface, a uniform added to the texture's v |
| a flash to white or black to change shot | a cut on action, a match cut, or a designed transition ([transitions.md](transitions.md)) |
| an object that appears | it enters by a gesture from where it was: taken out, slid in, grown from its source; it leaves the same way |
| text appearing near a moving pen or cursor | the reveal follows the tip: the same keys drive the pen, the letters and the sound's event |
| a new character who acts at once | a bar to see who it is, doing nothing else |
| words fading in on black for a title or the ending | kinetic type, the ground alive ([kinetic-type.md](kinetic-type.md)) |
| plain discs or rectangles for buttons and apps | real icons and labels; the library's interface dreams |
| a hand going straight to its target | an arc around the body, a small anticipation, a settle |
| a limb left where the maths put it | it rests with gravity: along the body, on the thing it touches |
| the same ease on every move | an ease for each intent ([easing.md](easing.md)), the overshoot on the lead only |
| a cut between two framings of one room | one camera move ([camera.md](camera.md)) |
| a body or an object held up by nothing | it touches what holds it, and in 3D the contact is declared and measured |

## Before writing a shot

List what appears, what leaves, what changes and how the shot hands over to
the next. For each line, write how a motion designer would do it: in how
many frames, from where, with which ease. A line that says "appears",
"switches" or "fades" is not done.

## Check

`python -m aubadream check` finds flashes to white, fades, dissolves and a bare
end card, and `master` refuses them. It does not see a pop or a swap: `look`
every frame of each entrance, hand-over and ending (`look s2:0-16:1`). If one frame is empty, white or black without a reason,
or a thing exists in one frame and not in the one before with no gesture,
it is the cheap way: redo it.

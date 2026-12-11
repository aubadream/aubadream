# Designing a being on a rig, so it is not a puppet

The kit's rig templates and mannequin are a skeleton with adult human
proportions, drawn as plain capsules. A model that copies them draws a
wooden doll: thin stick legs, a small head, a ring at every joint, a face
made of loose circles. Design the being first; the skeleton follows it.

## Proportions before any drawing

Count the being's height in heads, then move the template's joints:

| Being | Heads tall | Head and body |
|---|---|---|
| cute cub, mascot, chibi | 2.5 to 3 | head as wide as the body or wider; legs short |
| cartoon animal or child | 3 to 4.5 | big head, pear torso |
| cartoon adult | 5 to 6 | longer legs, shoulders wider than hips |
| realistic adult | 7 to 7.5 | measured: `python -m aubadream.anatomy table` |

"A little fox" is a cub: 3 heads, never the template's adult.

## Silhouette

- Fill the drawing black: the species and the pose must still be named.
- Torso a pear, wider at the hips, one smooth mass: not a chest plate over
  a waist over a pelvis. The neck goes under the head, never behind a
  chest that covers it.
- Limbs thick and tapered (the shoulder end about twice the wrist), paws
  and feet oversized.
- The tail is big, curved, outside the body's outline in every view.
- Ears, muzzle and fur ruffs are the **head's own outline**: a cheek ruff
  is a jagged stretch of that outline, never a separate circle laid on the
  face. Features sit inside it, symmetric about the face's axis.

## Joints without rings

Each piece stays round at its pivot (the rig's joint check wants it), but
the child's end toward its parent is **not inked**, and is half a stroke
narrower than the parent's end: the parent's line then draws the outer
elbow, and no ring crosses the limb.

```python
import math
import cairo
from aubadream.ink import Cel

def inked_open(cel: Cel, outline, pivot: tuple[float, float], radius: float, width: float) -> None:
    """Ink the path `outline()` makes everywhere but in a disc at the pivot
    shared with the parent: no ring at the joint."""
    cel.ctx.save()
    cel.ctx.new_path()
    cel.ctx.rectangle(0, 0, SPACE, SPACE)
    cel.ctx.new_sub_path()
    cel.ctx.arc(pivot[0], pivot[1], radius + width, 0, 2 * math.pi)
    cel.ctx.set_fill_rule(cairo.FILL_RULE_EVEN_ODD)
    cel.ctx.clip()
    cel.ctx.new_path()
    outline()                       # adds the piece's closed path again
    cel.ink(width, INK)
    cel.ctx.restore()

near = r0 - width / 2               # r0: the parent's radius at this joint
limb(cel, joint, end, near, r1)     # your path: round at both ends
cel.paint(FUR).shade(FUR_DARK, -6, -5)
inked_open(cel, lambda: limb(cel, joint, end, near, r1), joint, near, width)
```

Use it on every piece that hangs from another: upper arm on the torso,
forearm, paw, thigh, shin, foot, neck, tail pieces. The root (the torso)
and the free tips are inked all round. Paws and the head follow the same
rule where they meet their parent.

## Check before animating

1. `python -m aubadream.rig check`: no open joint.
2. `python -m aubadream.rig pose front.stand -o stand.png`, and a bent
   pose (`front.wave_up`, `side.sit`): at full size, no ring, no plate, no
   floating disc; the silhouette names the being.
3. Building every view at a large size can exhaust memory: build only the
   views you pose (`ad.Rig(dream, views=[...])`) at the size you show.

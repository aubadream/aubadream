# The 3D check

The 3D part of `check` ([look-render.md](look-render.md) has the rest): what a
still does not show, a hand inside a torso, a back above the mattress, a
camera inside a wall. Run it after each 3D shot and before showing a film;
read every line.

```bash
python -m aubadream check                  # every frame of every shot
python -m aubadream check s03 s07:24-72    # those
python -m aubadream check --step 4         # a quick 3D pass: one frame in four
```

About 0.1 s a frame for 40 moving solids; a scene that did not change is not
measured again. A range's end is excluded and may reach the frames a shot
goes on under the next one's transition.

It runs each `frame(f)` without marching, measures the scenes shot by
`sdf.shoot` on the GPU, prints one line per fault with the frames it lasts,
writes `.aubadream/check.json`, and exits 1 on any fault.

```text
s21 36-95      through  her.forearm_r into her.torso  4.9 cm
s14 0-95       floats   her.chest off mattress  5.4 cm
s31 12         camera   the camera is inside wall
```

| Fault | Means | Fix |
|---|---|---|
| `through` | two solids overlap by more than their `give`; the number is how thick the overlap is (a ball sunk 2 cm into the floor: 2 cm) | move the part, bend the path (an arc), change the pose |
| `floats ... off x` | a contact declared with `on=` is more than 1 cm apart | lower or move it until it rests; check each part, not the whole body |
| `touches nothing` | a being rests on nothing | give it a support, or `flies=True` if it flies |
| `camera` | the eye is inside a solid or within 2 cm | move the camera or its path |
| `radius` | the shape sticks out of its `center`, `radius` (often a uniform moves it while `center` stays) | compute `center` from the same numbers as the uniform, or enlarge the sphere: the picture and every other measure are wrong until then |

## Say what is meant

Every pair of solids is checked unless you say otherwise; floors and walls
among themselves are not.

| Declare | When |
|---|---|
| `joined=("her.torso",)` | the two overlap by construction: the parts meeting at a joint; an eye in its socket. A name, or a being for all its parts |
| `on=("mattress",)` | it must touch that: feet on the floor, a back on the bed, a cup on its saucer, a hand on what it holds |
| `give=0.03` | others may sink that deep: a mattress, a cushion; a grip 0.005 |
| `flies=True` | it may touch nothing: a bird, a spark |

Declare what is true of the world, never to silence a real fault: a
`joined` or a large `give` added to make a line disappear hides the very
thing the viewer sees.

Add `on=` for every contact the picture promises. Without it only "this
being touches something" is checked: a body may rest on its heels while its
back hovers.

## What it cannot see

- Only declared solids: not 2D drawings, rigs, plates or other shaders.
- Nothing between two frames: a very fast thing can jump through another.
- Distances that are far from exact (stretched or displaced shapes) are
  measured only roughly; what is thinner than about 1 mm may be missed.
- Whether the motion is right. Sliding feet: `python -m aubadream.anatomy
  motion` on their tracks ([anatomy.md](anatomy.md)).

## Render

`render` runs the check first when a shot uses `aubadream.sdf` and prints
the faults: a quick pass (one frame in six) before another profile, every
frame before `--profile master`, which is refused while one remains.

## Errors

| Error | Fix |
|---|---|
| `more than 48 different 3D shaders` | a moving number is written into the GLSL: pass it as a uniform |
| `joined/on name [...], which no solid of the scene is` | a misspelled name |
| `uniforms [...]: these names are the renderer's` | rename them (`uSomething`): `f`, `k`, `p`, `turn`, `rect`, `screen`, `noise`, `ad...` and a few more are taken |
| `sdf: solid 'x' does not compile` / `the scene's defs ... do not compile` | the GLSL named, with the driver's message |
| `on=... between two unbounded solids cannot be measured` | give one of them `center` and `radius` |
| `<shot>.frame(f) failed past its end` | a transition leaves this shot: `frame(f)` must still draw for `f >= n` (`min(f, self.n - 1)` where you index) |

# Body kits: humanoids from numbers

A being seen moving is one soft skin: [soft-body.md](soft-body.md).

## A humanoid from the body kit

The library holds a body kit: one dream (part `character.body_*`) whose
code nests 21 child dreams (face, eye, pupil, brow, nose, mouth, chin,
neck, torso, arm, leg, bottom, hair, beard, moustache, cap, beanie, hat,
necklace, bracelet, watch). Each child is one mathematical function of
named, bounded numbers; its parts (`character.face_oval`,
`character.hat_bowler`...) are presets fitted on tracing sheets, not
drawings: change any number, blend two presets, drive a number per frame.

1. Find it: `aubadream dreams parts --name character.body` (its dream id),
   then download it as `body_kit` (`from dreams import body_kit as body`)
   with its 21 kits beside it (`body_face`, `body_eye`...), each read and
   adapted ([recipes.md](recipes.md), "Its kits"). Nothing in a film
   fetches a kit's code at run time: if the module does, delete that code.
2. A figure, front view, as polylines: `body.figure(face="oval",
   hair="bob-side-swept", cap="classic-six-panel", bottom="joggers",
   arm_left={"shoulder": 120, "elbow": 30}, eye_p={"open": 0.2},
   mouth_p={"smile": 1})`; `None` leaves a part out; `<part>_p` sets any of
   that part's numbers. `body.kit_render(shape, size)` is straight RGBA.
3. What a part offers: `body.kit_family("hat").presets` and `.space`
   (each number's bounds and meaning, `Pick` for structures);
   `kit_family(name).shape(preset, **numbers)` draws a part alone,
   `.mix(a, b, t)` blends two presets (a morph, an in-between).
4. Drivable numbers: eye `open`, pupil `look_x`/`look_y`, brow `raise`/
   `angle`, mouth `open`/`smile`, arm `shoulder`/`elbow`/`wrist`, leg
   `hip_*`/`knee_*`/`ankle_*`, hair `sway`, beard `sway`, necklace `sag`/
   `swing`, watch `hour`/`minute`, hats `tilt`. Arms and legs give their
   rig pieces with pivots (`arm_pieces`, `leg_pieces` in their modules).

Gotchas: render a figure once per pose in `setup()` and keep the plates;
figure() builds polylines with cairo on the CPU, not in `frame(f)`. The
kit draws front views (caps, beanies and torsos also `turn`), part by
part: take its shapes and faces; a being that moves, or is seen from the
side or the back, is a soft body ([soft-body.md](soft-body.md)).

## A 3D humanoid from the body kit 3D

A second kit (part `character.body_everyman`...) builds bodies in 3D:
seven child dreams (head, neck, torso, arm, hand, leg, foot, 25 shapes
each) are GLSL signed distance functions; `figure()` nests them by anchors
and every joint is a GLSL uniform, so the figure is one aubadream Shader
layer that poses and animates without recompiling, from any view.

1. Find it: `aubadream dreams parts --name character.body_everyman`, then
   fetch it as `body3d` ([recipes.md](recipes.md); self-contained).
2. In `setup()`: `self.nodes = body3d.figure(**body3d.CAST["athlete"])`
   or slot by slot: `figure(head="head-06-heart", arm={"preset": "arm-03",
   "muscle": 1.4}, leg_l={"knee": 40})`; `body3d.joints(self.nodes)` lists
   every joint uniform with its value.
3. In `frame(f)`: `over(ad.Screen(), ground, body3d.shader(self.nodes,
   view, zoom, ctr, col="#c8a58a", **joints))`: view `"front"`, `"three"`,
   `"side"`, `"back"` or `(yaw, pitch)`; zoom in pixels per head; ctr the
   point `(x, y, z)` in heads at the frame's centre; joints by uniform
   name in degrees:
   `arm_r_elbow`, `arm_l_raise`/`swing`/`twist`, `leg_l_knee`, `hand_r_index`
   (`middle`, `ring`, `pinky`, `thumb`; 180 = a fist), `hand_l_flex`,
   `foot_r_toes`/`flex`, `head_nod`/`turn`/`tilt`, `neck_nod`, `torso_bend`/
   `side`/`turn`, `torso_drop` (heads, kneeling or a crouch).
   `body3d.pose("wave", head_turn=20)` gives a pose of `POSES` as joints.
4. Shapes: `kit_family("torso").presets` / `.space` / `.rig`; a family's own
   dream also gives `glsl(preset, prefix)`, the part's GLSL alone, and
   `mix(a, b, t)` to blend two measured shapes.

Measured against real adults (`aubadream.anatomy`), the
kit's everyman is off: hands ~36% too long, a chest ~45% too wide over
too narrow shoulders, legs fused to knee height, arms melted into the
torso, and a walk whose feet float and skate. Check any figure you build
from it ([anatomy.md](anatomy.md)) and fix the numbers before using it.

Gotchas: unit 1 = a head's height, the figure faces +Z, its right at -X,
origin at the torso's waist cut (the soles are ~4.1 below). A pose keeps
the waist in place: lower it with `torso_drop` so a bent leg reaches the
ground. One figure costs ~0.2 s a 1080p frame on the GPU.

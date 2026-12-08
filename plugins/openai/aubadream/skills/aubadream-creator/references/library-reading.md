# Reading a dream

What each field of a fetched dream gives you. Finding it:
[library.md](library.md).

- `code`: a Python module of functions that return plates, layers,
  shader layers or world parts, built on the `aubadream` kit; it runs with
  the package version in `aubadream_version`. Where to call each
  function: one that returns an array (an image, a layer, a mask) paints,
  so call it in `setup()` inside `ad.cache`; one that takes `f` and
  returns a `Shader`, a placed plate or `Ellipsoid` parts draws on the
  GPU, so call it in `frame(f)`. The module's docstrings confirm it.
- `attributes`: `<type>.<name>` = value (`character.pose` = `kneeling`):
  the specifics the closed lists cannot say. Search by name with
  `--attribute character.pose`; values are not searchable yet.
- `density`: `level` (minimal to saturated) says how full the frame is;
  `ppi` the detail.
- `preview`: a 512x512 PNG, JPEG or GIF in the storage, or null.
- `images`: more pictures in the storage, 0 or more. A dream the dream
  factory made (keys under `factory/<run>/`) has the generated picture
  its code imitates first (`reference.png`): compare it with the preview
  to see how close the code is. A rigged one holds its model sheets
  instead ([rigs.md](rigs.md)).
- `parts`: its elements drawn alone, back to front, each `{"name",
  "image", "function"}` (`character.hairs_back`, its PNG, the function
  `draw_hairs_back` of the code). A factory dream's module has one
  `draw_<name>(size)` per part, `pieces(size)` (part name to RGBA uint8
  array) and `preview(size)`, all painted with numpy: call them in
  `setup()` inside `ad.cache`. Dreams the factory made before
  2026-12-03 15:00 have no parts; their piece images follow the reference
  in `images` (`pieces/01-<name>.png`...).
- `rig`: a being or an object made to be animated: [rigs.md](rigs.md).
- `audio` and `voice`: recordings in the storage, and a voice's
  definition: [voice.md](voice.md), "Library voices";
  [music-dreams.md](music-dreams.md).
- A `shader` dream is a material (steel, oak, glass, skin, lava...):
  `shader(view, variation, amount, variation2, amount2, preset, scale,
  seed, spin, t0, exposure, rect)`, all keywords with defaults, returns a
  `Shader` layer (`view` `ball`, `swatch` or a map name); `variation` is
  `clean` or a surface state laid on top (dirty, wet, rusted, snowy...:
  attribute `shader.variations` lists the ones that suit it, two
  combine); `defs()` hands its GLSL (`material(uv)`, `surf(uv)`,
  `surfn(uv, step, out normal)`, `shade(...)`) to your own
  `Shader(snippet, defs=...)` to dress your shapes; its parts are its PBR
  maps (`shader.base_color`, `shader.normal`...). The module's docstring
  has the last word.
- An `interface` dream is a screen's UI (an OS, a phone, an app) you
  drive: [interfaces.md](interfaces.md).
- Every update is a new version; `dreams versions <id>` lists them.

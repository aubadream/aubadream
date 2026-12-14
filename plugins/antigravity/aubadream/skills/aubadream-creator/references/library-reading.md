# Reading a dream

What each field of a fetched dream gives you. Finding it:
[library.md](library.md).

- `code`: a Python module of functions that return plates, layers,
  shader layers or world parts, built on the `aubadream` kit; it runs with
  the package version in `aubadream_version`. Where to call each
  function: one that returns an array (an image, a layer, a mask) paints,
  so call it in `setup()` inside `ad.cache`; one that takes `f` and
  returns a `Shader`, a placed plate or `Ellipsoid` parts draws on the
  GPU, so call it in `frame(f)`. The module's docstrings describe it.
- `attributes`: `<type>.<name>` = value (`character.pose` = `kneeling`):
  the specifics the closed lists cannot say. Search by name with
  `--attribute character.pose`, by words in any value with `--q`.
- `density`: `level` (minimal to saturated) says how full the frame is;
  `ppi` the detail.
- `preview`: a 512x512 PNG, JPEG or GIF in the storage, or null.
- `images`: more pictures in the storage, 0 or more; a rigged dream's
  are its model sheets ([rigs.md](rigs.md)).
- `parts`: its elements drawn alone, back to front, each `{"name",
  "image", "function"}` (`character.hairs_back`, its PNG, the function
  `draw_hairs_back` of the code). Many modules have one
  `draw_<name>(size)` per part, `pieces(size)` (part name to RGBA uint8
  array) and `preview(size)`, all painted with numpy: call them in
  `setup()` inside `ad.cache`. Some dreams have no parts.
- `rig`: pieces made to be animated: [rigs.md](rigs.md) (a being is one
  skin: [soft-body.md](soft-body.md)).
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
  describes the rest.
- An `interface` dream is a screen's UI (an OS, a phone, an app) you
  drive: [interfaces.md](interfaces.md).
- Every change is a new version; `dreams versions <id>` lists them.
- `parent`: the dream it was made for; a dream's kits are its children
  ([recipes.md](recipes.md), "Its kits").

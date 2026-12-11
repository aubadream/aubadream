# Interfaces: a screen in the film

A dream of type `interface` is a user interface you drive: an operating
system's desktop, its windows, taskbar and menus, an app, a website. Its
code is one state object you change, a renderer, and a scenario in frames.
Use it for app presentations, tutorials, a screen-recording look, a cut
inside a montage. Find them with `aubadream dreams list --type interface`;
their animations are of type `interaction` (a pointer and keys drive it).

Each heading below gives its dream's storage prefix (its preview's key):
find the id with `aubadream dreams list --type interface --no-code`, and
its module name in the snippet (the prefix in snake_case). In a film,
download it into `dreams/` under that name, with its kits beside it, read
and adapt them ([recipes.md](recipes.md)); the snippets import it. A hit id
must be on screen when the script reaches it: the error lists those that
are (`os.hits()`).

Windows and macOS are here; Ubuntu and Fedora:
[interfaces-linux.md](interfaces-linux.md); iOS and Android:
[interfaces-mobile.md](interfaces-mobile.md).

## Windows 11 (`claude/interface-windows-11/`)

Read the module's docstring first: it lists every field, app and hit id.

```python
from dreams import interface_windows_11 as w   # dreams/interface_windows_11.py

os = w.OS(1920, 1080, theme="light")     # "dark", or {"accent": "#c42b1c"}
os.wallpaper = "bloom"                   # "bloom-dark", "glow", "#rrggbb", a picture
os.taskbar.pinned = ["explorer", "browser", "myapp"]
os.register(w.App("myapp", "My App", w.tile("M", "#7c3aed"), w.draw_viewer, size=(1200, 760)))
os.open("myapp", content="my_screenshot.png")   # your app inside a real window
os.process("My App", cpu=12.5, memory=812.0, group="apps")

s = w.Script(os, fps=24)                 # what the user does, in frames
s.click("start").type("note").key("enter").type("Hello!").wait(12)
s.move("window:2:max").wait(10).click("snap:left").live()
```

- Targets are hit ids (`os.hits()`): `start`, `taskbar:<app>`,
  `start:pinned:<app>`, `window:<id>:close|max|min|title|tab:<i>`,
  `snap:<zone>`, `menu:<i>`, `desktop:<i>`; the planned state is
  `s.plan` (`s.plan.window("notepad").id`).
- Motion is Windows 11's: windows open in 8 frames from 94%, minimize into
  their taskbar button, the Start menu rises 90 px; `s.events` dates the
  clicks and keys for the sound.
- In a Shot, `w.KitPlayer(s)`: `setup()` turns every distinct layer into a
  plate (GPU memory, not RAM), `frame(f)` only poses them. Set `n` to
  `s.n` (pad the script with `wait`). A long typed text makes one window
  plate per character: keep typing short or the window small.
- Your own content: an App's `draw(p, win, box)` paints with the Painter
  `p` (`p.c` cairo in logical px, `p.text`, `p.glyph`, `p.icon`, `p.box`,
  `p.image`, `p.hit`); a browser page or viewer takes a picture or a
  callable. Sizes are Windows' at 100%; `scale` defaults to height / 1080.
- `w.live(os)` opens it in a window (tkinter) to click by hand.

## macOS 27 Golden Gate (`claude/interface-macos-27/`)

The same shape as Windows 11 (read the docstring first), in macOS's terms:
menu bar, Dock, Spotlight, Control Center, Siri, Liquid Glass, points.
It imports two kits, its children: `claude/interface-macos-27-icons/`
(the base, the theme, 137 symbols `GLYPHS`, 61 icons `APP_ICONS` in four
styles) and `claude/interface-macos-27-wallpapers/` (the traced
wallpapers). Its `from . import` lines name them `interface_macos_27_icons` and
`interface_macos_27_wallpapers`: download each beside it
([recipes.md](recipes.md), "Its kits").

```python
from dreams import interface_macos_27 as m

os = m.OS(1920, 1080, theme="light", accent="purple")   # or "dark"; scale = height / 900
os.wallpaper = "golden-gate"            # "golden-gate-dark", "bridge", "bridge-dusk", a picture
os.theme.glass_mode = "tinted"          # Liquid Glass "clear" or "tinted"
os.theme.icons = "dark"                 # icon style: default, dark, clear, tinted
os.dock.apps = ["finder", "safari", "notes", "myapp"]; os.dock.magnify = 1.6
os.register(m.App("myapp", "My App", m.tile("M", "#7c3aed"), m.draw_generic, size=(1200, 760)))
os.open("myapp", content="my_screenshot.png")
os.open("safari", url="northwind.example", page="landing.png")

s = m.Script(os, fps=24)
s.click("dock:notes").type("Launch plan").key("enter")       # the Dock icon hops while it launches
s.key("cmd+space").type("saf").key("enter")                  # Spotlight
s.move(f"window:{s.plan.window('safari').id}:zoom").click("tile:right")
s.siri("When is the tour?", "Friday, says your note.")       # the glowing edge, the panel
```

- Hit ids: `dock:<app>`, `menubar:<title>`, `extra:<item>`, `menu:<i>`,
  `spotlight:result:<i>`, `tile:<zone>`, `cc:<key>`, `siri:close`,
  `window:<id>:close|min|zoom|title|nav:<place>|file:<i>|page:<pane>...`;
  keys `cmd+space`, `cmd+q`, `cmd+w`, `cmd+n`, `cmd+t`, `cmd+m`, `siri`.
- Motion is macOS's: windows zoom open from 90% (a spring), minimize to
  their Dock tile, glide to a tile; menus fade in 3 frames.
- A Shot is whole bars: pad the script with `wait` to a multiple of the
  bar (40 frames by default) and set `n` to `s.n`.

# Interfaces: Linux desktops

The same shape as Windows 11: read [interfaces.md](interfaces.md) first.

## Ubuntu 26.04 Resolute Raccoon (`claude/interface-ubuntu-26/`)

The same shape again (read the docstring first), in GNOME 50's terms: the
black top bar, the Ubuntu Dock, the Activities overview and its search, the
app grid, Quick Settings, the calendar menu, libadwaita windows. It
imports two kits, its children: `claude/interface-ubuntu-26-icons/` (the
base, the Yaru theme, 197 Adwaita symbolic icons `GLYPHS`, 78 Yaru icons
`APP_ICONS`) and `claude/interface-ubuntu-26-wallpapers/` (the traced
raccoon wallpapers). Its `from . import` lines name them
`interface_ubuntu_26_icons` and `interface_ubuntu_26_wallpapers`: download
each beside it ([recipes.md](recipes.md), "Its kits").

```python
from dreams import interface_ubuntu_26 as u

os = u.OS(1920, 1080, theme="light", accent="orange")   # "dark"; 10 Yaru accents; scale = height / 1080
os.wallpaper = "raccoon"                 # "raccoon-dark", "raccoons", "raccoon-plain", a picture
os.dock.position = "bottom"; os.dock.extend = False; os.dock.size = 40   # Settings > Ubuntu Desktop
os.desktop_icons.position = "top-left"
os.register(u.App("myapp", "My App", u.tile("M", "#7764d8"), u.draw_generic, size=(1200, 760)))
os.open("myapp", content="my_screenshot.png")
os.open("firefox", url="northwind.example", page="landing.png", tabs=["Northwind"])

s = u.Script(os, fps=24)
s.click("dock:files").double_click("window:3:file:1")        # the third window; Mutter opens it
s.search("term").key("enter").type("fastfetch").key("enter")  # Super, the overview's search
s.key("super+left").click("panel:quick").click("qs:dark")     # tiling, Quick Settings' Dark Style
s.notify("Export finished", "clip.mp4 is ready", "myapp", actions=["Open"]).alt_tab()
```

- Hit ids: `panel:activities|clock|quick`, `qs:<toggle>`, `dock:<app>|apps|trash`,
  `overview:window:<id>`, `grid:<app>`, `result:<i>`, `menu:<i>`,
  `window:<id>:close|min|max|title|nav:<place>|file:<i>|pane:<name>|accent:<name>|row:<title>...`;
  keys `super`, `super+a`, `alt+tab` then `alt`, `ctrl+alt+t`, `super+left|right|up|down`,
  `ctrl+alt+left|right` (workspaces), `volume_up` (the OSD), `super+l` (lock).
- Motion is Mutter's: windows open from 80 % in 5 frames, close in 4,
  minimize into their dock icon in 6; the overview zooms the workspace into
  its card in 6; banners drop with a small overshoot. Pad to whole bars.
- Ubuntu Sans is used when installed; otherwise Noto Sans or Segoe UI stand in.

## Fedora 45 Xfce (`claude/interface-fedora-xfce-45/`)

The same shape again (read the docstring first), in Xfce 4.20's terms: the
dark top panel (Applications menu, tasklist, pager, tray, battery, clock,
the user's session menu), the launcher bar at the bottom, xfdesktop's
icons and menu, xfwm4's frames (title bar with the window menu, shade,
hide, maximize, close in any layout), xfce4-notifyd, the log out dialog.
It imports two kits, its children: `claude/interface-fedora-xfce-45-icons/`
(the base, the themes Adwaita, Adwaita-dark, Greybird, Greybird-dark, the
symbolic `GLYPHS`, 153 icons `APP_ICONS`: launchers, Settings Manager,
menu categories, Adwaita folders) and `claude/interface-fedora-xfce-45-wallpapers/`
(`fedora-45`, the default cleaned from a screenshot; `xfce-mouse`; two
classics; colours and gradients in xfdesktop's styles). Its `from . import` lines
name them `interface_fedora_xfce_45_icons` and
`interface_fedora_xfce_45_wallpapers`: download each beside it
([recipes.md](recipes.md), "Its kits").

```python
from dreams import interface_fedora_xfce_45 as x

os = x.OS(1920, 1080, theme="light")    # "dark", "Greybird", "Greybird-dark"; accent="teal"
os.wallpaper = "fedora-45"; os.wallpaper_style = "zoomed"
os.panel.position = "top"; os.panel.plugins.insert(5, "pulseaudio")
os.dock.items = ["show_desktop", "|", "terminal", "file_manager", "web_browser", "appfinder", "|", "home"]
os.settings.title_align = "left"; os.settings.buttons = "O|HMC"; os.settings.workspaces = 2
os.register(x.App("myapp", "My App", x.tile("M", "#3584e4"), x.draw_generic, size=(1200, 760), category="Office"))
os.open("thunar", location="Documents"); os.open("myapp", content="my_screenshot.png")

s = x.Script(os, fps=24)
s.click("dock:file_manager").double_click("window:1:file:1")              # the button sinks, Thunar fades in
s.click("panel:applications").move("appmenu:0:6").click("appmenu:1:2")   # Settings > Appearance
s.key("alt+f3").type("task").key("enter")                                 # the Application Finder
s.key("super+left").alt_tab().switch(1)
```

- Hit ids: `panel:applications|task:<id>|systray|power|pulseaudio|notifications|clock|actions`,
  `pager:<i>`, `appmenu:<level>:<i>`, `menu:<i>`, `submenu:<i>`, `dock:<launcher>`, `desktop:<i>`,
  `window:<id>:menu|shade|min|max|close|title|menubar:<title>|nav:<place>|file:<i>|item:<name>|tab:<i>|set:<control>...`;
  keys `super`/`alt+f1` (the menu), `alt+f2`, `alt+f3`, `ctrl+alt+t`, `super+e`, `ctrl+alt+d`,
  `ctrl+alt+l`, `ctrl+alt+delete` (log out), `alt+space`, `super+arrows`, `ctrl+f1..f4`.
- Settings dialogs act on the desktop: Appearance's Style, Desktop's background and icons,
  Window Manager's title alignment, Panel's position, size, dark mode and autohide, Workspaces.
- Motion is Xfce's, quick: windows fade in over 3 frames, minimize to their tasklist button in 5;
  menus in 2; notifications fade in over 6. Pad to whole bars.
- Noto Sans is used when installed; otherwise DejaVu or Segoe UI stand in.

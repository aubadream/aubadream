# Interfaces: phones and tablets

The same shape, driven by a finger: read [interfaces.md](interfaces.md)
first.

## iOS 27 (`claude/interface-ios-27/`)

The first mobile OS, the same shape driven by a finger instead of a
pointer (read the docstring first): an iPhone 17 Pro or an iPad Pro
11-inch, upright or lying down, in its frame on a backdrop or the screen
alone. It imports two kits, its children: `claude/interface-ios-27-icons/`
(the base, the theme, 45 app icons in the four Home Screen styles, the
glyphs) and `claude/interface-ios-27-wallpapers/` (the sheets traced from
the Home Screen, the landscape silk). Its `from . import` lines name them
`interface_ios_27_icons` and `interface_ios_27_wallpapers`: download each
beside it ([recipes.md](recipes.md), "Its kits").

```python
from dreams import interface_ios_27 as i

os = i.OS(1920, 1080)                                  # phone, portrait (the default), framed on a backdrop
os = i.OS(1920, 1080, orientation="landscape")         # the phone lying down
os = i.OS(1920, 1080, device="tablet", orientation="landscape")   # or "portrait"
os = i.OS(1080, 1920, fit="screen")                    # the screen alone, a vertical video
os.finish = "cosmic_orange"; os.backdrop = ("#1c1c1e", "#3a3a3c")
os.set_appearance("dark"); os.theme.icons = "tinted"; os.theme.icon_tint = "mint"
os.register(i.App("myapp", "My App", i.tile("M", "#7c3aed"), i.draw_generic, data={"content": "screen.png"}))
os.open("safari", page="landing.png", url="northwind.example")

s = i.Script(os, fps=24)
s.home().tap("dock:messages").tap("messages:chat:0").tap("messages:field").type("On my way").tap("messages:send")
s.home().swipe("down").tap("cc:wifi").swipe("up")         # the finger shows its touches
s.long_press("app:camera").tap("menu:0")                  # quick actions; on the wallpaper: jiggle
s.siri("Schedule the debrief", "Done.", card={"title": "Team Debrief"})
s.rotate("landscape").notify("Jenny Chen", "Can I be the queen?").lock().unlock().pad(40)
```

- Hit ids: `app:<id>`, `dock:<id>`, `widget:<i>`, `search`, `result:<i>`,
  `key:<char>|shift|delete|space|return|123`, `cc:<toggle>`, `lock:<flashlight|camera|unlock>`,
  `notification:<i>`, `banner`, `menu:<i>`, `alert:<i>`, `switcher:<i>`, and `<app>:<part>`
  (`settings:row:<label>`, `settings:appearance:dark`, `messages:chat:<i>`, `notes:editor`,
  `photos:edit`, `calculator:key:<k>`, `phone:answer`, `camera:shutter`...); keys `return`,
  `backspace`, `home`, `lock`, `siri`, `cc`, `switcher`, `search`, `volume_up|down`.
- `rotate` turns the device a quarter (the frame and every plate turn on the GPU), then the
  new layout fades in upright; the Home Screen grid, dock, keyboard and apps lay out again
  (4 x 6 upright, 6 x 4 lying down, 5 x 6 and 6 x 5 on iPad; the dock at the right of a phone
  lying down, floating with recent apps on iPad).
- Motion is iOS's: apps zoom out of their icon in 12 frames (a spring) and back into it;
  pages slide; Control Center, Search, Siri and the keyboard in 7-9. Pad to whole bars.
- Apps that draw their screens: Settings, Messages, Notes, Safari, Photos, Calculator, Phone,
  Camera, Music, Mail; the others show their launch screen or your `content=`.

## Android 17 (`claude/interface-android-17/`)

The second mobile OS: a Pixel 10 Pro or a Pixel Tablet, upright or lying
down, Material 3 Expressive with Material You colours made from one seed
(read the docstring first). It imports three kits, its children:
`claude/interface-android-17-icons/` (the base, the theme, 45 adaptive app
icons, the symbols), `claude/interface-android-17-wallpapers/` and
`claude/interface-android-17-apps/` (the ten apps that draw their screens,
loaded after the shell). Its `from . import` lines name
them `interface_android_17_icons`, `interface_android_17_wallpapers` and
`interface_android_17_apps`: download each beside it
([recipes.md](recipes.md), "Its kits").

```python
from dreams import interface_android_17 as a

os = a.OS(1920, 1080)                                  # phone, portrait (the default), framed on a backdrop
os = a.OS(1920, 1080, orientation="landscape")         # the phone lying down
os = a.OS(1920, 1080, device="tablet", orientation="landscape")   # or "portrait"
os = a.OS(1080, 2400, fit="screen", dark=True, seed="green", navigation="buttons")
os.wallpaper = "dusk"; os.set_seed()                   # the seed from the wallpaper; or set_seed("#c2185b", "vibrant")
os.theme.icons = "themed"; os.theme.icon_shape = "cookie9"   # Themed icons, any of SHAPES
os.pin = "2580"                                        # unlocking shows the PIN bouncer
os.open("chrome", page="landing.png", url="northwind.example")

s = a.Script(os, fps=24)
s.unlock("2580").tap("dock:messages").tap("messages:chat:0").tap("messages:field").type("On my way").tap("messages:send")
s.home().swipe("down").tap("qs:wifi").swipe("down").swipe("up_shade")   # the shade, then full Quick Settings
s.swipe("drawer").type("cal").key("enter").back()      # the app drawer searched; the back gesture
s.gemini("Schedule the debrief", "Done.", card={"title": "Team debrief", "when": "Fri, 2:00 PM"})
s.long_press("app:photos").tap("menu:0").recents().tap("recents:0").volume(2)
s.rotate("landscape").notify("Jenny Chen", "Can I be the queen?").lock().pad(40)
```

- Hit ids: `app:<id>`, `dock:<id>`, `widget:<i>`, `search`, `drawer:<id>`,
  `key:<char>|shift|delete|space|enter|123|suggest<i>`, `qs:<tile>|expand|clear|play`,
  `notification:<i>`, `heads_up`, `lock:<flashlight|wallet|fingerprint|pin:<d>>`,
  `menu:<i>|system:<info|pause|widgets>`, `dialog:<i>`, `recents:<i>|clear`,
  `nav:<back|home|recents>`, `taskbar:<id>`, `gemini:<field|send>`, and `<app>:<part>`
  (`settings:row:<Title>`, `messages:chat:<i>|field|send`, `gmail:mail:<i>|compose|send`,
  `keep:note:<i>|new`, `chrome:address|tabs`, `photos:photo:<i>|edit`,
  `phone:key:<d>|call|answer|decline`, `camera:shutter`, `calculator:key:<k>`, `clock:tab:<name>`).
  Keys: `enter`, `backspace`, `home`, `back`, `recents`, `power`, `assistant`, `shade`, `drawer`, `volume_up|down`.
- Swipes: `up` (home, or unlock), `up_hold` (Recents), `drawer`, `down` (the shade; again: Quick
  Settings), `up_shade`, `back` (in from the left edge), `left`/`right` (Home screen pages).
- `rotate` turns the device a quarter, then the new layout fades in upright (the hotseat moves to the
  side of a phone lying down; the tablet shows its taskbar in apps).
- Motion is Material's: apps grow out of their icon in 14 frames (emphasized easing) and back; the
  shade and the drawer in 9, Gboard in 7, Gemini's sheet with a spring. Pad to whole bars.
- Apps that draw their screens: Settings, Messages, Gmail, Keep, Chrome, Photos, Phone, Camera,
  Calculator, Clock; the others show their splash icon or your `content=`. Register your own with
  `@a.app(id)`, `@a.on_tap(id)`, `@a.on_field(id)`, `@a.on_return(id)`.

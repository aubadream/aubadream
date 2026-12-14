# Styles and their hallmarks

A style is a set of consistent refusals. Pick one, write its line of rules
in `film.py`'s docstring, and break none of them. For a named look, search
the Aubadream library first and imitate it (aubadream-creator,
`references/library.md`); this table is for when the library has nothing.

| Style | Ground and colour | Type | Motion | Cuts and finish | Never |
|---|---|---|---|---|---|
| Swiss editorial | paper, one red or blue accent | one sans, flush left, big size jumps, thin rules | slides and rises, `snap`, 6 to 10 f, on a grid | hard cuts; no texture | shadows, glow, centred everything |
| bold kinetic (social) | one saturated flat ground per idea | giant bold, 1 to 3 words | slams, pushes, `overshoot`, an event a beat | cuts on beats, ground swaps | thin type, soft fades |
| product / UI motion | calm neutrals, brand accent | UI sans, sentence case | containers morph and slide, `enter` / `leave`, 5 to 12 f, 2 to 3 f staggers | match cuts; clean | bounce on everything, spinning |
| cinematic atmospheric | deep values, 2 hues | small, tracked capitals, sparing | slow believable life, rare long camera moves, one strong change a bar | cuts, match cuts, a carried object or light; vig, grain, bloom on real lights | busy kinetic type |
| print / risograph | off white paper, 2 to 3 spot inks | heavy sans or serif | animate on twos (`ad.ons(f, 2)`), shapes jump | `trame`, `multiply` overlaps, 3 to 6 px misregistration, grain | smooth gradients, glow |
| cel action | flat paint, 2 tones, ink | hand-drawn titles | holds then smears, speedlines, shake | impact frames (mind [flashing.md](flashing.md)) | floaty linear moves |
| data journalism | paper or dark neutral, grey context, 1 accent | clear sans, direct labels | staged, one change a step | cuts; no texture | 3D charts, rainbow series |
| luxury | near black or ivory, muted gold | serif title, wide tracked capitals | few elements, long soft tails (`expo`), 10 to 14 f | cuts, match cuts, a slow push into the next shot (never a dissolve); faint grain | overshoot, shouting colours |
| playful toy | candy grounds, dark ink | rounded bold | `spring`, squash and stretch, staggers | pops and wipes | dead holds |

Drawn characters, walk cycles and acting: skill aubadream-animation.

## Keeping it consistent

- One palette, one or two faces, one family of eases, one transition kind
  (two at most), one light direction, one finish.
- The first two shots teach the viewer the rules; the payoff may break
  exactly one of them on purpose.
- Even a luxury or calm style keeps the time rules: something new every 1
  to 2 seconds, without stretching moves or titles. Calm means fewer and
  smaller events, not slower ones.
- Shaders, materials, 3D parts: aubadream-creator `references/kit.md`.
- No style buys the cheap way. Whatever its mood, a shot changes by a cut
  on action, a match cut, an object or light carried across, or a designed
  transition ([transitions.md](transitions.md)); never a fade, dissolve,
  dip or flash (`check` faults them).

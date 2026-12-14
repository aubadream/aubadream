# The failures: you wrote, do instead

Read every line against your shot before showing it. Many are real
corrections made to earlier films.

## Time

| You wrote | Do instead |
|---|---|
| a pose eased over 60-100 frames | a 6-16 f move, a hold, the next event |
| one event in a 4-bar shot | something new every 1-2 s; shots of 1-2 bars |
| a hold longer than a bar, or frozen | at most a bar, with breath, eyes, hair |
| nothing moves before frame 20 | the subject acts before frame 12 |
| every move the same length and ease | vary: slow anticipation, fast action, long settle |
| `ad.kf(..., ad.overshoot)` expecting a bounce | an explicit overshoot key |
| a fast move on twos that strobes | ones for those frames, a smear or doubles |

## The body

| You wrote | Do instead |
|---|---|
| a tunic swollen into a blob, an arm off its shoulder, to look "bolder" | keep the drawing whole; turn joints further, lean, change drawings |
| a bone scaled, stretched, warped | never; squash only soft things that are not rigs |
| a being built of jointed pieces: a ring or a seam at a joint | one soft skin over muscles and bones (creator's `soft-body.md`) |
| parts of a machine's rig moved as flat plates | `ad.Rig`, its poses |
| a held stick or broom drawn over the body whole | cover it where it is farther than the body ([posing.md](posing.md)) |
| four legs drawn and moved alike | hind legs: knee forward, hock back; front: elbow back |
| one hand drawn twice | left and right are mirrors |
| the far arm over the body | near side covers far side, whole limbs |
| both arms at the same angle at once | offset angle and timing (no twinning) |
| an elbow or knee bent backward | each bends one way; check the ranges |
| a rotation toward the viewer as a turn | a drawing swap (palm, fist, view) |
| an arm meant over the top that swings through down | a breakdown on top (`"arm_right_upper": 180`) |

## Life

| You wrote | Do instead |
|---|---|
| eyes that never blink | blinks every 3-5 s, uneven |
| one rig drawn twice, blinking together | `seed=` on its `act`, `walk` or `alive` |
| hair rigid with the head, or a small sine | `rig.act` / `rig.alive`, or late keys |
| a mouth moving under a frozen face and body | head accent, brows, a gesture per phrase |
| the mouth after the sound | the mouth 1-2 f before; m b p close 2 f |
| all parts starting and stopping together | eyes, head, chest, arm, hand, hair |

## Ground and physics

| You wrote | Do instead |
|---|---|
| a walk at a guessed speed (feet skate) | `rig.walk`; for animals, speed = stride / (duty x cycle) |
| `rig.walk` on an animal that stays put | move its anchor yourself |
| a crouch or lunge whose feet slide | `plant=True`, or `rig.planted(pose, like, foot)` |
| a jump by `pose.moved(0, -h)` on a grounded pose | move the anchor `y` along a parabola |
| a jump by `Pose.move(dy)` on the one-skin body (it re-grounds) | draw grounded, lift the plate by a parabola ([jump-throw-turn.md](jump-throw-turn.md)) |
| a jump or fall with even spacing, or floating | gravity frames: 0.5 m fall in 8 f, `ease_in` down |
| a landing with no knees | contact, squash of the legs 3-6 f, recover |
| an object floating beside the hand | `rig.at` the hand, same anchor and scale |
| a wheel, a limb, a piece beside its housing | pivot on the joint, check at full size |

## The picture

| You wrote | Do instead |
|---|---|
| the camera drifting or shaking "for energy" | hold, or one move with a reason; events from the scene |
| clouds or gusts racing | believable speeds: clouds barely drift |
| trees as round blobs (they read as balls) | a trunk and a shaped canopy, or no trees |
| human proportions from memory | `python -m aubadream.anatomy` |
| effects frozen, looping or popping whole | a burst that grows, slows, breaks up |
| speed lines or flashes for a second | 1-12 frames, then gone |

## Judging

| You wrote | Do instead |
|---|---|
| "the animation is smooth and lively" after thumbnails | stills at full size, strips every frame, numbers; then let the user judge |
| a number reached (pixels changed) by distortion | numbers find dead spots; the eye decides |

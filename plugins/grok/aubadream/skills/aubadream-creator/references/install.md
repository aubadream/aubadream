# Installing and updating Aubadream

**The user installs and updates Aubadream, never you.** The programs
(`aubadream`, `aubadream-voice`, the render worker) and the Python package
come from Aubadream's install page:
<https://aubadream.com/resources/documentation/install>. Run no install,
update or download of Aubadream's software yourself, even when asked to
"just set it up": send the user to that page, and wait. These skills
come with the plugin or the folder the user installed them in, and are
updated the same way, by the user.

## What to check, and what to say

| You see | Say to the user |
|---|---|
| `aubadream: command not found` | the CLI is missing or not on `PATH`: the install page |
| `python -c "import aubadream"` fails in the film's venv | the Python package is missing there: <https://aubadream.com/resources/python> |
| `aubadream version` older than `aubadream health`'s `version` | a newer release exists: the install page says how to update |
| a skill that names a command or flag the CLI does not know | the skills and the CLI are from different releases: the user updates the older one |

`aubadream version` prints this CLI's version and the URL it talks to;
`aubadream health`, the server's version. `ad.version()` is the Python
package's, the `aubadream_version` a dream was written with.

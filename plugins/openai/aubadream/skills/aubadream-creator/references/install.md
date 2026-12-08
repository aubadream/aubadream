# Installing and updating Aubadream

**The user installs and updates Aubadream, never you.** The programs
(`aubadream`, `aubadream-voice`, the render worker), the Python package and
these skills come from Aubadream's own page:
<https://aubadream.com/resources/documentation/install>. Run no install,
update or download of Aubadream's software yourself, even when asked to
"just set it up": send the user to that page, and wait.

## What to check, and what to say

| You see | Say to the user |
|---|---|
| `aubadream: command not found` | the CLI is missing or not on `PATH`: the install page |
| `python -c "import aubadream"` fails in the film's venv | the Python package is missing there: <https://aubadream.com/resources/python> |
| `aubadream version` older than the server's | a newer release exists: the install page says how to update |
| a skill that names a command or flag the CLI does not know | the skills and the CLI are from different releases: update both |

`aubadream version` prints this CLI's version and the server's;
`ad.version()` is the Python package's, the `aubadream_version` a dream
runs with.

# Installing and updating Aubadream

Neither command needs a sign-in. **They are the user's call**: they replace
files on the machine, these skills included, so run them only when asked.

## The programs

`aubadream update` installs the latest official release (binaries, wheel,
skills in `~/.claude/skills`) and prints `{"installed", "version",
"upToDate", "changes", "notes"}`; `--check` only reports. Run `--check`,
tell the user, then update when they say so.

## The skills

| Command | Does |
|---|---|
| `aubadream skills install --agent claude-code` | installs into `./.claude/skills` |
| `aubadream skills install --agent agents` | installs into `./.agents/skills` |
| `aubadream skills update [--agent A]` | updates the folders that already have them |

`--global` (`-g`) means the home folder (`~/.claude/skills`,
`~/.agents/skills`) instead of the current directory, so check where you are
before a command without it. `install` needs `--agent`; `update` without it
takes both folders and installs nothing new.

Both print `{"version", "targets": [{"agent", "dir", "previous", "skills",
"changed"}]}`: `previous` is the version the folder recorded (absent on a
first install), `changed` is false when it was already current.

Errors:

| Error | Fix |
|---|---|
| `required flag(s) "agent" not set` | add `--agent claude-code` or `--agent agents` |
| `agent "...": claude-code or agents` | another agent: `npx skills add Aubadream/Aubadream` |
| `no Aubadream skills to update here` | wrong directory, or `--global` missing; else `install` |

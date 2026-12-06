#!/usr/bin/env bash
# Usage: scripts/health.sh
#
# Prints the aubadream CLI's version and the server it talks to, the
# server's health, then how this machine is signed in, as JSON. The server
# comes from AUBADREAM_SERVER, else the one last signed in to.
# Exit codes: 0 healthy and signed in, 1 no CLI or no server, 2 server
# degraded, 3 not signed in or the sign-in no longer works.
set -uo pipefail

if ! command -v aubadream >/dev/null; then
  echo "Error: the aubadream CLI is not on PATH: install it or ask the user where it is." >&2
  exit 1
fi
if ! aubadream version; then
  echo "Error: this aubadream does not answer 'version': it may be an old binary." >&2
  exit 1
fi
if ! health=$(aubadream health); then
  echo "Error: no Aubadream server answers at the URL above: ask the user for it, then export AUBADREAM_SERVER=<url>." >&2
  exit 1
fi
printf '%s\n' "$health"
if ! signin=$(aubadream auth status); then
  echo "Error: the sign-in no longer works (see above): ask the user to run 'aubadream login'. Never type a password or token yourself." >&2
  exit 3
fi
printf '%s\n' "$signin"
if [[ "$signin" == *'"source": "none"'* ]]; then
  echo "Error: this machine is not signed in: ask the user to run 'aubadream login' (or set AUBADREAM_TOKEN)." >&2
  exit 3
fi
if [[ "$health" == *'"status": "degraded"'* ]]; then
  echo "Warning: the server is degraded: its database or storage field above names the error." >&2
  exit 2
fi

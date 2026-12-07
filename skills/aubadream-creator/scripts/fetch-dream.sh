#!/usr/bin/env bash
# Usage: scripts/fetch-dream.sh <id> <film-dir> <name> [version]
#
# Writes the dream's Python code to <film-dir>/dreams/<name>.py (creating
# <film-dir>/dreams/__init__.py when missing) so a shot can
# `from dreams import <name>`. Prints the dream's JSON with "code": "".
# <name> must be a Python module name: letters, digits and _.
#
# Example: scripts/fetch-dream.sh 106e698b358976b5143169e7b22b7da2 ./film beam
# Exit codes: 0 written, 1 refused by the server or the disk, 64 bad usage.
set -euo pipefail

if [[ $# -ne 3 && $# -ne 4 ]]; then
  echo "Usage: scripts/fetch-dream.sh <id> <film-dir> <name> [version]" >&2
  exit 64
fi
id=$1 film=$2 name=$3 version=${4:-0}

if [[ ! -d "$film" ]]; then
  echo "Error: $film is not a folder: give the film's folder (the one with film.py and shots/)." >&2
  exit 64
fi
if [[ -z "$name" || "$name" == *[!A-Za-z0-9_]* || "$name" == [0-9]* ]]; then
  echo "Error: '$name' is not a Python module name (letters, digits, _; not starting with a digit)." >&2
  exit 64
fi

dreams="$film/dreams"
if [[ ! -d "$dreams" ]]; then
  echo "Error: $dreams does not exist: create it (with an empty __init__.py), then run this again." >&2
  exit 64
fi
if [[ ! -e "$dreams/__init__.py" ]]; then
  printf '' > "$dreams/__init__.py"
  echo "created $dreams/__init__.py" >&2
fi

aubadream dreams get "$id" --version "$version" --code-out "$dreams/$name.py"

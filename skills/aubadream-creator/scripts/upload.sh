#!/usr/bin/env bash
# Usage: scripts/upload.sh <bucket> <prefix> <file>...
#
# Uploads each file to <bucket> at <prefix>/<file name>, overwriting
# nothing, then prints the refs a dream's JSON takes, one JSON array:
#   [{"bucket": "dreams", "key": "effects/beam/preview.png"}, ...]
# Upload the preview first: the first ref goes in "preview", the others
# in "images".
#
# Example: scripts/upload.sh dreams effects/beam-gold preview.png 0001.png
# Exit codes: 0 all uploaded; 1 no such bucket, a key already taken
# (nothing uploaded) or an upload failed (the files before it stay);
# 64 bad usage.
set -euo pipefail

if [[ $# -lt 3 ]]; then
  echo "Usage: scripts/upload.sh <bucket> <prefix> <file>..." >&2
  exit 64
fi
bucket=$1 prefix=${2%/}
shift 2

for file in "$@"; do
  if [[ ! -f "$file" ]]; then
    echo "Error: $file is not a file: nothing was uploaded." >&2
    exit 64
  fi
done
# A put to an unknown bucket would create it, without quota: buckets are
# the operator's, so refuse instead.
if ! aubadream storage buckets show "$bucket" >/dev/null; then
  echo "Error: cannot read bucket '$bucket' (above: 403 means the sign-in is not an admin's; else see aubadream storage buckets list); ask the user, never create one yourself. Nothing was uploaded." >&2
  exit 1
fi

# Never overwrite: an existing key may be another dream's file.
for file in "$@"; do
  key="$prefix/${file##*/}"
  if aubadream storage objects info "$bucket" "$key" >/dev/null 2>&1; then
    echo "Error: $bucket/$key already exists: pick a fresh prefix. Nothing was uploaded." >&2
    exit 1
  fi
done

refs=""
for file in "$@"; do
  key="$prefix/${file##*/}"
  if ! aubadream storage objects put "$bucket" "$key" "$file" >/dev/null; then
    echo "Error: uploading $file to $bucket/$key failed (see above); the files before it are uploaded." >&2
    exit 1
  fi
  echo "uploaded $file -> $bucket/$key" >&2
  refs+="${refs:+, }{\"bucket\": \"$bucket\", \"key\": \"$key\"}"
done
printf '[%s]\n' "$refs"

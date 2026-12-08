#!/bin/sh
# Installs Aubadream on Linux or macOS:
#
#   curl -fsSL https://raw.githubusercontent.com/Aubadream/Aubadream/main/install.sh | sh
#
# It downloads the aubadream command of the latest release, checks its
# SHA-256, and lets it install the rest (aubadream update): the voice and
# the agent skills. The Python package comes from PyPI: pip install
# aubadream. No account is needed.
#
# Arguments go to aubadream update:   ... | sh -s -- --no-skills
#   AUBADREAM_VERSION=0.1.0   a given release instead of the latest
#   AUBADREAM_BIN_DIR         where the programs go (default ~/.local/bin)
#   AUBADREAM_HOME            the install record (default ~/.aubadream)
#   AUBADREAM_SKILLS_DIR      the skills (default ~/.claude/skills)
#   AUBADREAM_RELEASES        another server than https://api.aubadream.com
set -eu

say() {
  printf '%s\n' "$*" >&2
}

die() {
  say "aubadream install: $*"
  exit 1
}

download() {
  curl -fsSL "$1" -o "$2" || die "could not download $1"
}

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d ' ' -f 1
  else
    shasum -a 256 "$1" | cut -d ' ' -f 1
  fi
}

# Everything runs from main, called on the last line: a download of this
# script cut in the middle runs nothing.
main() {
  server=${AUBADREAM_RELEASES:-https://api.aubadream.com}
  server=${server%/}
  bin=${AUBADREAM_BIN_DIR:-$HOME/.local/bin}
  command -v curl >/dev/null 2>&1 || die "curl is needed"
  command -v sha256sum >/dev/null 2>&1 || command -v shasum >/dev/null 2>&1 || die "sha256sum or shasum is needed"
  case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) die "no build for $(uname -s); on Windows use install.ps1" ;;
  esac
  case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) die "no build for the $(uname -m) processor" ;;
  esac

  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT

  version=${AUBADREAM_VERSION:-}
  if [ -z "$version" ]; then
    download "$server/releases/latest/VERSION" "$tmp/VERSION"
    version=$(tr -d ' \r\n' <"$tmp/VERSION")
  fi
  file=aubadream-$os-$arch
  say "installing Aubadream $version ($os/$arch)"
  download "$server/releases/$version/SHA256SUMS" "$tmp/SHA256SUMS"
  download "$server/releases/$version/$file" "$tmp/$file"
  want=$(awk -v name="$file" '$2 == name { print $1 }' "$tmp/SHA256SUMS")
  [ -n "$want" ] || die "release $version has no $file"
  [ "$(sha256_of "$tmp/$file")" = "$want" ] || die "$file does not match its SHA-256: nothing installed"

  mkdir -p "$bin"
  chmod 755 "$tmp/$file"
  mv -f "$tmp/$file" "$bin/aubadream"
  "$bin/aubadream" update --version "$version" "$@"
}

main "$@"

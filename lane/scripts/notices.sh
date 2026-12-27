#!/bin/bash
# Writes THIRD_PARTY_NOTICES: the full licence text of everything that is part
# of the fastlane program, plus what the release bundles next to it.
#   scripts/notices.sh           -> ../THIRD_PARTY_NOTICES
#   scripts/notices.sh --check   -> fails if that file is out of date
# Needs: go, initialised submodules.
set -euo pipefail
cd "$(dirname "$0")/.."
export LC_ALL=C
OUT=../THIRD_PARTY_NOTICES; T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
rule(){ printf '\n================================================================================\n%s\n================================================================================\n\n' "$1"; }

# the modules that end up in the program, on either architecture
for a in amd64 arm64; do
  GOOS=linux GOARCH=$a CGO_ENABLED=0 go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/fastlane
done | sed '/^$/d' | sort -u > $T/mods

{
cat <<'H'
FastLane - third-party notices
==============================

FastLane itself is licensed under the terms in LICENSE. This file lists the
software of others that a release contains, with the licence of each. It is
written by lane/scripts/notices.sh; do not edit it by hand.

1. Compiled into the "fastlane" program: the Go standard library and the Go
   modules below, xterm.js and the Estedad font.
2. Separate programs shipped in the release archive, in lib/:
     golden-gre-relay, golden-gre-*.sh   Golden-GRE   Apache-2.0
         golden-gre-relay contains Monocypher (BSD-2-Clause OR CC0-1.0) and is
         linked statically with the GNU C Library (LGPL-2.1-or-later).
     khaymali                            khaymali     MIT
     lightway-client, lightway-server    Lightway     AGPL-3.0-only
         they contain wolfSSL (GPL-3.0).
   khaymali and Lightway are written in Rust and contain many crates. Their
   licences are in LICENSES/rust/ inside the release archive. The source of all
   of these programs is in lane/third_party/ at the commits listed in
   LICENSES/README.
3. Not shipped. FastLane downloads these from their authors only when a tunnel
   that needs them is switched on: Xray-core (MPL-2.0), frp (Apache-2.0),
   Backhaul (AGPL-3.0).

Go modules:
H
awk '{printf "  %-46s %s\n",$1,$2}' $T/mods
rule "The Go programming language, standard library"
cat "$(go env GOROOT)/LICENSE"
while read -r m v d; do
  rule "$m $v"
  n=0; for f in "$d"/LICEN[SC]E* "$d"/COPYING* "$d"/NOTICE*; do [ -f "$f" ] && { cat "$f"; echo; n=1; }; done
  [ $n = 1 ] || { echo "no licence file in $m" >&2; exit 1; }
done < $T/mods
rule "xterm.js and its fit add-on (internal/panel/web/assets/vendor)"
sed -n '/^\/\*\*/,/^ \*\//p;/^ \*\//q' internal/panel/web/assets/vendor/xterm.css
rule "Estedad font (internal/panel/web/assets)"
cat internal/panel/web/assets/estedad-OFL.txt
rule "Golden-GRE (bundled program)"
cat third_party/golden-gre/LICENSE
rule "Monocypher (in golden-gre-relay)"
sed -n '/^\/\//!q;p' third_party/golden-gre/relay/monocypher.c
rule "khaymali (bundled program)"
cat third_party/khaymali/LICENSE
rule "Lightway (bundled programs)"
echo "GNU Affero General Public License, version 3: see LICENSES/lightway.LICENSE in the"
echo "release archive, or lane/third_party/lightway/LICENSE."
} > $T/out

if [ "${1:-}" = --check ]; then
  cmp -s $T/out $OUT || { echo "THIRD_PARTY_NOTICES is out of date: run lane/scripts/notices.sh"; exit 1; }
else
  cp $T/out $OUT
fi

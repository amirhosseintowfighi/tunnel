#!/bin/bash
# Run the end-to-end tests: sudo test/run.sh [-o DIR] [NAME...]     (all by default)
#   BIN=/path/to/fastlane   the program to test (default bin/fastlane)
#   JOBS=2                  how many at once
#   ALLOW_SKIP="kernel"     tests that may be skipped without failing the run
# Writes DIR/NAME.log and DIR/summary.tsv (name, result, seconds, reason). A test
# passes only with exit code 0; 77 means skipped. Any failure, and any skip that
# is not allowed, fails the run.
set -u
cd "$(dirname "$0")/.." || exit
OUT=out/e2e; [ "${1:-}" = -o ] && { OUT=$2; shift 2; }
BIN=$(realpath "${BIN:-bin/fastlane}"); export BIN
[ "$(id -u)" = 0 ] || { echo "run as root"; exit 2; }
[ -x "$BIN" ] || { echo "$BIN: build it first"; exit 2; }
for c in ip nft iperf3 python3 openssl curl unshare; do command -v $c >/dev/null || { echo "$c is missing"; exit 2; }; done
declare -A T=(
  [fastlane]=e2e_fastlane [realip]=e2e_realip [rawproto]="PART=main e2e_rawproto" [rawproto-kernel]="PART=kernel e2e_rawproto" [manage]=e2e_manage [manage-auto]="PART=auto e2e_manage" [ipv6]="PART=main e2e_ipv6" [ipv6-carriers]="PART=carriers e2e_ipv6" [panel]=e2e_panel [pool]=e2e_pool [raw]=e2e_raw [ssh]=e2e_ssh [ops]=e2e_ops [streams]=e2e_streams
  [reverse]="PART=main e2e_reverse" [reverse-keys]="PART=keys e2e_reverse" [reverse-pool]="REVERSE=1 e2e_pool" [manage-reverse]="PART=reverse e2e_manage"
  [transports]="PART=forward e2e_transports" [transports-cdn]="PART=cdn e2e_transports" [transports-reverse]="PART=reverse e2e_transports"
  [uninstall]=e2e_uninstall [multi]=e2e_multi [all]=e2e_all [lossy]="LOSSY=1 e2e_all" [filter]="FILTER=1 e2e_all"
  [kernel]="KERNEL=1 e2e_all" [ipsec]="IPSEC=1 e2e_all" [switch]=e2e_switch [wss]=e2e_wss [links]=e2e_links [dns]=e2e_dns [node]=e2e_node [links-auto]="PART=auto e2e_links" [links-kernel]="PART=kernel e2e_links" [wan]=e2e_wan)
[ $# -gt 0 ] || set -- fastlane switch wss links links-auto dns node panel realip rawproto manage manage-auto ipv6 ops streams transports transports-cdn transports-reverse reverse reverse-keys reverse-pool manage-reverse pool raw ssh uninstall multi all lossy filter ipv6-carriers rawproto-kernel links-kernel kernel ipsec wan
mkdir -p "$OUT" && [ -w "$OUT" ] || { echo "cannot write to $OUT"; exit 2; }; OUT=$(realpath "$OUT"); rm -f "$OUT"/*.res
one(){ local n=$1 s=$SECONDS e=() w rc r why=
  for w in ${T[$n]}; do case $w in *=*) e+=("$w");; *) w=$w.sh; break;; esac; done
  env "${e[@]}" timeout --foreground -k 10 600 test/iso.sh "$PWD/test/$w" > "$OUT/$n.log" 2>&1; rc=$?
  case $rc in 0) r=pass;; 77) r=skip; why=$(grep -m1 SKIP "$OUT/$n.log");; 124) r=FAIL why="longer than 10 minutes";; *) r=FAIL why="exit code $rc";; esac
  printf '%s\t%s\t%s\t%s\n' "$n" $r $((SECONDS-s)) "$why" | tee "$OUT/$n.res"
}
trap 'kill $(jobs -p) 2>/dev/null' EXIT
last=()
for n in "$@"; do
  [ -n "${T[$n]:-}" ] || { echo "no such test: $n (${!T[*]})"; exit 2; }
  [ $n = wan ] && { last+=(wan); continue; }   # measures speed: alone, at the end
  while [ "$(jobs -rp | wc -l)" -ge "${JOBS:-2}" ]; do wait -n; done
  one $n &
done
wait; for n in "${last[@]}"; do one $n; done
cat "$OUT"/*.res > "$OUT/summary.tsv"; rm -f "$OUT"/*.res
bad=0; [ "$(wc -l < "$OUT/summary.tsv")" = $# ] || { echo "not every test has a result"; bad=1; }
while IFS=$'\t' read -r n r s why; do
  [ $r = pass ] && continue
  [ $r = skip ] && [[ " ${ALLOW_SKIP:-} " == *" $n "* ]] && { echo "skipped (allowed): $n: $why"; continue; }
  bad=1; echo "::group::$r $n: $why"; grep -nE "✘|FAIL|WRONG" "$OUT/$n.log" | head -30; echo ...; tail -60 "$OUT/$n.log"; echo "::endgroup::"
done < "$OUT/summary.tsv"
[ $bad = 0 ] && echo "ALL GOOD" || { echo "FAILED"; exit 1; }

#!/bin/bash
# A published release on a clean machine, the way people get it: sudo test/release.sh VERSION
# Install it from its address, then update a running v1.2.0 with v1.2.0's own updater, go back,
# and update again. For a throw-away machine (CI): it installs FastLane and removes it again.
# shellcheck disable=SC2319  # "[ ... ]; ok $?" is meant
set -u
cd "$(dirname "$0")/.." || exit
V=${1:?usage: release.sh VERSION}
[ -e /etc/fastlane ] || [ -e /usr/local/bin/fastlane ] && { echo "FastLane is installed here already; this test would remove it"; exit 2; }
U=https://github.com/amirhosseintowfighi/tunnel/releases/download; T=$(mktemp -d); pass=0 fail=0
ok(){ if [ "$1" = 0 ]; then pass=$((pass+1)); echo "  ok    $2"; else fail=$((fail+1)); echo "  WRONG $2"; [ -z "${3:-}" ] || tail -8 "$3"; fi; }
running(){ systemctl is-active --quiet fastlane && [ "$(/usr/local/bin/fastlane version)" = "fastlane $1" ]; }
stable(){ local p; sleep 2; p=$(systemctl show -p MainPID --value fastlane); sleep 6; running "$1" && [ "$p" != 0 ] && [ "$p" = "$(systemctl show -p MainPID --value fastlane)" ]; }
get(){ curl -fsSL --retry 3 -o "$2" "$1"; }

echo "### clean install of $V"
get "$U/$V/install.sh" "$T/install.sh"; ok $? "install.sh"
sh "$T/install.sh" > "$T/out" 2>&1; ok $? "installed" "$T/out"
[ "$(/usr/local/bin/fastlane version)" = "fastlane $V" ]; ok $? "$V"
if grep -q 'BEGIN PUBLIC KEY' internal/update/release.pub; then grep -qx 'signature ok' "$T/out"; ok $? "signature checked"
else echo "  note  not signed: there is no release key"; fi
fastlane uninstall -y > "$T/out" 2>&1; ok $? "uninstall" "$T/out"

echo "### from v1.2.0 with its own updater"
get "$U/v1.2.0/install.sh" "$T/old.sh" && FASTLANE_VERSION=v1.2.0 sh "$T/old.sh" > "$T/out" 2>&1; ok $? "v1.2.0 installed" "$T/out"
IF=$(ip -o -4 route show default | awk '{print $5; exit}'); IP=$(ip -4 -br addr show "${IF:-lo}" | awk '{sub("/.*","",$3); print $3}')
{ printf '1\n%s\n1\n1,6,7\n' "$IP"; yes '' 2>/dev/null | head -40; } | fastlane setup > "$T/setup" 2>&1
stable v1.2.0; ok $? "it runs" "$T/setup"
fastlane update -version "$V" -y > "$T/out" 2>&1; ok $? "update to $V" "$T/out"
stable "$V"; ok $? "$V runs"
fastlane update -rollback > "$T/out" 2>&1; ok $? "rollback" "$T/out"
stable v1.2.0; ok $? "v1.2.0 runs"
fastlane update -version "$V" -y > "$T/out" 2>&1; ok $? "update again" "$T/out"
fastlane service > "$T/out" 2>&1; stable "$V"; ok $? "$V runs in its own unit" "$T/out"
fastlane doctor -json > "$T/doc"; grep -q '"bad": 0' "$T/doc"; ok $? "doctor finds nothing broken" "$T/doc"
fastlane update -version "$V" -y > "$T/out" 2>&1; ok $? "the updater of $V gets it, too" "$T/out"
stable "$V"; ok $? "$V runs"
fastlane uninstall -y > "$T/out" 2>&1; ok $? "uninstall" "$T/out"
echo; echo "passed $pass, failed $fail"; [ $fail = 0 ]

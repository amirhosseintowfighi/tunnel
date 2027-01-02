#!/bin/bash
# Install, update and roll back a real systemd service, from the release archive
# given: sudo test/install.sh fastlane-VERSION-linux-ARCH.tar.gz
# Meant for a throw-away machine (CI): it installs FastLane and removes it again.
# OLD=FILE uses that v1.2.0 archive instead of downloading it.
# shellcheck disable=SC2319  # "[ ... ]; ok $?" is meant
set -u
cd "$(dirname "$0")/.." || exit
NEW=$(realpath "$OLDPWD/${1:?usage: install.sh ARCHIVE}" 2>/dev/null); [ -f "$NEW" ] || NEW=$(realpath "$1")
[ -e /etc/fastlane ] || [ -e /usr/local/bin/fastlane ] && { echo "FastLane is installed here already; this test would remove it"; exit 2; }
F=$(basename "$NEW"); A=${F##*-linux-}; A=${A%.tar.gz}; V=${F#fastlane-}; V=${V%"-linux-$A.tar.gz"}
T=$(mktemp -d); pass=0 fail=0
ok(){ if [ "$1" = 0 ]; then pass=$((pass+1)); echo "  ok    $2"; else fail=$((fail+1)); echo "  WRONG $2"; fi; }
is(){ [ "$1" = "$2" ]; ok $? "$3${3:+ }($1)"; }
running(){ systemctl is-active --quiet fastlane && [ "$(/usr/local/bin/fastlane version)" = "fastlane $1" ]; }
stable(){ local p; sleep 2; p=$(systemctl show -p MainPID --value fastlane); sleep 6; running "$1" && [ "$p" != 0 ] && [ "$p" = "$(systemctl show -p MainPID --value fastlane)" ]; }
C=/etc/fastlane/config.json
# plain: the config itself holds the keys, as v1.2.0 needs it
plain(){ python3 - <<P
import json,sys
s=json.load(open('$C'))['server']; k=[c.get(x) for c in s['carriers'] for x in ('key_pem','noise_priv','sayeh_priv','ssh_host_key') if c.get(x)]
print('refs' if k and all(v.startswith('secret:') for v in k) else 'plain' if k and not any(v.startswith('secret:') for v in k) else 'mixed')
P
}

echo "### the installer refuses what it cannot trust"
mkdir "$T/r"; cp "$NEW" "$T/r/"; (cd "$T/r" && sha256sum "$F" > SHA256SUMS)
bad(){ sh "$1" "$2" > "$T/out" 2>&1; local rc=$?; [ $rc != 0 ] && grep -q "$3" "$T/out" && [ ! -e /usr/local/bin/fastlane ]; ok $? "$4: $(tail -1 "$T/out")"; }
# the archive is not signed with the release key: that is for the release itself (test/release.sh)
withkey(){ K=$1 perl -0pe "s/^KEY='[^']*'/KEY='\$ENV{K}'/m" install.sh; }
withkey '' > "$T/plain.sh"
if grep -q 'BEGIN PUBLIC KEY' internal/update/release.pub; then bad install.sh "$T/r/$F" "sig is missing" "not signed with the release key"; fi
mkdir "$T/b"; cp "$T/r/"* "$T/b/"; echo x >> "$T/b/$F"; bad "$T/plain.sh" "$T/b/$F" checksum "changed archive"
python3 - "$T" "$F" <<'P'
import tarfile,io,sys,hashlib,os
T,F=sys.argv[1:]
def mk(d,fn):
    os.makedirs(f"{T}/{d}",exist_ok=True); p=f"{T}/{d}/{F}"
    with tarfile.open(p,"w:gz") as t: fn(t)
    open(f"{T}/{d}/SHA256SUMS","w").write(hashlib.sha256(open(p,"rb").read()).hexdigest()+"  "+F+"\n")
def f(t,n,b=b"x"): i=tarfile.TarInfo(n); i.size=len(b); i.mode=0o755; t.addfile(i,io.BytesIO(b))
def link(t): i=tarfile.TarInfo("lib"); i.type=tarfile.SYMTYPE; i.linkname="/etc"; t.addfile(i); f(t,"lib/x")
mk("up",lambda t:f(t,"../evil")); mk("ln",link); mk("two",lambda t:(f(t,"fastlane"),f(t,"fastlane")))
mk("lie",lambda t:f(t,"fastlane",b"#!/bin/sh\necho fastlane v0.0.1\n"))
P
for d in up ln two; do bad "$T/plain.sh" "$T/$d/$F" "never does" "archive with $d"; done
bad "$T/plain.sh" "$T/lie/$F" "holds fastlane v0.0.1" "archive of another version"
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out "$T/key" 2>/dev/null
openssl pkey -in "$T/key" -pubout > "$T/pub"; withkey "$(cat "$T/pub")" > "$T/signed.sh"
bad "$T/signed.sh" "$T/r/$F" "sig is missing" "no signature"
openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -out "$T/other" 2>/dev/null
sign(){ openssl dgst -sha256 -sign "$1" "$T/r/SHA256SUMS" | openssl base64 -A > "$T/r/SHA256SUMS.sig"; }
sign "$T/other"; bad "$T/signed.sh" "$T/r/$F" "not signed" "signed by another key"

# plain.sh would install this archive if it were whole
for c in 2 3 200 1500 3000; do head -c -"$c" "$T/plain.sh" > "$T/cut.sh"; sh "$T/cut.sh" "$T/r/$F" > "$T/out" 2>&1; [ ! -e /usr/local/bin/fastlane ] && ! grep -q '^checksum ok' "$T/out"; ok $? "a script that lost its last $c bytes does nothing"; done

echo "### v1.2.0 as a service"
declare -A SUM=([amd64]=de36011f14657fb52e2ac92d8484eff7161cc9052e7c3075857cc90fe2e6a6f2 [arm64]=647c20e29c75b028967c89acfa13528a32aaa24c3cfedc139b9de460a7293e32)
O=$T/old.tar.gz
if [ -n "${OLD:-}" ]; then cp "$OLD" "$O"; else curl -fsSL -o "$O" "https://github.com/amirhosseintowfighi/tunnel/releases/download/v1.2.0/fastlane-v1.2.0-linux-$A.tar.gz"; fi
echo "${SUM[$A]}  $O" | sha256sum -c --quiet || { echo "cannot get v1.2.0"; exit 1; }
mkdir "$T/old"; tar -xzf "$O" -C "$T/old"; mkdir -p /usr/local/lib/fastlane/bin
install -m 755 "$T/old/fastlane" /usr/local/bin/; install -m 755 "$T"/old/lib/* /usr/local/lib/fastlane/bin/
IF=$(ip -o -4 route show default | awk '{print $5; exit}'); IP=$(ip -4 -br addr show "${IF:-lo}" | awk '{sub("/.*","",$3); print $3}')
# fastlane, fastlane-icmp, sayeh-dns, noise-dns, web-tls, ssh, khaymali, vxlan, gre
{ printf '1\n%s\n1\n1,3,5,6,8,11,16,18,19\n' "$IP"; yes '' | head -40; } | /usr/local/bin/fastlane setup > "$T/setup" 2>&1
python3 - <<P
import json
d=json.load(open('$C')); d['server']['clients'][0]['public_ip']='192.0.2.7'; json.dump(d,open('$C','w'))
P
systemctl restart fastlane; stable v1.2.0; ok $? "v1.2.0 runs"

echo "### update with the installer"
sign "$T/key"; sh "$T/signed.sh" "$T/r/$F" > "$T/out" 2>&1; ok $? "installed: $(grep -c ' ok$' "$T/out") checks ok"
systemctl restart fastlane; stable "$V"; ok $? "$V runs with the old config and unit"
is "$(fastlane carriers | grep -c 'please confirm')" 2 "vxlan and gre go on, with a request to confirm"
ip link show fsvx > /dev/null 2>&1; ok $? "the vxlan device is there"
is "$(plain)" plain "the config stays readable for v1.2.0 at first"
[ -f /usr/local/share/doc/fastlane/LICENSES/LICENSE ]; ok $? "licences installed"
fastlane update -rollback > "$T/out" 2>&1; ok $? "rollback"
stable v1.2.0; ok $? "v1.2.0 runs again"

echo "### $V with its own unit, and the secrets moved out"
sh "$T/signed.sh" "$T/r/$F" > "$T/out" 2>&1; ok $? "installed again"
# a program with port 443 on a local address only, as some runners have one, must not stop web-tls
systemctl stop fastlane
python3 -c "import socket,time;s=socket.socket();s.setsockopt(1,2,1);s.bind(('127.0.0.3',443));s.listen();time.sleep(600)" & LOCAL=$!
sleep 1; kill -0 $LOCAL; ok $? "a local program has 127.0.0.3:443"
fastlane service > "$T/out" 2>&1; stable "$V"; ok $? "runs in the confined unit"
grep -q ProtectSystem /etc/systemd/system/fastlane.service; ok $? "unit confined: $(systemd-analyze security --no-pager fastlane 2>/dev/null | tail -1 | sed 's/.*level/exposure level/')"
lacks="Unknown device type"; modinfo ip_gre > /dev/null 2>&1 || lacks="this kernel has no ip_gre module"
sleep 3; n=$(journalctl -u fastlane --since -15s --no-pager | grep -iE 'not started|not running|read-only file system|not permitted|permission denied' | grep -vF "$lacks"); [ -z "$n" ]; ok $? "no carrier misses a right ${n:0:600}"
journalctl -u fastlane --since -25s --no-pager | grep -q "using only $IP:443"; ok $? "web-tls listens beside the local program"
mkdir -p /etc/systemd/system/fastlane.service.d
printf '[Service]\nExecStart=\nExecStart=/usr/local/bin/fastlane run -c %s -secure-after 1s\n' "$C" > /etc/systemd/system/fastlane.service.d/t.conf
systemctl daemon-reload; systemctl restart fastlane; sleep 5
is "$(plain)" refs "keys left the config"
is "$(stat -c %a $C /etc/fastlane/config.secrets.json /etc/fastlane/config.secrets.key | sort -u)" 600 "file modes"
rm -r /etc/systemd/system/fastlane.service.d; systemctl daemon-reload; systemctl restart fastlane; stable "$V"; ok $? "runs from the separate secrets"

echo "### a service that hangs is started again"
wd(){ systemctl show -p WatchdogUSec --value fastlane; }
is "$(wd)" 3min "watchdog"
mkdir -p /etc/systemd/system/fastlane.service.d
printf '[Service]\nExecStart=\nExecStart=/usr/local/bin/fastlane run -c %s -watchdog 6s\n' "$C" > /etc/systemd/system/fastlane.service.d/t.conf
systemctl daemon-reload; systemctl restart fastlane; sleep 9
p=$(systemctl show -p MainPID --value fastlane); is "$(systemctl show -p NRestarts --value fastlane)" 0 "a healthy one goes on"
kill -STOP "$p"; for _ in $(seq 30); do sleep 1; q=$(systemctl show -p MainPID --value fastlane); [ "$q" != 0 ] && [ "$q" != "$p" ] && break; done
[ "$q" != 0 ] && [ "$q" != "$p" ]; ok $? "a stopped one was replaced"
rm -r /etc/systemd/system/fastlane.service.d; systemctl daemon-reload; systemctl restart fastlane; stable "$V"; ok $? "runs"
fastlane doctor -json > "$T/doc"; python3 -c "import json,sys;[print('        '+c['level'],c['text'][:150]) for c in json.load(open('$T/doc'))['checks'] if c['level']!='ok']"
grep -q '"check": *"service"' "$T/doc" && grep -q '"bad": 0' "$T/doc"; ok $? "doctor finds nothing broken"
echo "### repair"
broken(){ nft delete table ip fastlane_exit; sysctl -qw net.ipv4.ip_forward=0; chmod 644 $C; systemctl disable -q fastlane; }
whole(){ nft list table ip fastlane_exit 2>/dev/null | grep -q masquerade && [ "$(cat /proc/sys/net/ipv4/ip_forward)" = 1 ] && [ "$(stat -c %a $C)" = 600 ] && systemctl is-enabled -q fastlane; }
whole; ok $? "whole to begin with"; broken; ! whole; ok $? "broken: NAT, forwarding, file mode, start at boot"
p=$(systemctl show -p MainPID --value fastlane)
fastlane repair -dry-run > "$T/out" 2>&1; ! whole && [ "$(cat /proc/sys/net/ipv4/ip_forward)" = 0 ]; ok $? "-dry-run changes nothing"
echo | fastlane repair > "$T/out" 2>&1; ! whole; ok $? "nor does an empty answer"
fastlane repair -y > "$T/out" 2>&1; ok $? "repair: $(grep -vE ' (BEGIN|perms|enable|forwarding|nat)' "$T/out" | tail -4)"; whole; ok $? "all four are back"
[ "$p" = "$(systemctl show -p MainPID --value fastlane)" ]; ok $? "without a restart of the service"
is "$(stat -c %a /var/lib/fastlane/repair.log)" 600 "its log is for root only"
systemctl stop fastlane; mv /etc/fastlane "$T/exit"; mkdir -m 700 /etc/fastlane # the panel is on an entry
echo '{"role":"entry","client":{"exits":[{"name":"x","host":"192.0.2.8","index":1,"id":{"name":"x"},"carriers":[{"name":"ssh","short":"ssh","proto":"ssh","port":22,"subnet":"10.77.1.0/30"}]}],"forwards":[{"id":1,"ports":"7443","proto":"tcp","exit":"x"}]}}' > $C; chmod 600 $C
printf '127.0.0.1:2255\npanel-pass-1\n' | fastlane panel-passwd > "$T/out" 2>&1; systemctl start fastlane; stable "$V"; ok $? "an entry with the panel: $(tail -2 "$T/out" | head -1 | cut -c1-60)"
api(){ curl -sk --max-time 60 -b "$T/jar" -c "$T/jar" -H 'X-FastLane: 1' -H 'Content-Type: application/json' "$@"; }
U=https://127.0.0.1:2255/api
api -d '{"user":"admin","pass":"panel-pass-1"}' $U/login > "$T/out"; api $U/overview | grep -q '"exits"'; ok $? "signed in"
broken_entry(){ nft delete table ip fastlane_entry; sysctl -qw net.ipv4.ip_forward=0; chmod 644 $C; systemctl disable -q fastlane; }
whole_entry(){ nft list table ip fastlane_entry > /dev/null 2>&1 && [ "$(cat /proc/sys/net/ipv4/ip_forward)" = 1 ] && [ "$(stat -c %a $C)" = 600 ] && systemctl is-enabled -q fastlane; }
whole_entry; ok $? "whole to begin with"; broken_entry; is "$(api "$U/health?fresh=1" | python3 -c 'import json,sys; print(*sorted(r["id"] for r in json.load(sys.stdin)["repairs"]))')" "enable forwarding nat perms" "the panel, in its confinement, sees the same"
api -d '{"repairs":["nat"]}' $U/health/repair | grep -q error; ok $? "it asks for a confirmation"
api -d '{"repairs":["nat; touch /x"],"accept":true}' $U/health/repair | grep -q error; ok $? "and takes known names only"
api -d '{"repairs":["enable","forwarding","nat","perms"],"accept":true}' $U/health/repair > "$T/out"
for _ in $(seq 30); do sleep 1; api $U/health/log | grep -q 'END ok' && break; done; whole_entry; ok $? "repaired from the panel $(head -c 200 "$T/out")"; api $U/health/log | head -c 900; echo
grep -q 'BEGIN by panel:admin' /var/lib/fastlane/repair.log; ok $? "the log says who"
systemctl stop fastlane; rm -r /etc/fastlane; mv "$T/exit" /etc/fastlane; systemctl start fastlane; stable "$V"; ok $? "the exit runs again"

kill $LOCAL
inv(){ fastlane invite "$1" 2>/dev/null | grep -o 'FL2:[A-Za-z0-9_-]*' | head -1; }
[ -n "$(inv second)" ]; ok $? "another client can be invited"
# keys must not get into the log or a process list
python3 - "$C" > "$T/secrets" <<'P'
import base64,json,sys
from cryptography.hazmat.primitives.ciphers.aead import AESGCM
b=base64.b64decode; e=json.load(open(sys.argv[1].replace('.json','.secrets.json')))
m=json.loads(AESGCM(b(open(sys.argv[1].replace('.json','.secrets.key')).read())).decrypt(b(e['nonce']),b(e['data']),b'fastlane-secrets-1'))
print('\n'.join(l for v in m.values() for l in v.split('\n') if len(l)>=16 and not l.startswith('---')))
P
[ -s "$T/secrets" ]; ok $? "$(wc -l < "$T/secrets") lines of secrets to look for"
{ journalctl -u fastlane --no-pager; ps axww -o args; cat /run/fastlane/* 2>/dev/null; } | grep -v 'FL2:' | grep -cFf "$T/secrets" > "$T/n"; is "$(cat "$T/n")" 0 "secrets in the log, the process list or the status files"

echo "### what the confined service may and may not do"
u=/etc/systemd/system/fastlane-probe.service
try(){ sed "s#^ExecStart=.*#ExecStart=/bin/bash -c '$1'#; s/^Restart=.*/Restart=no/; s/^\[Service\]/[Service]\nType=oneshot/" /etc/systemd/system/fastlane.service > $u; systemctl daemon-reload; systemctl start fastlane-probe 2>/dev/null; }
try 'touch /usr/local/bin/x'; [ ! -e /usr/local/bin/x ]; ok $? "it cannot write to /usr"
try 'touch /etc/x'; [ ! -e /etc/x ]; ok $? "nor to /etc"
try 'touch /usr/local/lib/fastlane/bin/x \&\& rm /usr/local/lib/fastlane/bin/x \&\& touch /etc/fastlane/x \&\& rm /etc/fastlane/x'; ok $? "it can write its own files"
try 'systemd-run --quiet --collect --wait touch /usr/local/x-update'; [ -e /usr/local/x-update ]; ok $? "an update started from the panel leaves the confinement"
try 'script -qec "systemd-run --quiet --collect --pty touch /usr/local/x-term" /dev/null'; [ -e /usr/local/x-term ]; ok $? "so does the shell of the web terminal"
rm -f $u /usr/local/x-update /usr/local/x-term; systemctl daemon-reload

echo "### an update that does not run is undone"
mkdir "$T/bad"; B="fastlane-v9.9.9-linux-$A.tar.gz"
printf '#!/bin/sh\ncase $1 in version) echo fastlane v9.9.9;; config-schema) echo 2;; *) exit 1;; esac\n' > "$T/bad/fastlane"; chmod +x "$T/bad/fastlane"
(cd "$T/bad" && tar -czf "$B" fastlane && sha256sum "$B" > SHA256SUMS)
if grep -q 'BEGIN PUBLIC KEY' internal/update/release.pub; then
  fastlane update -y -file "$T/bad/$B" > "$T/out" 2>&1; [ $? = 1 ] && grep -q "has no signature" "$T/out"; ok $? "unsigned: $(tail -1 "$T/out")"
  # the same program, but it knows the key of this test
  printf '{"Replace":{"%s":"%s"}}' "$PWD/internal/update/release.pub" "$T/pub" > "$T/overlay"
  CGO_ENABLED=0 go build -buildvcs=false -trimpath -overlay "$T/overlay" -ldflags "-s -w -X main.version=$V" -o "$T/testkey" ./cmd/fastlane; ok $? "built with the key of this test"
  systemctl stop fastlane; install -m 755 "$T/testkey" /usr/local/bin/fastlane; systemctl start fastlane
  openssl dgst -sha256 -sign "$T/other" "$T/bad/SHA256SUMS" | openssl base64 -A > "$T/bad/SHA256SUMS.sig"
  fastlane update -y -file "$T/bad/$B" > "$T/out" 2>&1; [ $? = 1 ] && grep -q "not signed by" "$T/out"; ok $? "another key: $(tail -1 "$T/out")"
  openssl dgst -sha256 -sign "$T/key" "$T/bad/SHA256SUMS" | openssl base64 -A > "$T/bad/SHA256SUMS.sig"
fi
fastlane update -y -file "$T/bad/$B" > "$T/out" 2>&1; [ $? = 1 ] && grep -q "is back in place" "$T/out"; ok $? "$(tail -1 "$T/out")"
stable "$V"; ok $? "$V runs"

if [ -x "$T/testkey" ]; then
echo "### a panel elsewhere updates this server, without SSH"
N=v9.9.8; B="fastlane-$N-linux-$A.tar.gz"; R="$T/center/releases/$N"; mkdir -p "$T/good" "$R"; chmod -R 700 "$T/center"
CGO_ENABLED=0 go build -buildvcs=false -trimpath -overlay "$T/overlay" -ldflags "-s -w -X main.version=$N" -o "$T/good/fastlane" ./cmd/fastlane; ok $? "a newer release"
tar -C "$T/good" -czf "$R/$B" fastlane; cp install.sh "$R/"; (cd "$R" && sha256sum "$B" install.sh > SHA256SUMS)
openssl dgst -sha256 -sign "$T/key" "$R/SHA256SUMS" | openssl base64 -A > "$R/SHA256SUMS.sig"
ip netns add flcenter; ip link add flc0 type veth peer name flc1 netns flcenter; ip addr add 10.98.7.1/24 dev flc0; ip link set flc0 up
ip -n flcenter addr add 10.98.7.2/24 dev flc1; ip -n flcenter link set flc1 up; ip -n flcenter link set lo up
echo '{"role":"entry","client":{"exits":[]}}' > "$T/center.json"; printf '0.0.0.0:2266\npanel-pass-1\n' | "$T/good/fastlane" panel-passwd -c "$T/center.json" > /dev/null 2>&1
# the same program as its own process, with its own files; it has the release already, and the server cannot get it from GitHub
ip netns exec flcenter unshare -m bash -c "mount --make-rprivate /; mount --bind '$T/center' /var/lib/fastlane; mkdir -p /run/fastlane; mount -t tmpfs t /run/fastlane; exec '$T/good/fastlane' run -c '$T/center.json'" > "$T/center.log" 2>&1 & CENTER=$!
sleep 3; U=https://10.98.7.2:2266/api; api -d '{"user":"admin","pass":"panel-pass-1"}' $U/login > /dev/null
api -d '{"addrs":["10.98.7.2:2266"]}' $U/nodes/center > /dev/null
api -d '{"name":"here"}' $U/nodes/token | python3 -c 'import json,sys;print(json.load(sys.stdin)["token"])' | fastlane node join -allow update,backup -y > "$T/out" 2>&1; ok $? "joined: $(tail -1 "$T/out")"
here(){ api $U/nodes | python3 -c "import json,sys;d=json.load(sys.stdin);n=d['nodes'][0]['live'];h=n['hello'];print($1)"; }
up(){ for _ in $(seq 40); do [ "$(here "n['online'] and h['version']==h['status']['version']=='$1' and h['status']['service']")" = active ] && return; sleep 1; done; here "n"; return 1; }
up "$V"; ok $? "the panel sees it, with its service"
api -d '{"lines":20}' $U/nodes/here/logs | grep -q fastlane; ok $? "and its log"
njob(){ api -d "$1" $U/nodes/jobs > "$T/job"; for _ in $(seq 240); do [ "$(here "d['jobs'][0]['state']")" = running ] || break; sleep 1; done; here "d['jobs'][0]['state']+' '+d['jobs'][0].get('error','')"; }
is "$(njob "{\"kind\":\"update\",\"nodes\":[\"here\"],\"version\":\"$N\"}")" "done " "updated from the panel"
stable "$N"; ok $? "$N runs"; up "$N"; ok $? "the agent runs the new version too"
is "$(njob '{"kind":"rollback","nodes":["here"]}')" "done " "and back"
stable "$V"; ok $? "$V runs"; up "$V"; ok $? "the agent too"
# one that does not run
R="$T/center/releases/v9.9.9"; mkdir -p "$R"; cp "$T/bad/fastlane-v9.9.9-linux-$A.tar.gz" install.sh "$R/"; (cd "$R" && sha256sum ./*.tar.gz install.sh | sed 's# \./# #' > SHA256SUMS); openssl dgst -sha256 -sign "$T/key" "$R/SHA256SUMS" | openssl base64 -A > "$R/SHA256SUMS.sig"
r=$(njob '{"kind":"update","nodes":["here"],"version":"v9.9.9"}'); [[ $r == failed*"back in place"* ]]; ok $? "a broken release: $r"
stable "$V"; ok $? "$V runs"; up "$V"; ok $? "and the panel still has it"
is "$(api -d '{}' $U/nodes/here/remove)" '{"ok":true}' "removed"; sleep 3
[ ! -e /etc/fastlane/node.json ] && ! systemctl is-active -q fastlane-node && running "$V"; ok $? "the agent is gone, the tunnels are not"
kill $CENTER; wait $CENTER 2>/dev/null; ip link del flc0; ip netns del flcenter
grep -E "panic|DATA RACE" "$T/center.log"
fi

echo "### back to v1.2.0, which cannot read separate secrets"
head -c 100000 "$T/old/fastlane" > /usr/local/bin/fastlane.prev; chmod 755 /usr/local/bin/fastlane.prev; p=$(systemctl show -p MainPID --value fastlane)
fastlane update -rollback > "$T/out" 2>&1; [ $? = 1 ] && [ "$p" = "$(systemctl show -p MainPID --value fastlane)" ] && running "$V"; ok $? "a kept version that is cut off is refused, the service goes on: $(tail -1 "$T/out")"
cp "$T/old/fastlane" /usr/local/bin/fastlane.prev
fastlane update -rollback > "$T/out" 2>&1; ok $? "rollback: $(grep -c 'writing them back' "$T/out") note"
is "$(plain)" plain "secrets written back"
[ ! -e /etc/fastlane/config.secrets.json ]; ok $? "separate files removed"
stable v1.2.0; ok $? "v1.2.0 runs"
[ "$(wd)" != 3min ] && [ "$(wd)" != 6s ]; ok $? "and is not killed by a watchdog it does not know ($(wd))"

echo "### uninstall"
sh "$T/signed.sh" "$T/r/$F" > "$T/out" 2>&1
mkdir -p /etc/golden-gre; echo "DEV=mine" > /etc/golden-gre/home.conf # a tunnel of the admin's own
fastlane uninstall -y > "$T/out" 2>&1; ok $? "uninstall"
is "$(ls /etc/golden-gre)" home.conf "somebody else's Golden-GRE tunnel is left alone"; rm -r /etc/golden-gre
left=$(ls -d /etc/fastlane /usr/local/bin/fastlane* /usr/local/lib/fastlane /etc/systemd/system/fastlane* /var/lib/fastlane /run/fastlane 2>/dev/null); is "$left" "" "nothing left"
rm -rf "$T"; echo; echo "passed $pass, failed $fail"; [ $fail = 0 ]

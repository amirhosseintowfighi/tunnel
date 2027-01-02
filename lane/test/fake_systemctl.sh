#!/bin/bash
# A systemctl for the tests: it knows the services fastlane and fastlane-node,
# and starts what ExecStart of their units says. $FAKE is its directory. A
# command line in $FAKE/NAME.cmd comes before the unit's.
set -u
cmd=''; names=(); quiet=0
for a in "$@"; do case $a in -q|--quiet) quiet=1;; --now) now=1;; -*) ;; *) if [ -z "$cmd" ]; then cmd=$a; else names+=("$a"); fi;; esac; done
n=${names[0]:-}; n=${n%.service}; pidf=$FAKE/$n.pid; U=/etc/systemd/system/$n.service
up(){ [ -s "$pidf" ] && kill -0 "$(cat "$pidf")" 2>/dev/null && ! grep -q '^State:.Z' "/proc/$(cat "$pidf")/status"; }
stop(){ up || return 0; echo stop >> "$FAKE/$n.log"; local p; p=$(cat "$pidf"); rm -f "$pidf"; kill "$p"; for _ in $(seq 100); do kill -0 "$p" 2>/dev/null || break; sleep 0.1; done; }
start(){ local c; c=$(cat "$FAKE/$n.cmd" 2>/dev/null || sed -n 's/^ExecStart=//p' "$U"); [ -n "$c" ] || exit 5
  # Restart=always, unless the condition of the unit says no
  setsid bash -c 'echo $$ > '"$pidf"'.sup; while :; do '"$c"' >> '"$FAKE/$n.out"' 2>&1 & p=$!; echo $p > '"$pidf"'; wait $p; [ "$(cat '"$pidf"' 2>/dev/null)" = $p ] || exit
    f=$(sed -n "s/^ConditionPathExists=//p" '"$U"' 2>/dev/null); [ -z "$f" ] || [ -e "$f" ] || { rm -f '"$pidf"'; exit; }; sleep 1; done' < /dev/null > /dev/null 2>&1 &
  sleep 0.5; }
case $cmd in
  is-active) if up; then [ $quiet = 1 ] || echo active; else [ $quiet = 1 ] || echo inactive; exit 3; fi;;
  is-enabled) [ -e "$FAKE/$n.on" ];;
  enable) touch "$FAKE/$n.on"; [ -z "${now:-}" ] || start;;
  disable) rm -f "$FAKE/$n.on"; [ -z "${now:-}" ] || stop;;
  start) up || start;;
  stop) stop;;
  restart) stop; start;;
  reload) up && kill -HUP "$(cat "$pidf")";;
  daemon-reload|reset-failed) ;;
  *) exit 1;;
esac

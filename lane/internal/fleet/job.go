package fleet

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Base is where our files are on a server (tests change it).
var Base = "/var/lib/fastlane-fleet"

// Bin is where FastLane is (tests change it).
var Bin = "/usr/local/bin/fastlane"

// Job is a script that runs on a server by itself.
type Job struct {
	ID    string
	State string // queued | running | done | failed | lost
	Code  int    // of a failed one
	Log   string
	off   int
}

const maxLog = 256 << 10

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Start sends a script and starts it. Sending the same id again does nothing if
// it is there already, so a call that was cut can simply be repeated.
func Start(ctx context.Context, r Runner, id, script string, args ...string) (*Job, error) {
	a := append([]string{Base, id, strconv.Itoa(len(script))}, args...)
	if _, err := Call(ctx, r, startScript, a, []byte(script)); err != nil {
		return nil, err
	}
	return &Job{ID: id, State: "queued"}, nil
}

// The script arrives complete or not at all; the job starts once. It outlives
// the connection, and the service of FastLane, which it may restart.
const startScript = `set -eu; umask 077
base=$1 d=$1/jobs/$2 id=$2 size=$3; shift 3
mkdir -p "$base/jobs"
if [ ! -d "$d" ]; then
  find "$base/jobs" -mindepth 1 -maxdepth 1 -type d -mtime +7 -exec rm -rf -- {} +
  t=$(mktemp -d "$base/jobs/.new-XXXXXX"); cat > "$t/run"
  [ "$(wc -c < "$t/run")" -eq "$size" ] || { rm -rf "$t"; echo "the script arrived cut off" >&2; exit 75; }
  cat > "$t/wrap" <<'W'
cd "$1" || exit; shift
mkdir started 2>/dev/null || exit 0
set_state(){ echo "$1" > state.new; mv state.new state; }
echo $$ > pid; cat /proc/sys/kernel/random/boot_id > boot; set_state running
sh ./run "$@" > log 2>&1 < /dev/null; c=$?
if [ $c = 0 ]; then set_state done; else set_state "failed $c"; fi
W
  echo queued > "$t/state"; mv -T "$t" "$d" 2>/dev/null || rm -rf "$t"
fi
[ "$(cat "$d/state")" = queued ] || exit 0
if [ -d /run/systemd/system ] && command -v systemd-run > /dev/null; then
  systemd-run --quiet --collect --unit "fastlane-job-$id" sh "$d/wrap" "$d" "$@"
else
  setsid sh "$d/wrap" "$d" "$@" > /dev/null 2>&1 < /dev/null &
fi`

// Poll reads the state and what is new in the log.
func (j *Job) Poll(ctx context.Context, r Runner) error {
	out, err := Call(ctx, r, pollScript, []string{Base, j.ID, strconv.Itoa(j.off + 1)}, nil)
	if err != nil {
		return err
	}
	st, log, ok := bytes.Cut(out, []byte("\n"))
	if !ok {
		return errors.New("the answer was cut off")
	}
	f := strings.Fields(string(st))
	if len(f) == 0 {
		return errors.New("the job has no state")
	}
	switch f[0] {
	case "queued", "running", "done", "failed", "lost":
		j.State = f[0]
	default:
		return errors.New("the job has no state")
	}
	if len(f) > 1 {
		j.Code, _ = strconv.Atoi(f[1])
	}
	j.off += len(log)
	if j.Log += Clean(string(log)); len(j.Log) > maxLog {
		j.Log = strings.ToValidUTF8(j.Log[len(j.Log)-maxLog:], "")
	}
	return nil
}

const pollScript = `cd "$1/jobs/$2" 2>/dev/null || { echo lost; exit 0; }
s=$(cat state)
if [ "$s" = running ] && ! { [ "$(cat boot)" = "$(cat /proc/sys/kernel/random/boot_id)" ] && grep -q wrap "/proc/$(cat pid)/cmdline" 2>/dev/null; }; then
  s=$(cat state); [ "$s" != running ] || s=lost
fi
echo "$s"; [ ! -f log ] || tail -c "+$3" log | head -c 65536`

// Ended says whether nothing more will happen.
func (j *Job) Ended() bool { return j.State == "done" || j.State == "failed" || j.State == "lost" }

// Err is nil for a job that is done.
func (j *Job) Err() error {
	switch j.State {
	case "done":
		return nil
	case "lost":
		return errors.New("the server stopped or restarted while the task ran; start it again")
	case "failed":
		last := strings.TrimSpace(j.Log)
		if i := strings.LastIndexByte(last, '\n'); i >= 0 {
			last = last[i+1:]
		}
		return fmt.Errorf("%s", last)
	}
	return errors.New("not finished")
}

var pollEvery = 3 * time.Second

// Do runs a script as a job and follows it to its end, through as many
// connections as that takes. seen gets the log as it grows.
func Do(ctx context.Context, r Runner, seen func(log string), script string, args ...string) (*Job, error) {
	j, err := Start(ctx, r, newID(), script, args...)
	if err != nil {
		return nil, err
	}
	bad := 0
	for {
		n := j.off
		if err := j.Poll(ctx, r); err != nil {
			if bad++; bad >= 10 || ctx.Err() != nil || !temporary(err) { // each is a minute or so of trying
				return j, fmt.Errorf("the task goes on, but the server cannot be reached: %w", err)
			}
			continue
		}
		bad = 0
		if seen != nil && j.off > n {
			seen(j.Log)
		}
		if j.Ended() && j.off == n { // the log is read to its end, too
			return j, j.Err()
		}
		select {
		case <-ctx.Done():
			return j, ctx.Err()
		case <-time.After(map[bool]time.Duration{true: 0, false: pollEvery}[j.Ended()]):
		}
	}
}

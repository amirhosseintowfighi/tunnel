package fleet

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Release says what to install and how to know that it is genuine.
type Release struct {
	Version string
	Base    string // https://.../releases/download
	Key     string // public key (PEM) of the signature
}

var versionRe = regexp.MustCompile(`^v\d{1,4}\.\d{1,4}\.\d{1,4}(-rc\.\d{1,4})?$`)

// ValidVersion says whether v is the name of a release.
func ValidVersion(v string) bool { return versionRe.MatchString(v) }

func (r Release) check() error {
	if !ValidVersion(r.Version) {
		return errors.New("a version looks like v1.3.0")
	}
	if !strings.Contains(r.Key, "BEGIN PUBLIC KEY") || strings.Contains(r.Key, "'") {
		return errors.New("this build knows no release key, so it cannot check what it installs elsewhere")
	}
	if !strings.HasPrefix(r.Base, "https://") {
		return errors.New("releases come over https only")
	}
	return nil
}

// common is the start of the scripts that handle a release: V, D (its files),
// F (the archive), and genuine, which checks the signature and both hashes.
func (r Release) common() string {
	return "KEY=" + quote(strings.TrimSpace(r.Key)) + `
set -eu; umask 077
V=$2 D=$1/files/$2
case $(uname -m) in x86_64|amd64) A=amd64;; aarch64|arm64) A=arm64;; *) echo "FastLane does not run on $(uname -m)"; exit 1;; esac
F=fastlane-$V-linux-$A.tar.gz
command -v openssl > /dev/null || { echo "openssl is missing: run the check first"; exit 1; }
mkdir -p "$D"; cd "$D"
hash_ok(){ w=$(awk -v f="$1" '$2 == f {print $1; exit}' SHA256SUMS); [ -n "$w" ] && [ "$w" = "$(sha256sum "$1" 2>/dev/null | cut -d' ' -f1)" ]; }
signed(){ [ -s SHA256SUMS ] && [ -s SHA256SUMS.sig ] || return 1
  printf '%s\n' "$KEY" > key.pem
  openssl base64 -d -A -in SHA256SUMS.sig -out sig 2>/dev/null && openssl dgst -sha256 -verify key.pem -signature sig SHA256SUMS > /dev/null 2>&1; }
genuine(){ signed && hash_ok "$F" && hash_ok install.sh; }
`
}

// fetch downloads on the server itself. $3 is the address of the release. URL,
// TO and CERT are set instead when the panel hands out the archive.
const fetchBody = `
genuine && { echo "$V is here already"; exit 0; }
get(){ curl -fsS -L --proto '=https' --proto-redir '=https' --max-redirs 5 --connect-timeout 20 --speed-limit 1024 --speed-time 60 --retry 4 --retry-delay 3 --max-filesize "$3" -o "$2.part" "$1" && mv "$2.part" "$2"; }
command -v curl > /dev/null || { echo "curl is missing: run the check first"; exit 1; }
if [ -n "${URL-}" ]; then
  printf '%s\n' "$CERT" > panel.pem
  echo "getting $F from the panel"
  printf 'url = "%s"\nresolve = "%s"\n' "$URL" "$TO" | curl -K - -fsS --noproxy '*' --proto '=https' --cacert panel.pem --connect-timeout 10 --speed-limit 1024 --speed-time 60 --max-filesize 536870912 -o "$F.part"
  mv "$F.part" "$F"
else
  for f in SHA256SUMS SHA256SUMS.sig install.sh; do get "$3/$V/$f" "$f" 1048576; done
  signed || { echo "SHA256SUMS is not signed by the FastLane release key"; exit 1; }
  echo "downloading $F"; get "$3/$V/$F" "$F" 536870912
fi
genuine || { rm -f "$F"; echo "the files are not those of the release"; exit 1; }
echo "$V: signature and checksums ok"`

const installBody = `
genuine || { echo "the files are not those of the release"; exit 1; }
umask 022
B=$3; export FASTLANE_BIN="${B%/*}"
if [ -x "$B" ] && [ "$("$B" version)" = "fastlane $V" ]; then echo "$V is installed already"; exit 0; fi
if [ -x "$B" ] && "$B" update -h 2>&1 | grep -q -- -file; then "$B" update -y -file "$D/$F"
elif [ -x "$B" ]; then "$B" update -y -version "$V"
else sh ./install.sh "./$F"; fi
[ "$("$B" version)" = "fastlane $V" ] || { echo "$V did not stay: $("$B" version) runs"; exit 1; }
echo "installed $V"
find "$1/files" -mindepth 1 -maxdepth 1 -type d ! -name "$V" -exec rm -rf -- {} +`

const prepareBody = `set -eu
[ -d /run/systemd/system ] || { echo "FastLane needs systemd"; exit 1; }
case $(uname -m) in x86_64|amd64|aarch64|arm64) ;; *) echo "FastLane does not run on $(uname -m)"; exit 1;; esac
need=
for p in curl:curl openssl:openssl nft:nftables ip:iproute2 modprobe:kmod; do command -v "${p%%:*}" > /dev/null || need="$need ${p#*:}"; done
[ -e /etc/ssl/certs/ca-certificates.crt ] || [ -e /etc/pki/tls/certs/ca-bundle.crt ] || need="$need ca-certificates"
if [ -n "$need" ]; then
  echo "installing$need"
  if command -v apt-get > /dev/null; then
    export DEBIAN_FRONTEND=noninteractive
    apt-get -o DPkg::Lock::Timeout=300 update; apt-get -o DPkg::Lock::Timeout=300 install -y --no-install-recommends $need
  elif command -v dnf > /dev/null; then dnf install -y $(echo "$need" | sed 's/iproute2/iproute/')
  else echo "install these yourself:$need"; exit 1; fi
fi
[ -c /dev/net/tun ] || modprobe tun 2>/dev/null || true
[ -c /dev/net/tun ] || { echo "/dev/net/tun is missing: turn on TUN in the panel of the provider"; exit 1; }
[ "$(df -Pk /usr/local | awk 'NR==2{print $4}')" -gt 204800 ] || { echo "less than 200 MB are free"; exit 1; }
echo "ready: $(uname -m), Linux $(uname -r)"`

const measureBody = `set -eu
echo "CPU: $(nproc) x $(sed -n 's/^model name[^:]*: //p' /proc/cpuinfo | head -1)"
if command -v openssl > /dev/null; then
  for c in aes-128-gcm chacha20-poly1305; do
    openssl speed -seconds 2 -bytes 1400 -evp $c 2>/dev/null | awk -v c=$c 'END{sub(/k$/,"",$NF); printf "%s: %.0f Mbit/s on one core\n", c, $NF*8/1000}'
  done
fi
t=$(mktemp ./disk.XXXXXX); trap 'rm -f "$t"' EXIT
dd if=/dev/zero of="$t" bs=1M count=64 conv=fsync 2>&1 | tail -1 | sed 's/.*, */disk: /'
echo "load: $(cut -d' ' -f1-3 /proc/loadavg)"`

// Prepare makes sure that FastLane can run there, and installs what it needs.
func Prepare(ctx context.Context, r Runner, seen func(string)) error {
	_, err := Do(ctx, r, seen, prepareBody)
	return err
}

// Measure times encryption and the disk. It uses no network.
func Measure(ctx context.Context, r Runner, seen func(string)) error {
	_, err := Do(ctx, r, seen, measureBody)
	return err
}

// Fetch lets the server download a release by itself.
func Fetch(ctx context.Context, r Runner, seen func(string), rel Release) error {
	if err := rel.check(); err != nil {
		return err
	}
	_, err := Do(ctx, r, seen, rel.common()+fetchBody, Base, rel.Version, rel.Base)
	return err
}

// Handout is where the panel gives out one file, once.
type Handout struct {
	Name string // that its certificate is for
	Addr netip.AddrPort
	Path string
	Cert string // the certificate (PEM), the only one that is accepted
}

// FetchFrom lets the server get the archive from the panel. The small files must
// be there. The address is a secret for as long as it works, so it is written
// into the script and not among the arguments, which every user can see.
func FetchFrom(ctx context.Context, r Runner, seen func(string), rel Release, h Handout) error {
	if err := rel.check(); err != nil {
		return err
	}
	if !nameRe.MatchString(h.Name) || !nameRe.MatchString(strings.ReplaceAll(h.Path, "/", "")) {
		return errors.New("bad address")
	}
	port, ip := strconv.Itoa(int(h.Addr.Port())), h.Addr.Addr().Unmap().String()
	if h.Addr.Addr().Unmap().Is6() {
		ip = "[" + ip + "]"
	}
	set := "URL=" + quote("https://"+h.Name+":"+port+h.Path) + " TO=" + quote(h.Name+":"+port+":"+ip) + "\nCERT=" + quote(strings.TrimSpace(h.Cert)) + "\n"
	_, err := Do(ctx, r, seen, set+rel.common()+fetchBody, Base, rel.Version, rel.Base)
	return err
}

// Seen asks the server from which address we come to it.
func Seen(ctx context.Context, r Runner) (netip.Addr, error) {
	out, err := Call(ctx, r, `echo "${SSH_CLIENT%% *}"`, nil, nil)
	if err != nil {
		return netip.Addr{}, err
	}
	return netip.ParseAddr(strings.TrimSpace(string(out)))
}

// Install installs the release that was fetched, or updates to it; a version
// that does not stay up is replaced by the earlier one ("fastlane update").
func Install(ctx context.Context, r Runner, seen func(string), rel Release) error {
	if err := rel.check(); err != nil {
		return err
	}
	_, err := Do(ctx, r, seen, rel.common()+installBody, Base, rel.Version, Bin)
	return err
}

// Arch is the server's CPU as in the name of an archive.
func Arch(ctx context.Context, r Runner) (string, error) {
	out, err := Call(ctx, r, `uname -m`, nil, nil)
	if err != nil {
		return "", err
	}
	a := map[string]string{"x86_64": "amd64", "aarch64": "arm64"}[strings.TrimSpace(string(out))]
	if a == "" {
		return "", errors.New("FastLane does not run on this CPU")
	}
	return a, nil
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]{0,120}$`)

var fileRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,100}$`)

var chunk = 1 << 20

// Upload sends a file of a release piece by piece, each over a connection of its
// own, and goes on where it was cut. What arrived is checked by its hash.
func Upload(ctx context.Context, r Runner, version, name string, f io.ReaderAt, size int64, step func(done int64)) error {
	if !versionRe.MatchString(version) || !fileRe.MatchString(name) {
		return errors.New("bad file name")
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(f, 0, size)); err != nil {
		return err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	ask := func(off int64, part []byte) (int64, error) {
		out, err := Call(ctx, r, uploadScript, []string{Base, version, name, sum, strconv.FormatInt(off, 10), strconv.Itoa(len(part)), strconv.FormatInt(size, 10)}, part)
		if err != nil {
			return 0, err
		}
		n, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
		if err != nil || n < 0 || n > size {
			return 0, errors.New("the server's answer makes no sense")
		}
		return n, nil
	}
	at, err := ask(-1, nil)
	for stuck := 0; err == nil && at < size; {
		part := make([]byte, min(int64(chunk), size-at))
		if _, err := f.ReadAt(part, at); err != nil && err != io.EOF {
			return err
		}
		var n int64
		if n, err = ask(at, part); err != nil {
			break
		}
		if n > at {
			stuck = 0
		} else if stuck++; stuck > 5 {
			return errors.New("the file does not grow on the server")
		}
		if at = n; step != nil {
			step(at)
		}
	}
	return err
}

// Prints how much of the file is there. The name of the unfinished file has the
// hash in it, so pieces of two files never mix.
const uploadScript = `set -eu; umask 077
d=$1/files/$2; mkdir -p "$d"; cd "$d"; p=.$4.part
sum(){ sha256sum "$1" 2>/dev/null | cut -d' ' -f1; }
[ "$(sum "$3")" != "$4" ] || { echo "$7"; exit 0; }
[ -f "$p" ] || : > "$p"
if [ "$6" -gt 0 ]; then
  t=$(mktemp .in.XXXXXX); trap 'rm -f "$t"' EXIT; cat > "$t"
  if [ "$(wc -c < "$t")" -eq "$6" ] && [ "$(wc -c < "$p")" -eq "$5" ]; then cat "$t" >> "$p"; fi
fi
n=$(wc -c < "$p")
if [ "$n" -ge "$7" ]; then
  if [ "$(sum "$p")" = "$4" ]; then mv "$p" "$3"; else rm -f "$p"; echo "the file arrived damaged" >&2; exit 1; fi
fi
echo "$n"`

// Status is what a server says about itself.
type Status struct {
	Hostname  string  `json:"hostname"`
	OS        string  `json:"os"`
	Arch      string  `json:"arch"`
	MachineID string  `json:"-"`
	CPU       float64 `json:"cpu"`
	Cores     int     `json:"cores"`
	Load      float64 `json:"load"`
	MemUsed   float64 `json:"mem_used"`
	MemTotal  float64 `json:"mem_total"`
	DiskUsed  float64 `json:"disk_used"`
	DiskTotal float64 `json:"disk_total"`
	RxBps     float64 `json:"rx_bps"`
	TxBps     float64 `json:"tx_bps"`
	Uptime    int64   `json:"uptime"`
	Version   string  `json:"version"`
	Role      string  `json:"role"`
	Service   string  `json:"service"` // active | inactive | failed | ...
	Tunnels   int     `json:"tunnels"` // devices of FastLane that are up
}

const statusScript = `cpu(){ awk '/^cpu /{print $2+$3+$4+$7+$8+$9, $5+$6; exit}' /proc/stat; }
dev=$(awk '$2=="00000000"{print $1; exit}' /proc/net/route)
net(){ awk -v d="$dev:" '{sub(/:/,": ")} $1==d{print $2, $10}' /proc/net/dev; }
a=$(cpu) n=$(net); sleep 1; b=$(cpu) m=$(net)
echo "cpu $a $b"; echo "net ${n:-0 0} ${m:-0 0}"
echo "cores $(nproc)"; echo "load $(cut -d' ' -f1 /proc/loadavg)"; echo "uptime $(cut -d. -f1 /proc/uptime)"
awk '/^MemTotal:/{t=$2} /^MemAvailable:/{a=$2} END{print "mem", (t-a)*1024, t*1024}' /proc/meminfo
df -Pk / | awk 'NR==2{print "disk", $3*1024, $2*1024}'
echo "hostname $(hostname)"; echo "arch $(uname -m)"; echo "machine $(cat /etc/machine-id 2>/dev/null)"
echo "os $(. /etc/os-release 2>/dev/null; echo "${PRETTY_NAME:-Linux}")"
B=/usr/local/bin/fastlane
if [ -x $B ]; then echo "version $($B version 2>/dev/null | cut -d' ' -f2)"; fi
echo "role $(sed -n 's/^ *"role": *"\([a-z]*\)".*/\1/p' /etc/fastlane/config.json 2>/dev/null | head -1)"
echo "service $(systemctl is-active fastlane 2>/dev/null)"
echo "tunnels $(ip -o link show up 2>/dev/null | grep -cE '^[0-9]+: f(l[0-9]|s)[a-z0-9]*[:@]')"`

// ReadStatus reads the status over one short connection.
func ReadStatus(ctx context.Context, r Runner) (Status, error) {
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	out, err := r.Run(ctx, statusScript, nil, nil)
	if err != nil {
		return Status{}, err
	}
	return parseStatus(string(out))
}

func parseStatus(out string) (s Status, err error) {
	word := func(v string, max int) string {
		v = strings.TrimSpace(strings.ReplaceAll(Clean(v), "\t", " "))
		if r := []rune(v); len(r) > max {
			v = string(r[:max])
		}
		return v
	}
	for _, l := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(l, " ")
		var n []float64
		for _, f := range strings.Fields(v) {
			x, err := strconv.ParseFloat(f, 64)
			if err != nil || !(x >= 0 && x < 1e18) {
				x = 0
			}
			n = append(n, x)
		}
		at := func(i int) float64 {
			if i < len(n) {
				return n[i]
			}
			return 0
		}
		switch k {
		case "cpu":
			if busy, idle := at(2)-at(0), at(3)-at(1); busy >= 0 && idle >= 0 && busy+idle > 0 {
				s.CPU = 100 * busy / (busy + idle)
			}
		case "net":
			s.RxBps, s.TxBps = max(0, at(2)-at(0))*8, max(0, at(3)-at(1))*8
		case "cores":
			s.Cores = int(min(at(0), 4096))
		case "load":
			s.Load = at(0)
		case "uptime":
			s.Uptime = int64(at(0))
		case "mem":
			s.MemUsed, s.MemTotal = at(0), at(1)
		case "disk":
			s.DiskUsed, s.DiskTotal = at(0), at(1)
		case "tunnels":
			s.Tunnels = int(min(at(0), 1000))
		case "hostname":
			s.Hostname = word(v, 64)
		case "arch":
			s.Arch = word(v, 16)
		case "os":
			s.OS = word(v, 60)
		case "machine":
			s.MachineID = word(v, 32)
		case "version":
			s.Version = word(v, 32)
		case "role":
			s.Role = word(v, 10)
		case "service":
			s.Service = word(v, 16)
		}
	}
	if s.Cores == 0 || s.MemTotal == 0 {
		return s, fmt.Errorf("the server's answer makes no sense")
	}
	return s, nil
}

// Moved checks that the server at addr is the one h is about: the same host key
// and, once logged in, the same machine. Nothing is changed.
func Moved(ctx context.Context, h Host, addr, machineID string) (Host, error) {
	n := h
	n.Addr = addr
	out, err := Call(ctx, n, `cat /etc/machine-id`, nil, nil)
	if err != nil {
		return h, err
	}
	if id := strings.TrimSpace(string(out)); machineID == "" || id != machineID {
		return h, errors.New("another machine answers there: it has the same host key, but another machine id (a copy of the server?)")
	}
	return n, nil
}

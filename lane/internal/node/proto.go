// Package node lets one panel, the center, look after other servers without SSH.
// A small service on each server, the agent, connects to the center by itself, so
// it works behind NAT and nothing has to be open there. Both sides know each
// other by a certificate that was fixed when the server joined: TLS 1.3 refuses
// everybody else. What the center can ask for is the list below and nothing else;
// each request is a name with its parameters, and the server itself decides which
// groups of them it allows.
package node

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"

	"lane/internal/config"
	"lane/internal/fleet"
	"lane/internal/health"
	"lane/internal/pathtest"
)

// Proto changes when an old agent and a new center would not understand each other.
const Proto = 1

// Groups of operations that a server allows.
const (
	Look    = "look"    // state, log, doctor: always
	Update  = "update"  // install a release, go back, restart, repair, tune
	Backup  = "backup"  // save and restore the configuration, with all its keys
	Tunnels = "tunnels" // make and remove tunnels to other servers
	Move    = "move"    // hand the server over to another center
)

// Groups in the order they are shown, without Look.
var Groups = []string{Update, Backup, Tunnels, Move}

// Explain says what a group means, in the words of the person who allows it.
func Explain(group string) string {
	return map[string]string{
		Look:    "see its state, its log and what the doctor says",
		Update:  "install signed releases, go back, restart, repair, tune the network",
		Backup:  "save and restore its configuration, which holds all its keys",
		Tunnels: "make and remove tunnels between this server and others",
		Move:    "hand this server over to another panel",
	}[group]
}

// Operations.
const (
	OpLogs         = "logs"
	OpDoctor       = "doctor"
	OpUpdate       = "update"
	OpRollback     = "rollback"
	OpRestart      = "restart"
	OpRepair       = "repair"
	OpTune         = "tune"
	OpBackup       = "backup"
	OpRestore      = "restore"
	OpExitSetup    = "exit-setup"
	OpInviteAdd    = "invite-add"
	OpInviteRemove = "invite-remove"
	OpExitAdd      = "exit-add"
	OpExitRemove   = "exit-remove"
	OpExitState    = "exit-state"
	OpPathTest     = "path-test"
	OpMove         = "move"
	OpRotate       = "rotate" // a new key for the server
	OpLeave        = "leave"  // the center lets it go
)

// The parameters of the operations.
type (
	LogsIn   struct{ Lines int }
	UpdateIn struct{ Version string }
	RepairIn struct{ Only []string }
	BackupIn struct{ Pass string }
	Archive  struct{ Data []byte }

	RestoreIn struct {
		Pass string
		Data []byte
	}
	ExitSetupIn struct {
		Host  string // address that entries connect to
		Index int
	}
	InviteIn struct{ Name, PublicIP string }
	Invite   struct {
		Invite string
		Made   bool // false: it was there already
		Others int  // clients besides this one
	}
	InviteRemoveIn struct {
		Name   string
		Unused bool // taken back at once: the secrets that it shares with others stay
	}
	ExitAddIn struct{ Name, Invite string }
	Made      struct{ Made bool } // false: it was there already
	NameIn    struct{ Name string }
	RemoveIn  struct{ Name, Pin string } // with a pin, only the exit of that invite
	ExitState struct {
		Health string
		Up     []string
		Down   []string
	}
	PathIn struct {
		Exit, Kind string
		Port       int
	}
	TokenIn struct{ Token string }
	Text    struct{ Text string }
)

type op struct {
	group string
	in    func() any
	check func(any) error
}

var (
	errBad  = errors.New("bad parameters")
	hostRe  = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)
	nothing = op{in: func() any { return &struct{}{} }}
)

func in[T any](group string, check func(*T) error) op {
	return op{group, func() any { return new(T) }, func(v any) error { return check(v.(*T)) }}
}

func plain(group string) op { o := nothing; o.group = group; return o }

func version(u *UpdateIn) error {
	if !fleet.ValidVersion(u.Version) {
		return errors.New("a version looks like v1.5.0")
	}
	if !HasAgent(u.Version) {
		return fmt.Errorf("%s has no agent, so the panel would lose this server: v1.5.0 is the first", u.Version)
	}
	return nil
}

// HasAgent says whether a release can be looked after this way. A build without
// a number is a newer one.
func HasAgent(v string) bool {
	if !fleet.ValidVersion(v) {
		return true
	}
	var major, minor int
	fmt.Sscanf(v, "v%d.%d", &major, &minor)
	return major > 1 || major == 1 && minor >= 5
}

func name(n string) error {
	if !config.NameRe.MatchString(n) {
		return errors.New("a name has letters, digits, dot, dash or underscore, 40 at most")
	}
	return nil
}

var ops = map[string]op{
	OpLogs: in(Look, func(l *LogsIn) error {
		if l.Lines < 1 || l.Lines > 500 {
			return errors.New("1 to 500 lines")
		}
		return nil
	}),
	OpDoctor:   plain(Look),
	OpUpdate:   in(Update, version),
	OpRollback: plain(Update),
	OpRestart:  plain(Update),
	OpRepair:   in(Update, func(r *RepairIn) error { return health.Check(r.Only) }),
	OpTune:     plain(Update),
	OpBackup: in(Backup, func(b *BackupIn) error {
		if len(b.Pass) < 8 || len(b.Pass) > 200 {
			return errors.New("the password of a backup has 8 to 200 characters")
		}
		return nil
	}),
	OpRestore: in(Backup, func(r *RestoreIn) error {
		if len(r.Data) == 0 || len(r.Data) > MaxArchive || len(r.Pass) > 200 {
			return errors.New("this is not a backup")
		}
		return nil
	}),
	OpExitSetup: in(Tunnels, func(e *ExitSetupIn) error {
		if _, err := netip.ParseAddr(e.Host); err != nil && !hostRe.MatchString(e.Host) {
			return errors.New("give the address that entries connect to")
		}
		if e.Index < 1 || e.Index > 99 {
			return errors.New("the number of an exit is 1 to 99")
		}
		return nil
	}),
	OpInviteAdd: in(Tunnels, func(i *InviteIn) error {
		if _, err := netip.ParseAddr(i.PublicIP); i.PublicIP != "" && err != nil {
			return errors.New("bad address")
		}
		return name(i.Name)
	}),
	OpInviteRemove: in(Tunnels, func(n *InviteRemoveIn) error { return name(n.Name) }),
	OpExitAdd: in(Tunnels, func(e *ExitAddIn) error {
		if _, err := config.DecodeInvite(e.Invite); err != nil {
			return err
		}
		return name(e.Name)
	}),
	OpExitRemove: in(Tunnels, func(r *RemoveIn) error { return name(r.Name) }),
	OpExitState:  in(Tunnels, func(n *NameIn) error { return name(n.Name) }),
	OpPathTest: in(Tunnels, func(p *PathIn) error {
		if err := pathtest.Check(p.Kind, p.Port); err != nil {
			return err
		}
		if p.Exit == "" { // all
			return nil
		}
		return name(p.Exit)
	}),
	OpMove:   in(Move, func(t *TokenIn) error { _, err := ReadToken(t.Token); return err }),
	OpRotate: plain(Look),
	OpLeave:  plain(Look),
}

// MaxArchive is the largest backup that is sent.
const MaxArchive = 4 << 20

// Ops lists the operations this version knows.
func Ops() (l []string) {
	for k := range ops {
		l = append(l, k)
	}
	slices.Sort(l)
	return l
}

// GroupOf returns the group of an operation, "" for an unknown one.
func GroupOf(name string) string { return ops[name].group }

// Read checks the parameters of an operation. Both sides do it: the agent does
// not rely on the center.
func Read(name string, raw json.RawMessage) (any, error) {
	o, ok := ops[name]
	if !ok {
		return nil, fmt.Errorf("unknown operation %.40q", name)
	}
	v := o.in()
	if len(raw) > 0 && !bytes.Equal(raw, []byte("null")) {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if d.Decode(v) != nil {
			return nil, errBad
		}
	}
	if o.check != nil {
		if err := o.check(v); err != nil {
			return nil, err
		}
	}
	return v, nil
}

func encode(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

// ---- messages ---------------------------------------------------------------------

// Hello is what a server says about itself each time.
type Hello struct {
	Proto   int          `json:"proto"`
	Version string       `json:"version"`
	Ops     []string     `json:"ops"`
	Allow   []string     `json:"allow"` // groups, besides Look
	Status  fleet.Status `json:"status"`
	Exits   []string     `json:"exits"`           // of an entry
	Clients []string     `json:"clients"`         // of an exit
	Index   int          `json:"index,omitempty"` // of an exit
	Host    string       `json:"host,omitempty"`  // of an exit: where entries connect to
}

// Command is one request to a server. Its id makes it happen once.
type Command struct {
	ID     string          `json:"id"`
	Op     string          `json:"op"`
	In     json.RawMessage `json:"in,omitempty"`
	Within int             `json:"within"` // seconds; after them nobody waits for it, and it must not start
}

// Result is the end of a command.
type Result struct {
	ID  string          `json:"id"`
	Err string          `json:"err,omitempty"`
	Out json.RawMessage `json:"out,omitempty"`
	Log string          `json:"log,omitempty"`
}

// Progress is the log of the command that runs, so far.
type Progress struct {
	ID  string `json:"id"`
	Log string `json:"log"`
}

type pollIn struct {
	Hello   Hello     `json:"hello"`
	Wait    int       `json:"wait"`          // milliseconds that the answer may take
	Got     []string  `json:"got,omitempty"` // commands that are here
	Done    []Result  `json:"done,omitempty"`
	Running *Progress `json:"running,omitempty"`
	NewCert []byte    `json:"new_cert,omitempty"` // the certificate (DER) it uses from now on
}

type pollOut struct {
	Commands []Command `json:"commands,omitempty"`
	Seen     []string  `json:"seen,omitempty"`  // results that arrived
	Addrs    []string  `json:"addrs,omitempty"` // where the center is, now and if it moves
}

type joinIn struct {
	Secret string `json:"secret"`
	Hello  Hello  `json:"hello"`
}

type joinOut struct {
	Name string `json:"name"`
}

// clip keeps the end of s.
func clip(s string, n int) string {
	if len(s) > n {
		s = strings.ToValidUTF8(s[len(s)-n:], "")
	}
	return s
}

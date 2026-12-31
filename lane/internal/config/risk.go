package config

import (
	"maps"
	"time"
)

// Some carriers are not for everybody: those that do not protect what they
// carry, and those that send packets a hosting provider may take for abuse.
// They run only after the administrator of that server accepted the warning.
const (
	RiskPlain = "plain" // no encryption
	RiskRaw   = "raw"   // hand-made TCP packets that belong to no connection
	RiskSpoof = "spoof" // a forged source address
)

// Risk tells why a carrier needs an approval; "" if it does not.
func (c Carrier) Risk() string {
	switch {
	case c.Wire == "spoof":
		return RiskSpoof
	case c.Wire == "raw-tcp":
		return RiskRaw
	}
	switch c.Proto {
	case "vxlan", "gre", "6to4", "4in6":
		return RiskPlain
	case "frp", "backhaul":
		if !c.Sealed {
			return RiskPlain
		}
	case "golden-gre":
		if c.Secret == "" {
			return RiskPlain
		}
	}
	return ""
}

// RiskText is the warning to show before a carrier is approved.
func RiskText(risk, lang string) string {
	fa := map[string]string{
		RiskPlain: "این تانل رمزنگاری ندارد. هر کسی در مسیر می‌تواند ترافیک را بخواند و دستکاری کند و سرور مقابل هم شناسایی نمی‌شود. فقط وقتی روشنش کنید که خود ترافیک رمز شده باشد (مثلاً VLESS با Reality یا WireGuard).",
		RiskRaw:   "این تانل بسته‌های TCP دست‌ساز می‌فرستد که به هیچ اتصال واقعی تعلق ندارند. سیستم‌های ضد حمله‌ی دیتاسنتر ممکن است آن را اسکن یا حمله ببینند و سرور را محدود کنند. قوانین استفاده (AUP) ارائه‌دهنده‌ی هر دو سرور را بخوانید؛ مسئولیت رعایت آن با شماست.",
		RiskSpoof: "این تانل آدرس مبدأ جعلی روی بسته‌ها می‌گذارد. تقریباً همه‌ی ارائه‌دهنده‌ها این کار را در قوانین استفاده (AUP) ممنوع کرده‌اند و ممکن است سرور یا حساب را ببندند؛ در بعضی کشورها غیرقانونی هم هست. فقط با اجازه‌ی ارائه‌دهنده‌ی هر دو سرور و با آدرسی که حق استفاده از آن را دارید روشنش کنید؛ مسئولیت با شماست.",
	}
	en := map[string]string{
		RiskPlain: "This carrier has no encryption. Anyone on the path can read and change the traffic, and the other server is not authenticated. Use it only if the traffic is encrypted itself (VLESS with Reality or WireGuard, for example).",
		RiskRaw:   "This carrier sends hand-made TCP packets that belong to no real connection. The abuse detection of a hosting provider may take them for a scan or an attack and limit the server. Read the acceptable use policy (AUP) of both providers; following it is your responsibility.",
		RiskSpoof: "This carrier puts a forged source address on its packets. Nearly every provider forbids that in its acceptable use policy (AUP) and may close the server or the account, and in some countries it is illegal. Use it only with the permission of both providers and with addresses you are entitled to use; the responsibility is yours.",
	}
	if lang == "fa" {
		return fa[risk]
	}
	return en[risk]
}

// Approval records who accepted the warning of a carrier.
type Approval struct {
	Risk string `json:"risk"`
	At   int64  `json:"at,omitempty"` // unix seconds
	By   string `json:"by"`           // setup | command | panel:NAME | earlier (in use before approvals existed)
}

// ByEarlier marks a carrier that was in use before approvals existed. It keeps
// running, with a warning, until somebody confirms or revokes it.
const ByEarlier = "earlier"

type Approvals map[string]Approval // by carrier name

// Allow reports whether c may run.
func (a Approvals) Allow(c Carrier) bool {
	r := c.Risk()
	return r == "" || a[c.Name].Risk == r
}

// Unconfirmed reports whether c runs only because it did so before.
func (a Approvals) Unconfirmed(c Carrier) bool {
	return c.Risk() != "" && a.Allow(c) && a[c.Name].By == ByEarlier
}

// Set returns a copy with c approved or not.
func (a Approvals) Set(c Carrier, on bool, by string) Approvals {
	n := maps.Clone(a)
	if n == nil {
		n = Approvals{}
	}
	if on && c.Risk() != "" {
		n[c.Name] = Approval{Risk: c.Risk(), At: time.Now().Unix(), By: by}
	} else {
		delete(n, c.Name)
	}
	return n
}

// approvalsKept is File.Approvals of a config in which every carrier without an
// approval is meant to have none.
const approvalsKept = 1

// New returns an empty configuration of the current kind.
func New(role string) *File {
	return &File{Schema: SchemaSecrets, Approvals: approvalsKept, Role: role}
}

// Migrate brings a configuration made by an earlier version up to date: what
// runs today goes on running.
func (f *File) Migrate() {
	if f.Approvals >= approvalsKept {
		return
	}
	f.Approvals = approvalsKept
	earlier := func(a Approvals, c Carrier) Approvals {
		if c.Risk() == "" || a.Allow(c) {
			return a
		}
		return a.Set(c, true, ByEarlier)
	}
	if f.Client != nil {
		for i := range f.Client.Exits {
			e := &f.Client.Exits[i]
			for _, c := range e.Carriers {
				e.Approved = earlier(e.Approved, c)
			}
		}
	}
	if f.Server != nil {
		for _, c := range f.Server.Carriers {
			f.Server.Approved = earlier(f.Server.Approved, c.Carrier)
		}
	}
}

// NoClientAddress says why a carrier cannot pass on packets with a client's own
// address ("" = it can).
func (c Carrier) NoClientAddress() string {
	if c.Proto == "lightway" {
		return "lightway replaces every source address with its own"
	}
	return ""
}

package config

// Template is a carrier the wizard can offer.
type Template struct {
	Name, Short, Proto, Wire string
	Port                     int
	Desc                     string
	Recommended              bool
}

// Catalog lists the built-in carriers. Order = default preference ("ordered" strategy).
var Catalog = []Template{
	{"noise-dns", "nsdns", "noise", "dns", 53, "Noise IK in valid DNS (UDP/53) - light, passes the 'DNS on :53' rule", true},
	{"rakhsh-dns", "rkdns", "rakhsh", "dns", 53, "UDP+DTLS+KCP+FEC inside valid DNS (UDP/53) - Rakhsh stack, shares :53 with noise-dns", true},
	{"noise-icmp", "nsicmp", "noise", "icmp", 0, "Noise IK in ICMP echo - for paths where only ping passes", true},
	{"rakhsh-icmp", "rkicmp", "rakhsh", "icmp", 0, "UDP-less Rakhsh stack in ICMP echo", false},
	{"rakhsh-udp", "rkudp", "rakhsh", "udp", 5353, "plain Rakhsh: UDP+DTLS+KCP+FEC+TUN (fast, easily cut on strict paths)", true},
	{"noise-udp", "nsudp", "noise", "udp", 5354, "Noise IK over raw UDP", false},
	{"web-tls", "web", "web", "", 443, "TLS/443 with Chrome fingerprint, nginx decoy (TCP; cut quickly on strict paths)", true},
}

package config

// Template is a carrier the wizard can offer.
type Template struct {
	Name, Short, Proto, Wire string
	Port                     int
	Desc                     string
	Recommended              bool
	NeedsEntryIP             bool   // exit must know the entry's public IP (stateless L2/L3 encapsulations)
	NeedsBinary              string // external program that must be installed on both ends
	NeedsV6                  bool   // both servers must know each other's public IPv6
	RandomPort               bool   // the wizard suggests a random high port instead of Port
}

// Catalog lists the built-in carriers, in default preference order.
var Catalog = []Template{
	// fastlane used to default to UDP 5353, the mDNS port, which many providers
	// rate-limit because it is abused for DDoS reflection; a random high port avoids that.
	{Name: "fastlane", Short: "fl", Proto: "fastlane", Wire: "udp", Port: 5353, RandomPort: true, Recommended: true,
		Desc: "FastLane: UDP + DTLS + error correction that follows the loss of the path"},
	{Name: "fastlane-dns", Short: "fldns", Proto: "fastlane", Wire: "dns", Port: 53, Recommended: true,
		Desc: "FastLane stack, every datagram a valid DNS message on UDP/53"},
	{Name: "fastlane-icmp", Short: "flicmp", Proto: "fastlane", Wire: "icmp", Recommended: false,
		Desc: "FastLane stack inside ICMP echo"},
	{Name: "sayeh", Short: "sy", Proto: "sayeh", Wire: "udp", Port: 51820, Recommended: true,
		Desc: "Sayeh: WireGuard + junk packets + header/size obfuscation (AmneziaWG-style, userspace)"},
	{Name: "sayeh-dns", Short: "sydns", Proto: "sayeh", Wire: "dns", Port: 53, Recommended: false,
		Desc: "Sayeh inside valid DNS on UDP/53"},
	{Name: "noise-dns", Short: "nsdns", Proto: "noise", Wire: "dns", Port: 53, Recommended: true,
		Desc: "Noise IK in valid DNS (UDP/53), lightest DNS carrier"},
	{Name: "noise-icmp", Short: "nsicmp", Proto: "noise", Wire: "icmp", Recommended: true,
		Desc: "Noise IK in ICMP echo, for paths where only ping passes"},
	{Name: "web-tls", Short: "web", Proto: "web", Port: 443, Recommended: true,
		Desc: "TLS/443, Chrome fingerprint, pinned cert, nginx decoy (TCP)"},
	{Name: "fastlane-raw", Short: "flraw", Proto: "fastlane", Wire: "raw-tcp", Port: 443, RandomPort: true, NeedsEntryIP: true,
		Desc: "FastLane stack inside raw TCP segments (no kernel socket; bypasses handshake/conntrack filters)"},
	{Name: "fastlane-spoof", Short: "flspf", Proto: "fastlane", Wire: "spoof", Port: 443, NeedsEntryIP: true,
		Desc: "FastLane stack in forged-source UDP (mutual IP spoofing, for source-IP whitelist firewalls)"},
	{Name: "ssh", Short: "ssh", Proto: "ssh", Port: 22, RandomPort: true,
		Desc: "a pool of SSH connections (OpenSSH banner, pinned host key) - for paths where only SSH gets through"},
	{Name: "xray", Short: "xr", Proto: "xray", Port: 443,
		Desc: "Xray VLESS + Reality: looks like a real HTTPS visit to a borrowed SNI (Xray-core fetched on demand)"},
	{Name: "frp", Short: "frp", Proto: "frp", Port: 7000,
		Desc: "fast reverse proxy (frp) carries the tunnel over one TCP stream (frp fetched on demand)"},
	{Name: "backhaul", Short: "bh", Proto: "backhaul", Port: 3080,
		Desc: "Backhaul reverse tunnel over TCP, tuned for Iran-abroad links (Backhaul fetched on demand)"},
	{Name: "lightway", Short: "lw", Proto: "lightway", Wire: "udp", Port: 27690, NeedsBinary: "lightway-server / lightway-client",
		Desc: "Lightway + wolfSSL (ExpressVPN open-source protocol, DTLS)"},
	{Name: "khaymali", Short: "kh", Proto: "khaymali", Port: 4443, NeedsBinary: "khaymali",
		Desc: "khaymali L3 TUN mode (Noise IK over TCP/camouflage)"},
	{Name: "golden-gre", Short: "gg", Proto: "golden-gre", Wire: "icmp", NeedsEntryIP: true, NeedsBinary: "golden-gre-relay",
		Desc: "Golden-GRE: GRE-in-FOU through its ICMP relay (needs GRE+FOU kernel modules)"},
	{Name: "vxlan", Short: "vx", Proto: "vxlan", Port: 4789, NeedsEntryIP: true,
		Desc: "plain VXLAN (kernel, no encryption) - fast where nothing is filtered"},
	{Name: "gre", Short: "gr", Proto: "gre", NeedsEntryIP: true,
		Desc: "plain GRE (kernel, no encryption) - IP proto 47, cut on many Iranian paths"},
	{Name: "6to4", Short: "s64", Proto: "6to4", NeedsEntryIP: true,
		Desc: "GRE over a private IPv6 carried in IP proto 41 (kernel) - for paths that drop 47 but pass 41"},
	{Name: "4in6", Short: "f46", Proto: "4in6", NeedsEntryIP: true, NeedsV6: true,
		Desc: "GRE between the servers' public IPv6 addresses (kernel) - when the IPv4 path is blocked"},
	{Name: "ipsec-udp", Short: "ipu", Proto: "ipsec", Wire: "udp", Port: 4500, RandomPort: true,
		Desc: "IPsec in the kernel, ESP inside UDP; also from behind NAT"},
	{Name: "ipsec-esp", Short: "ipe", Proto: "ipsec", Wire: "esp", Port: 4500, RandomPort: true,
		Desc: "IPsec in the kernel, plain ESP (IP proto 50): the least overhead"},
	{Name: "ipsec-fou", Short: "ipf", Proto: "ipsec", Wire: "fou", Port: 4500, RandomPort: true,
		Desc: "IPsec in the kernel inside GRE over UDP (FOU)"},
	{Name: "ipsec-moi", Short: "ipm", Proto: "ipsec", Wire: "moi", Port: 4500, RandomPort: true,
		Desc: "IPsec in the kernel inside MPLS over IP (IP proto 137), where the kernel has it"},
	{Name: "web-wss", Short: "wss", Proto: "wss", Port: 8443, Recommended: true,
		Desc: "WebSocket in TLS 1.3, Chrome fingerprint, pinned cert, nginx decoy (TCP) - for paths where only web ports get through"},
	{Name: "link-gre", Short: "lkg", Proto: LinkProto, Wire: "gre", NeedsEntryIP: true,
		Desc: "a path for frp / backhaul / xray, not a tunnel of its own: GRE (IP proto 47)"},
	{Name: "link-6to4", Short: "lk6", Proto: LinkProto, Wire: "6to4", NeedsEntryIP: true,
		Desc: "a path for frp / backhaul / xray: GRE inside 6in4 (IP proto 41)"},
	{Name: "link-4in6", Short: "lk4", Proto: LinkProto, Wire: "4in6", NeedsEntryIP: true, NeedsV6: true,
		Desc: "a path for frp / backhaul / xray: GRE between the public IPv6 addresses"},
	{Name: "link-wss", Short: "lkw", Proto: LinkProto, Wire: "wss", Port: 8443,
		Desc: "a path for frp / backhaul / xray: WebSocket in TLS, where only web ports get through"},
}

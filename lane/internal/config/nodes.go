package config

// NodeCenter is this panel as the center of servers that connect to it by
// themselves (see internal/node). Its key is what they recognise it by: with a
// backup of this section another server can take its place.
type NodeCenter struct {
	SNI     string   `json:"sni"`
	CertPEM string   `json:"cert_pem"`
	KeyPEM  string   `json:"key_pem" secret:"1"`
	Addrs   []string `json:"addrs"`            // where the servers find it, host:port
	Listen  string   `json:"listen,omitempty"` // a port of its own, besides the panel's
	List    []Node   `json:"list,omitempty"`
}

// Node is one of the servers.
type Node struct {
	Name      string `json:"name"`
	Pin       string `json:"pin,omitempty"`        // sha256 of its certificate; "" = has not joined
	NextPin   string `json:"next_pin,omitempty"`   // the one it changes to
	Joined    int64  `json:"joined,omitempty"`     // when
	JoinHash  string `json:"join_hash,omitempty"`  // of the secret in its token
	JoinUntil int64  `json:"join_until,omitempty"` // the token is good until then
	JoinPin   string `json:"join_pin,omitempty"`   // who used it: only that server may repeat it
}

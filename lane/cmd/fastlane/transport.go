package main

import (
	"strings"

	"lane/internal/config"
	"lane/internal/ui"
)

// askTransport asks how the helper program of t should carry its connections,
// and for the domain if that goes through a CDN.
func askTransport(t config.Template, reversed bool) (name, cdn string) {
	var l []config.Transport
	var items []string
	for _, v := range config.Transports[t.Proto] {
		if reversed && v.UDP {
			continue
		}
		label := v.Name
		if label == "" {
			label = "usual"
		}
		l, items = append(l, v), append(items, label+": "+v.Desc)
	}
	v := l[ui.Choose("How should "+t.Name+" travel?", items, 0)]
	if !v.CDN || reversed {
		return v.Name, ""
	}
	for {
		cdn = strings.ToLower(ui.Ask("Domain that points at this server through a CDN (empty = the entry connects directly)", ""))
		if cdn == "" || config.DomainRe.MatchString(cdn) {
			break
		}
		ui.Fail("%q is not a domain", cdn)
	}
	if cdn != "" {
		ui.Info("In the CDN: proxy that name, SSL mode Full (the certificate here is self-signed), WebSockets/gRPC on, and a port the CDN serves (443, 8443, 2053, 2083, 2087, 2096).")
		ui.Info("The CDN sees only what FastLane has encrypted. Its terms may forbid this use: read them.")
	}
	return v.Name, cdn
}

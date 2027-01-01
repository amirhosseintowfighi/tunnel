package main

import (
	"strings"
	"testing"

	"lane/internal/config"
)

func TestSetWay(t *testing.T) {
	l := []config.Carrier{
		{Name: "frp", Proto: "frp", Port: 7000, Sealed: true},
		{Name: "web-tls", Proto: "web"},
		{Name: "link-gre", Proto: config.LinkProto, Wire: "gre"},
	}
	old := map[string]config.Way{"frp": {Over: "link-gre"}}
	for _, x := range []struct{ engine, link, path, want, err string }{
		{"frp", "link-gre", "", "", ""},
		{"frp", "link-gre", "gre", "gre", ""},
		{"frp", "link-gre", "public", "public", ""},
		{"frp", "link-gre", "fast", "", "unknown path"},
		{"frp", "link-wss", "", "", "no link"},
		{"frp", "web-tls", "", "", "no link"},
		{"web-tls", "link-gre", "", "", "not one of"},
		{"nope", "link-gre", "", "", "no carrier"},
	} {
		w, err := setWay(old, l, x.engine, x.link, x.path)
		if x.err != "" {
			if err == nil || !strings.Contains(err.Error(), x.err) {
				t.Errorf("%v: %v", x, err)
			}
		} else if err != nil || w["frp"] != (config.Way{Over: "link-gre", Path: x.want}) {
			t.Errorf("%v: %v %v", x, w, err)
		}
	}
	w, err := setWay(old, l, "frp", "off", "")
	if err != nil || len(w) != 0 || len(old) != 1 {
		t.Errorf("off: %v %v, before: %v", w, err, old)
	}
}

package config

import "testing"

func TestRedactTokens(t *testing.T) {
	for in, want := range map[string]string{
		"got FL2:abcdefghijklmnopqrstuvwxyz_-09 from it": "got FL2:*** from it",
		"FLN1:abcdefghijklmnopqrstuvwxyz.":               "FLN1:***.",
		"an invite starts with FL2: or FL1:":             "an invite starts with FL2: or FL1:",
	} {
		if got := Redact(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

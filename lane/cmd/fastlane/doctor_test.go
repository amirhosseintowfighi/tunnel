package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"lane/internal/config"
	"lane/internal/sup"
)

func TestDoctorEntry(t *testing.T) {
	now := time.Now()
	c := &config.Client{Exits: []config.Exit{{Name: "a", Host: "192.0.2.1"}, {Name: "b", Host: "192.0.2.2"}, {Name: "c", Host: "192.0.2.3"}, {Name: "off", Host: "192.0.2.4", Disabled: true}}}
	good := sup.CState{Name: "x", Up: true, DownMbps: 50, SpeedAt: now}
	states := []sup.State{
		{Exit: "a", Active: "x", Updated: now, Carriers: []sup.CState{good, {Name: "y"}}},
		{Exit: "b", Updated: now, Carriers: []sup.CState{{Name: "x"}}},
		{Exit: "c", Active: "x", Updated: now.Add(-time.Hour), Carriers: []sup.CState{good}},
	}
	var l findings
	checkEntry(&l, c, states, true, now)
	if len(l) != 3 || l[0].Level != "ok" || l[1].Level != "bad" || l[2].Level != "bad" {
		t.Fatalf("%+v", l)
	}
}

func TestDoctorConfigModes(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte("{}"), 0o644)
	var l findings
	checkConfig(&l, &config.File{Schema: config.SchemaSecrets}, p)
	if l.count("bad") != 1 {
		t.Fatalf("a readable config passed: %+v", l)
	}
	os.Chmod(p, 0o600)
	l = nil
	if checkConfig(&l, &config.File{Schema: config.SchemaSecrets}, p); len(l) != 0 {
		t.Fatalf("%+v", l)
	}
}

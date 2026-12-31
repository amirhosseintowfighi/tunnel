package panel

import (
	"net"
	"strings"
	"testing"

	"lane/internal/config"
)

func TestReversedPorts(t *testing.T) {
	r := func(name string, port int) config.Carrier {
		return config.Carrier{Name: name, Port: port, Direction: config.Reverse}
	}
	off := r("old", 7009)
	off.Off = true
	c := config.Client{
		Forwards: []config.Forward{{ID: 1, Ports: "80,2000-2010", Proto: "tcp", Exit: "de"}},
		Exits:    []config.Exit{{Name: "de", Carriers: []config.Carrier{r("frp", 7000), {Name: "ssh", Port: 7005}, off}}, {Name: "nl"}},
	}
	for _, x := range []struct {
		exit string
		l    []config.Carrier
		want string // part of the error
	}{
		{"nl", []config.Carrier{r("frp", 7001)}, ""},
		{"nl", []config.Carrier{r("frp", 7005), r("xray", 7009)}, ""}, // a port of the exit, and one that is off
		{"de", []config.Carrier{r("frp", 7000)}, ""},                  // itself
		{"nl", []config.Carrier{r("frp", 7000)}, "tunnel frp of exit de"},
		{"de", []config.Carrier{r("xray", 7000)}, "tunnel frp of exit de"},
		{"nl", []config.Carrier{r("frp", 80)}, "forwarded port"},
		{"nl", []config.Carrier{r("frp", 2005)}, "forwarded port"},
		{"nl", []config.Carrier{r("frp", 22)}, "this server itself"},
		{"nl", []config.Carrier{r("frp", 7001), r("xray", 7001)}, "tunnel frp"},
		{"nl", []config.Carrier{{Name: "ssh", Port: 22}}, ""}, // not reversed: a port of the exit
	} {
		err := checkReversed(c, []int{22, 2244}, x.exit, x.l)
		if (err == nil) != (x.want == "") || err != nil && !strings.Contains(err.Error(), x.want) {
			t.Errorf("%s %+v: %v, want %q", x.exit, x.l, err, x.want)
		}
	}
}

func TestEntryPort(t *testing.T) {
	dir := t.TempDir()
	m := NewManagerIn(dir+"/c.json", dir, dir, &config.File{Role: "entry", Client: &config.Client{
		Panel: &config.Panel{Listen: "0.0.0.0:2244"},
		Exits: []config.Exit{{Name: "de", Index: 1, Carriers: []config.Carrier{{Name: "frp", Port: 7000, Direction: config.Reverse}}}},
	}}, t.Logf)
	for _, p := range []int{22, 2244, 7000, speedPort} {
		if _, err := m.entryPort(p); err == nil {
			t.Errorf("%d was given out", p)
		}
	}
	if p, err := m.entryPort(0); err != nil || p < 20000 || p > 60000 {
		t.Error(p, err)
	}
	l, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if _, err := m.entryPort(l.Addr().(*net.TCPAddr).Port); err == nil || !strings.Contains(err.Error(), "the program") {
		t.Error("a port that a program has:", err)
	}
	for in, want := range map[string]int{"0.0.0.0:2244": 2244, "[::]:80": 80, "": 0, "x": 0} {
		if got := listenPort(in); got != want {
			t.Errorf("%q: %d", in, got)
		}
	}
}

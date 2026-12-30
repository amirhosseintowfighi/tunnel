package health

import (
	"slices"
	"testing"
)

// The panel passes the names of repairs on to a program that runs as root.
func TestCheckTakesKnownNamesOnly(t *testing.T) {
	for _, a := range Actions {
		if err := Check([]string{a.ID}); err != nil {
			t.Error(err)
		}
	}
	for _, id := range []string{"", "nat ", "NAT", "nat,restart", "-c", "nat; id", "../nat", "nat\n"} {
		if Check([]string{"nat", id}) == nil {
			t.Errorf("%q was taken", id)
		}
	}
}

func TestPlan(t *testing.T) {
	l := []Finding{
		{Level: "bad", Repair: "restart"}, {Level: "bad", Repair: "nat"}, {Level: "warn", Repair: "perms", Arg: "/a"},
		{Level: "warn", Repair: "perms", Arg: "/b"}, {Level: "bad", Text: "for a person"}, {Level: "bad", Repair: "no such"},
	}
	ids := func(only ...string) (r []string) {
		for _, a := range Plan(l, only) {
			r = append(r, a.ID)
		}
		return r
	}
	if g := ids(); !slices.Equal(g, []string{"perms", "nat", "restart"}) {
		t.Error(g)
	}
	// what is asked for but not needed is not done
	if g := ids("nat", "config"); !slices.Equal(g, []string{"nat"}) {
		t.Error(g)
	}
	if g := Args(l, "perms"); !slices.Equal(g, []string{"/a", "/b"}) {
		t.Error(g)
	}
}

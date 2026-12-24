package panel

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

// A server without ports, events or history: the pages must get empty lists.
func TestNoNullLists(t *testing.T) {
	w := httptest.NewRecorder()
	jsonOut(w, 200, map[string]any{"a": []int(nil), "b": map[string]any{"c": []string(nil)}, "d": []int{1}})
	if got := strings.TrimSpace(w.Body.String()); got != `{"a":[],"b":{"c":[]},"d":[1]}` {
		t.Error(got)
	}
	w = httptest.NewRecorder()
	jsonOut(w, 200, []int(nil))
	if got := strings.TrimSpace(w.Body.String()); got != "[]" {
		t.Error(got)
	}
	ts, c, _ := setup(t)
	defer ts.Close()
	postJSON(c, ts.URL+"/api/login", map[string]string{"user": "admin", "pass": "correct horse"})
	r, err := c.Get(ts.URL + "/api/overview")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var ov map[string]any
	json.NewDecoder(r.Body).Decode(&ov)
	for _, k := range []string{"exits", "forwards", "events", "cpu_hour", "rtt_hour"} {
		if _, ok := ov[k].([]any); !ok {
			t.Errorf("overview: %s is %v, not a list", k, ov[k])
		}
	}
}

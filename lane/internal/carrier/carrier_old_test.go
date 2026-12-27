package carrier

import (
	"encoding/json"
	"testing"

	"lane/internal/config"
)

// Configs and invites made before the package was renamed keep working.
func TestOldNamesAreRead(t *testing.T) {
	var e config.Exit
	if err := json.Unmarshal([]byte(`{"name":"a","host":"h","carriers":[{"name":"x","proto":"rakhsh","wire":"udp"}],"identity":{"rakhsh_pin":"abc"}}`), &e); err != nil {
		t.Fatal(err)
	}
	if e.ID.CertPin != "abc" || proto(e.Carriers[0]) != "fastlane" {
		t.Fatalf("got pin %q, proto %q", e.ID.CertPin, proto(e.Carriers[0]))
	}
}

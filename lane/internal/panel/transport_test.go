package panel

import (
	"testing"

	"lane/internal/carrier"
	"lane/internal/config"
)

// The page offers what both servers know: nothing for an exit that is older.
func TestVias(t *testing.T) {
	tp, _ := carrier.Template("xray")
	if l := vias(tp, nil); l != nil {
		t.Error(l)
	}
	l := vias(tp, []string{"kcp", "ws", "from the future"})
	if len(l) != 3 || l[0].Name != "" || !l[0].NeedsSNI || l[1].Name != "kcp" || !l[1].UDP || l[1].NeedsSNI || !l[2].CDN || !l[2].NeedsSNI {
		t.Error(l)
	}
	if l := vias(config.Template{Proto: "ssh"}, []string{"ws"}); l != nil {
		t.Error(l)
	}
}

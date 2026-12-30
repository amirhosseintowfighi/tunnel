package backup

import (
	"testing"
)

// The header of a backup must not make the server use all its memory.
func TestHeaderLimits(t *testing.T) {
	for _, h := range []string{`"n":1048576,"r":32,"p":1`, `"n":262144,"r":8,"p":1`, `"n":32768,"r":8,"p":9`} {
		if _, err := Decrypt([]byte(`{"fastlane_backup_enc":1,"kdf":"scrypt",`+h+`,"salt":"AAAA","nonce":"AAAAAAAAAAAAAAAA","data":"AAAA"}`), "x"); err == nil || err.Error() != "bad backup header" {
			t.Errorf("%s: %v", h, err)
		}
	}
}

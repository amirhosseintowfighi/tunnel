package sshcarrier

import (
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestKeyGen(t *testing.T) {
	hk, pin, err := GenHostKey()
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.ParsePrivateKey([]byte(hk))
	if err != nil {
		t.Fatalf("host key not parseable: %v", err)
	}
	if pinOf(signer.PublicKey()) != pin {
		t.Error("host key pin does not match its public key")
	}
	ck, auth, err := GenClientKey()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ssh.ParsePrivateKey([]byte(ck)); err != nil {
		t.Fatalf("client key not parseable: %v", err)
	}
	if !strings.HasPrefix(auth, "ssh-ed25519 ") {
		t.Errorf("authorized line wrong: %q", auth)
	}
	if _, _, _, _, err := ssh.ParseAuthorizedKey([]byte(auth)); err != nil {
		t.Errorf("authorized line not parseable: %v", err)
	}
}

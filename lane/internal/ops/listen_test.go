package ops

import (
	"context"
	"net"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestListenWaitsAndNamesTheUser(t *testing.T) {
	old, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := old.Addr().String()
	time.AfterFunc(300*time.Millisecond, func() { old.Close() })
	l, err := ListenTCP(context.Background(), addr)
	if err != nil {
		t.Fatalf("the port became free, but: %v", err)
	}
	defer l.Close()
	defer func(d time.Duration) { listenWait = d }(listenWait)
	listenWait = 0
	_, err = ListenTCP(context.Background(), addr)
	if err == nil {
		t.Fatal("two listeners on one port")
	}
	if _, e := exec.LookPath("ss"); e == nil && !strings.Contains(err.Error(), "process ") {
		t.Errorf("the user of the port is not named: %v", err)
	}
}

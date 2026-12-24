package ops

import "testing"

func TestTCPBuffer(t *testing.T) {
	for mem, want := range map[int]int{0: 16 << 20, 512 << 20: 16 << 20, 1 << 30: 32 << 20, 64 << 30: 64 << 20} {
		if got := tcpBuffer(mem); got != want {
			t.Errorf("%d MB of memory: %d MB, want %d MB", mem>>20, got>>20, want>>20)
		}
	}
	if got := tcpPages(1<<30, 4096); got != [3]int{32768, 43690, 65536} {
		t.Error("tcp_mem for 1 GB:", got)
	}
	for mem, want := range map[int]int{0: 128 << 20, 1 << 30: (1 << 30) / 6, 64 << 30: 1 << 30} {
		if got := memoryLimit(mem); got != want {
			t.Errorf("memory limit with %d MB: %d, want %d", mem>>20, got, want)
		}
	}
	if memTotal() < 1<<26 {
		t.Error("memory not read")
	}
}

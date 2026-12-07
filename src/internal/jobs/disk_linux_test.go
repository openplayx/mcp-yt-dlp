package jobs

import (
	"syscall"
	"testing"
)

func TestAvailableBytesUsesFragmentSize(t *testing.T) {
	st := syscall.Statfs_t{Bavail: 1000, Bsize: 1 << 20, Frsize: 4096}
	if n := availableBytes(&st); n != 4096000 {
		t.Fatal(n)
	}
	st.Frsize = 0
	if n := availableBytes(&st); n != 1000<<20 {
		t.Fatal(n)
	}
}

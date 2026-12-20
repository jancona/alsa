package alsa

import (
	"errors"
	"math"
	"syscall"
	"testing"
)

// A failed ioctl wraps its errno, so callers can tell, for example, an
// underrun (EPIPE) from other errors with errors.Is.
func TestIoctlWrapsErrno(t *testing.T) {
	var x int32
	err := ioctl(math.MaxInt32, ioctl_encode_ptr(cmdRead, &x, 0), &x)
	if !errors.Is(err, syscall.EBADF) {
		t.Fatalf("ioctl on a bad descriptor: %v, want it to wrap EBADF", err)
	}
}

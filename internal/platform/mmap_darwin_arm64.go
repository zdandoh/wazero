package platform

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

func mmapCodeSegment(size int) ([]byte, error) {
	b, err := unix.Mmap(
		-1,
		0,
		size,
		unix.PROT_READ|unix.PROT_WRITE,
		unix.MAP_ANON|unix.MAP_PRIVATE|unix.MAP_JIT,
	)
	if errors.Is(err, unix.EINVAL) || errors.Is(err, unix.EPERM) {
		err = fmt.Errorf("mmap with hardened runtime required MAP_JIT failed: %w", err)
	}
	return b, err
}

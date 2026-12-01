//go:build unix

package library

import (
	"os"
	"syscall"
)

// sameDevice reports whether both paths resolve to the same device.
func sameDevice(a, b string) (bool, error) {
	ia, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	ib, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	sa, ok := ia.Sys().(*syscall.Stat_t)
	if !ok {
		return true, nil
	}
	sb, ok := ib.Sys().(*syscall.Stat_t)
	if !ok {
		return true, nil
	}
	return sa.Dev == sb.Dev, nil
}

//go:build !linux

package library

import "os"

func openMount(string) (*os.File, mountIdentity, error) {
	return nil, mountIdentity{}, ErrMountUnavailable
}
func inspectMount(string) (mountIdentity, error) { return mountIdentity{}, ErrMountUnavailable }

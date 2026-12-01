//go:build !unix

package library

// sameDevice cannot be determined portably here; atomic rename is still
// attempted at publication time.
func sameDevice(a, b string) (bool, error) { return true, nil }

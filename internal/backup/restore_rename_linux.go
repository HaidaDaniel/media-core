package backup

import "golang.org/x/sys/unix"

// A check followed by ordinary rename could replace a concurrent empty target.
func publishPair(stage, target string) error {
	return unix.Renameat2(unix.AT_FDCWD, stage, unix.AT_FDCWD, target, unix.RENAME_NOREPLACE)
}

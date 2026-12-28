package library

import (
	"os"

	"golang.org/x/sys/unix"
)

// O_PATH pins the directory and mount. NO_SYMLINKS covers every ancestor.
// A bind mount of the same directory has the same device and inode but a
// different mount ID. Unsupported kernels must fail closed in guarded mode.
func openMount(path string) (*os.File, mountIdentity, error) {
	fd, err := unix.Openat2(unix.AT_FDCWD, path, &unix.OpenHow{
		Flags:   unix.O_PATH | unix.O_DIRECTORY | unix.O_CLOEXEC,
		Resolve: unix.RESOLVE_NO_SYMLINKS,
	})
	if err != nil {
		return nil, mountIdentity{}, err
	}
	var st unix.Statx_t
	const mask = unix.STATX_INO | unix.STATX_MNT_ID
	if err := unix.Statx(fd, "", unix.AT_EMPTY_PATH, mask, &st); err != nil || st.Mask&mask != mask {
		unix.Close(fd)
		return nil, mountIdentity{}, ErrMountUnavailable
	}
	return os.NewFile(uintptr(fd), path), mountIdentity{unix.Mkdev(st.Dev_major, st.Dev_minor), st.Ino, st.Mnt_id}, nil
}

func inspectMount(path string) (mountIdentity, error) {
	dir, id, err := openMount(path)
	if err == nil {
		dir.Close()
	}
	return id, err
}

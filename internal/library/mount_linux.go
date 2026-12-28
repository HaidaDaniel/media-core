package library

import (
	"io"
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
	dir := os.NewFile(uintptr(fd), path)
	marker, err := readMountMarker(fd)
	if err != nil {
		dir.Close()
		return nil, mountIdentity{}, err
	}
	return dir, mountIdentity{device: unix.Mkdev(st.Dev_major, st.Dev_minor), inode: st.Ino, mountID: st.Mnt_id, marker: marker}, nil
}

func inspectMount(path string) (mountIdentity, error) {
	dir, id, err := openMount(path)
	if err == nil {
		dir.Close()
	}
	return id, err
}

// Device and inode numbers can both be reused between invocations.
// Require an independently provisioned, regular, bounded file under the
// opened root. A link or nested mount cannot supply another root's ID.
func readMountMarker(dir int) (string, error) {
	const name = ".media-core-root"
	fd, err := unix.Openat2(dir, name, &unix.OpenHow{
		Flags:   unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NONBLOCK,
		Resolve: unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV,
	})
	if err != nil {
		return "", err
	}
	file := os.NewFile(uintptr(fd), name)
	defer file.Close()
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Nlink != 1 || st.Size != 65 {
		return "", ErrMountUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(file, 66))
	if err != nil || len(data) != 65 || data[64] != '\n' || !validSHA(string(data[:64])) {
		return "", ErrMountUnavailable
	}
	return string(data[:64]), nil
}

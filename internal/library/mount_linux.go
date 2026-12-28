package library

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// RestrictSUIDSGID on systemd 255 can reject openat2 with ENOSYS.
// Resolve exactly one name per pinned parent. O_DIRECTORY also rejects
// a symlink descriptor that O_PATH|O_NOFOLLOW alone would accept.
func openMountDir(path string) (int, error) {
	if !filepath.IsAbs(path) || path == "/" || filepath.Clean(path) != path {
		return -1, ErrMountUnavailable
	}
	const flags = unix.O_PATH | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	dir, err := unix.Open("/", flags, 0)
	if err != nil {
		return -1, err
	}
	for name := range strings.SplitSeq(path[1:], "/") {
		child, err := unix.Openat(dir, name, flags, 0)
		unix.Close(dir)
		if err != nil {
			return -1, err
		}
		dir = child
	}
	return dir, nil
}

func openMount(path string) (*os.File, mountIdentity, error) {
	fd, err := openMountDir(path)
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
	marker, err := readMountMarker(fd, st.Mnt_id)
	if err != nil {
		dir.Close()
		return nil, mountIdentity{}, err
	}
	return dir, mountIdentity{device: unix.Mkdev(st.Dev_major, st.Dev_minor), inode: st.Ino, mountID: st.Mnt_id, marker: marker}, nil
}

func inspectMount(path string) (mountIdentity, error) {
	dir, id, err := openMount(path)
	if dir != nil {
		dir.Close()
	}
	return id, err
}

// Pin metadata first. A bind mount can share device and inode numbers
// with the expected file, so require its mount ID before opening for I/O.
func readMountMarker(dir int, mountID uint64) (string, error) {
	fd, err := unix.Openat(dir, ".media-core-root", unix.O_PATH|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", err
	}
	defer unix.Close(fd)
	var st unix.Statx_t
	const mask = unix.STATX_MNT_ID | unix.STATX_TYPE | unix.STATX_NLINK | unix.STATX_SIZE
	if unix.Statx(fd, "", unix.AT_EMPTY_PATH, mask, &st) != nil || st.Mask&mask != mask ||
		st.Mnt_id != mountID || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Nlink != 1 || st.Size != 65 {
		return "", ErrMountUnavailable
	}
	// Reopen the validated object through the same procfs required by Mount.
	// Replacing the directory entry cannot redirect this read.
	file, err := os.Open(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 66))
	if err != nil || len(data) != 65 || data[64] != '\n' || !validSHA(string(data[:64])) {
		return "", ErrMountUnavailable
	}
	return string(data[:64]), nil
}

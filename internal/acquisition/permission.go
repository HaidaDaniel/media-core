package acquisition

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/library"
)

// ErrTextPermission is deliberately identical for missing, invalid and revoked
// admissions. No operator file names or contents are part of the wire error.
var ErrTextPermission = fmt.Errorf("%w: Narou text permission is unavailable for this source", library.ErrNotReady)

// ErrDownloaderUnavailable keeps missing adapter configuration distinct from
// a publication or version which is still in progress.
var ErrDownloaderUnavailable = fmt.Errorf("%w: narou downloader is not configured", library.ErrNotReady)

const maxGrantBytes = 64 << 10

var narouGrant = regexp.MustCompile(`^narou text n[a-z0-9]{3,20}$`)

// AllowsText consults operator state on each use. The entire file must be
// valid. A later malformed line cannot accidentally leave a prefix enabled.
// Operators replace the file atomically in a dedicated private directory.
func (d *NarouDownloader) AllowsText(provider, sourceID string) bool {
	if d == nil || provider != "narou" || !filepath.IsAbs(d.TextGrants) || filepath.Clean(d.TextGrants) != d.TextGrants {
		return false
	}
	path, err := filepath.EvalSymlinks(d.TextGrants)
	if err != nil || path != d.TextGrants {
		return false
	}
	before, err := os.Lstat(path)
	if err != nil || !privateGrant(before) {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !privateGrant(info) || !os.SameFile(before, info) {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(f, maxGrantBytes+1))
	if err != nil || int64(len(data)) != info.Size() {
		return false
	}
	allow := false
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		if !narouGrant.MatchString(line) {
			return false
		}
		if line == "narou text "+sourceID {
			allow = true
		}
	}
	after, err := os.Lstat(path)
	return allow && err == nil && privateGrant(after) && os.SameFile(info, after) && info.Size() == after.Size() && info.ModTime().Equal(after.ModTime())
}

func privateGrant(info os.FileInfo) bool {
	return info.Mode().IsRegular() && (info.Mode().Perm() == 0o400 || info.Mode().Perm() == 0o600) && info.Size() > 0 && info.Size() <= maxGrantBytes
}

// Episode URLs are derived from the admitted identity. Producer metadata may
// contain an obsolete URL and must never be used to select a different book.
func narouEpisodeURL(sourceID string) string {
	return "https://ncode.syosetu.com/" + sourceID + "/1/"
}

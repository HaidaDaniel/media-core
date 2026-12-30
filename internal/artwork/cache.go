package artwork

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/HaidaDaniel/media-core/internal/store"
	"golang.org/x/sys/unix"
)

// Cache bounds. A NAS with a small disk can still hold hundreds of covers;
// older files are evicted only when they are not referenced by a saved row.
const (
	DefaultMaxCacheBytes int64 = 64 << 20
	DefaultMaxImageBytes int64 = 2 << 20
	MaxImageDimension          = 3000
	CacheDirName               = "artwork-cache"
	cacheImageExt              = "img"
)

var (
	ErrCacheRef    = errors.New("artwork: invalid cache reference")
	ErrCacheSize   = errors.New("artwork: image exceeds size limit")
	ErrCacheFormat = errors.New("artwork: unsupported image format")
	ErrCacheFull   = errors.New("artwork: cache is full; remove a selection or clear the cache before adding another cover")
)

var cacheRefPattern = regexp.MustCompile(`^[a-f0-9]{64}\.img$`)

// Cache stores validated image bytes in the state directory. It is a cache,
// not user data: deleting it never removes a selection from SQLite.
type Cache struct {
	mu       sync.Mutex
	dir      string
	maxBytes int64
	maxImage int64
}

// ValidCacheRef reports whether ref is a safe content-addressed cache name.
func ValidCacheRef(ref string) bool { return cacheRefPattern.MatchString(ref) }

func NewCache(stateDir string, maxBytes, maxImage int64) (*Cache, error) {
	if strings.TrimSpace(stateDir) == "" {
		return nil, fmt.Errorf("artwork: state dir is required")
	}
	if maxBytes <= 0 || maxImage <= 0 || maxImage > maxBytes {
		return nil, fmt.Errorf("artwork: invalid cache limits")
	}
	return &Cache{dir: filepath.Join(stateDir, CacheDirName), maxBytes: maxBytes, maxImage: maxImage}, nil
}

// Ref is a stable, opaque name derived from the provider's source URL plus
// the provider namespace. It contains no user input path components.
func Ref(provider, sourceURL string) string {
	sum := sha256.Sum256([]byte(provider + "\x00" + sourceURL))
	return hex.EncodeToString(sum[:]) + "." + cacheImageExt
}

func (c *Cache) path(ref string) (string, error) {
	if !cacheRefPattern.MatchString(ref) {
		return "", ErrCacheRef
	}
	return filepath.Join(c.dir, ref), nil
}

// validateImage checks the declared MIME and image header before any bytes are
// written. It decodes only the header (no full image processing) and refuses
// dimensions that could be used as a decompression bomb.
func (c *Cache) validateImage(data []byte, mime string) (string, error) {
	if int64(len(data)) == 0 || int64(len(data)) > c.maxImage {
		return "", ErrCacheSize
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrCacheFormat, err)
	}
	if format != "jpeg" && format != "png" && format != "gif" {
		return "", fmt.Errorf("%w: %s", ErrCacheFormat, format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxImageDimension || cfg.Height > MaxImageDimension {
		return "", ErrCacheSize
	}
	if int64(cfg.Width)*int64(cfg.Height) > 9_000_000 {
		return "", ErrCacheSize
	}
	expected := map[string]string{"jpeg": "image/jpeg", "png": "image/png", "gif": "image/gif"}[format]
	if mime != "" && !strings.Contains(strings.ToLower(mime), expected) {
		return "", fmt.Errorf("%w: %s is not %s", ErrCacheFormat, mime, expected)
	}
	return expected, nil
}

// Put atomically stores a validated image. Unreferenced files are evicted
// first; a selection that would push the total beyond the hard cap is
// rejected instead of deleting another user-selected cover.
func (c *Cache) Put(ref string, data []byte, mime string, protected map[string]bool) (int64, error) {
	path, err := c.path(ref)
	if err != nil {
		return 0, err
	}
	if _, err := c.validateImage(data, mime); err != nil {
		return 0, err
	}
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return 0, fmt.Errorf("artwork: create cache dir: %w", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.makeRoomLocked(ref, int64(len(data)), protected); err != nil {
		return 0, err
	}
	tmp, err := os.CreateTemp(c.dir, ".tmp-*")
	if err != nil {
		return 0, fmt.Errorf("artwork: create temp image: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return 0, err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return 0, fmt.Errorf("artwork: write image: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return 0, fmt.Errorf("artwork: publish image: %w", err)
	}
	return int64(len(data)), nil
}

// Open returns the cached bytes for a stored reference.
func (c *Cache) Open(ref string) ([]byte, string, error) {
	path, err := c.path(ref)
	if err != nil {
		return nil, "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", os.ErrNotExist
		}
		return nil, "", fmt.Errorf("artwork: read cached image: %w", err)
	}
	mime, err := c.validateImage(data, "")
	if err != nil {
		return nil, "", err
	}
	return data, mime, nil
}

type cacheEntry struct {
	name string
	info os.FileInfo
}

// makeRoomLocked removes the oldest unreferenced files until the target ref
// plus every protected selection fits. Protected files are counted in the
// total, so the cap is a real limit rather than a budget for new files only.
func (c *Cache) makeRoomLocked(target string, targetSize int64, protected map[string]bool) error {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return fmt.Errorf("artwork: list cache: %w", err)
	}
	list := make([]cacheEntry, 0, len(entries))
	var total int64
	for _, e := range entries {
		if e.IsDir() || !cacheRefPattern.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		if protected[e.Name()] || e.Name() == target {
			continue
		}
		list = append(list, cacheEntry{name: e.Name(), info: info})
	}
	if info, err := os.Stat(filepath.Join(c.dir, target)); err == nil {
		total -= info.Size()
	} else if !os.IsNotExist(err) {
		return err
	}
	if total+targetSize <= c.maxBytes {
		return nil
	}
	sort.Slice(list, func(i, j int) bool { return list[i].info.ModTime().Before(list[j].info.ModTime()) })
	for _, e := range list {
		if total+targetSize <= c.maxBytes {
			break
		}
		if err := os.Remove(filepath.Join(c.dir, e.name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("artwork: evict cache file: %w", err)
		}
		total -= e.info.Size()
	}
	if total+targetSize > c.maxBytes {
		return ErrCacheFull
	}
	return nil
}

// Clear deletes every cached image. Selection rows and provenance in SQLite
// remain intact; a later explicit selection rebuilds the cache.
func (c *Cache) Clear() (int, int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entries, err := os.ReadDir(c.dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("artwork: list cache for clear: %w", err)
	}
	count, bytes := 0, int64(0)
	for _, e := range entries {
		if e.IsDir() || !cacheRefPattern.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return count, bytes, err
		}
		if err := os.Remove(filepath.Join(c.dir, e.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return count, bytes, fmt.Errorf("artwork: remove cache file: %w", err)
		}
		count++
		bytes += info.Size()
	}
	return count, bytes, nil
}

// Stats reports current cache usage, ignoring temporary files.
func (c *Cache) Stats() (int, int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entries, err := os.ReadDir(c.dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	count, bytes := 0, int64(0)
	for _, e := range entries {
		if e.IsDir() || !cacheRefPattern.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return count, bytes, err
		}
		count++
		bytes += info.Size()
	}
	return count, bytes, nil
}

// Bounds exposes the configured limits for operator diagnostics.
func (c *Cache) Bounds() (int64, int64) { return c.maxBytes, c.maxImage }

// LockSelections serializes the protected-reference snapshot, possible
// eviction, and selection commit across HTTP and MCP processes. Lock the
// existing state directory, not the independently replaceable image.
func (c *Cache) LockSelections() (func(), error) {
	fd, err := unix.Open(filepath.Dir(c.dir), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		unix.Close(fd)
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, store.ErrLocked
		}
		return nil, err
	}
	return func() { unix.Close(fd) }, nil
}

// VerifySelection is called under the selection lock. It performs no
// eviction, repair, download or metadata refresh.
func (c *Cache) VerifySelection(r store.ArtworkRecord) bool {
	if !ValidCacheRef(r.LocalRef) || r.ByteSize <= 0 || r.ByteSize > c.maxImage {
		return false
	}
	_, used, err := c.Stats()
	if err != nil || used > c.maxBytes {
		return false
	}
	dir, err := unix.Open(c.dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return false
	}
	defer unix.Close(dir)
	fd, err := unix.Openat(dir, r.LocalRef, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return false
	}
	f := os.NewFile(uintptr(fd), "cover")
	defer f.Close()
	stat, err := f.Stat()
	if err != nil || !stat.Mode().IsRegular() || stat.Size() != r.ByteSize {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(f, r.ByteSize+1))
	if err != nil || int64(len(data)) != r.ByteSize || Ref(r.Provider, fmt.Sprintf("%s#%x", r.SourceURL, sha256.Sum256(data))) != r.LocalRef {
		return false
	}
	format, err := c.validateImage(data, r.MIMEType)
	if err != nil || format != strings.ToLower(strings.TrimSpace(strings.SplitN(r.MIMEType, ";", 2)[0])) {
		return false
	}
	_, _, err = image.Decode(bytes.NewReader(data))
	return err == nil
}

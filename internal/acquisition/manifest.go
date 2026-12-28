package acquisition

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// CompletionManifest is the downloader protocol v1 completion document.
type CompletionManifest struct {
	Version          int               `json:"version"`
	RequestSHA256    string            `json:"request_sha256"`
	Status           string            `json:"status"`
	Source           SourceRef         `json:"source"`
	OutputDir        string            `json:"output_dir"`
	ExpectedChapters []int             `json:"expected_chapters"`
	Chapters         []ManifestChapter `json:"chapters"`
	Diagnostics      []string          `json:"diagnostics"`
}

// SourceRef is the canonical producer identity in a manifest.
type SourceRef struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
	URL      string `json:"url"`
}

// ManifestChapter is one validated chapter file record.
type ManifestChapter struct {
	Number   int    `json:"number"`
	Filename string `json:"filename"`
	SHA256   string `json:"sha256"`
}

// CompletionError reports a rejected manifest without leaking file content.
type CompletionError struct {
	Reason string
}

func (e *CompletionError) Error() string { return "acquisition: completion manifest: " + e.Reason }

// DownloadedChapter is one verified chapter byte slice ready for publication.
type DownloadedChapter struct {
	Number   int
	Filename string
	SHA256   string
	Text     []byte
}

// ValidateCompletion verifies the manifest identity, expected chapter set and
// every chapter file, returning bytes only after all checks pass.
func ValidateCompletion(manifest CompletionManifest, expectedHash, provider, sourceID, outputDir string, expectedNumbers []int) ([]DownloadedChapter, error) {
	canonical, err := filepath.Abs(outputDir)
	if err != nil {
		return nil, err
	}
	return validateCompletion(manifest, expectedHash, provider, sourceID, outputDir, canonical, expectedNumbers)
}

func validateCompletion(manifest CompletionManifest, expectedHash, provider, sourceID, outputDir, canonical string, expectedNumbers []int) ([]DownloadedChapter, error) {
	if manifest.Version != 1 {
		return nil, &CompletionError{Reason: "unsupported manifest version"}
	}
	if manifest.RequestSHA256 != expectedHash {
		return nil, &CompletionError{Reason: "request_sha256 does not match"}
	}
	if manifest.Status != "complete" {
		return nil, &CompletionError{Reason: "status is " + manifest.Status}
	}
	if manifest.Source.Provider != provider || manifest.Source.ID != sourceID {
		return nil, &CompletionError{Reason: "source identity does not match the job"}
	}
	absOut, err := filepath.Abs(outputDir)
	if err != nil {
		return nil, err
	}
	if manifest.OutputDir != absOut {
		return nil, &CompletionError{Reason: "output_dir does not match the acquisition staging directory"}
	}
	outInfo, err := os.Lstat(absOut)
	if err != nil || outInfo.Mode()&os.ModeSymlink != 0 || !outInfo.IsDir() {
		return nil, &CompletionError{Reason: "output_dir is not a real directory"}
	}
	resolvedOut, err := filepath.EvalSymlinks(absOut)
	if err != nil || resolvedOut != canonical {
		return nil, &CompletionError{Reason: "output_dir follows a symlink"}
	}
	want := map[int]bool{}
	for _, n := range expectedNumbers {
		if n < 1 {
			return nil, &CompletionError{Reason: "invalid expected chapter number"}
		}
		want[n] = true
	}
	got := map[int]ManifestChapter{}
	for _, chapter := range manifest.Chapters {
		if !want[chapter.Number] {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d was not requested", chapter.Number)}
		}
		if got[chapter.Number].Number != 0 {
			return nil, &CompletionError{Reason: fmt.Sprintf("duplicate chapter %d", chapter.Number)}
		}
		if chapter.Filename != canonicalFilename(chapter.Number) {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d filename is not canonical", chapter.Number)}
		}
		got[chapter.Number] = chapter
	}
	if len(got) != len(want) {
		return nil, &CompletionError{Reason: "manifest chapter set differs from the requested set"}
	}
	out := make([]DownloadedChapter, 0, len(got))
	for number := range want {
		chapter := got[number]
		path := filepath.Join(absOut, chapter.Filename)
		rel, err := filepath.Rel(absOut, path)
		if err != nil || rel == ".." || len(rel) > 0 && rel[0] == '.' {
			return nil, &CompletionError{Reason: "chapter path escapes the output directory"}
		}
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d is missing", number)}
		}
		if filepath.Dir(resolved) != resolvedOut {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d escapes the output directory", number)}
		}
		info, err := os.Lstat(path)
		if err != nil {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d is missing", number)}
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d is not a regular file", number)}
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d cannot be read", number)}
		}
		sum := sha256.Sum256(data)
		hash := hex.EncodeToString(sum[:])
		if hash != chapter.SHA256 {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d SHA-256 mismatch", number)}
		}
		out = append(out, DownloadedChapter{Number: number, Filename: chapter.Filename, SHA256: hash, Text: data})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}

func canonicalFilename(number int) string {
	return fmt.Sprintf("%04d.txt", number)
}

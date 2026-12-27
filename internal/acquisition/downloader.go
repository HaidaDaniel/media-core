package acquisition

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// DownloadRequest is the fixed typed request sent to the Narou protocol.
type DownloadRequest struct {
	Provider         string
	SourceID         string
	SourceURL        string
	Title            string
	ExpectedChapters []int
	OutputDir        string
}

func (r DownloadRequest) object() map[string]any {
	return map[string]any{
		"version":           1,
		"operation":         "narou-episode-download",
		"source":            map[string]any{"provider": r.Provider, "id": r.SourceID, "url": r.SourceURL},
		"title":             r.Title,
		"expected_chapters": r.ExpectedChapters,
		"output_dir":        r.OutputDir,
		"output_format":     "flat-utf8-txt-v1",
		"mode":              "all",
		"max_attempts":      3,
	}
}

// RequestSHA256 returns the protocol request hash.
func (r DownloadRequest) RequestSHA256() (string, error) {
	return requestHash(r.object())
}

// Downloader is the typed adapter seam. Tests inject a deterministic fake.
type Downloader interface {
	AllowsText(provider, sourceID string) bool
	Download(ctx context.Context, req DownloadRequest, stage string) (CompletionManifest, error)
}

// NarouDownloader invokes the maintained local downloader with a fixed node
// executable, one script and one fixed subcommand. No request value reaches
// the executable, argv or environment paths except the two protocol files.
type NarouDownloader struct {
	TextGrants string
	NodeBin    string
	Script     string
	Timeout    time.Duration
}

// NewNarouDownloader builds the fixed local adapter.
func NewNarouDownloader(nodeBin, script string, timeout time.Duration) *NarouDownloader {
	if timeout <= 0 {
		timeout = 30 * time.Minute
	}
	if nodeBin == "" {
		nodeBin = "node"
	}
	return &NarouDownloader{NodeBin: nodeBin, Script: script, Timeout: timeout}
}

// Download writes the request, runs the protocol command and reads the
// completion manifest. Manifest chapter bytes are validated by the engine.
func (d *NarouDownloader) Download(ctx context.Context, req DownloadRequest, stage string) (CompletionManifest, error) {
	if !d.AllowsText(req.Provider, req.SourceID) || req.SourceURL != narouEpisodeURL(req.SourceID) {
		return CompletionManifest{}, ErrTextPermission
	}
	if strings.TrimSpace(d.Script) == "" {
		return CompletionManifest{}, fmt.Errorf("acquisition: narou downloader is not configured")
	}
	if req.OutputDir == "" || !filepath.IsAbs(req.OutputDir) {
		return CompletionManifest{}, fmt.Errorf("acquisition: output dir must be absolute")
	}
	object := req.object()
	hash, err := requestHash(object)
	if err != nil {
		return CompletionManifest{}, err
	}
	object["request_sha256"] = hash
	requestPath := filepath.Join(stage, "request.json")
	completionPath := filepath.Join(stage, "completion.json")
	raw, err := json.MarshalIndent(object, "", "  ")
	if err != nil {
		return CompletionManifest{}, err
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(requestPath, raw, 0o600); err != nil {
		return CompletionManifest{}, fmt.Errorf("acquisition: write request: %w", err)
	}
	if err := os.MkdirAll(req.OutputDir, 0o700); err != nil {
		return CompletionManifest{}, fmt.Errorf("acquisition: create output dir: %w", err)
	}
	runCtx, cancel := context.WithTimeout(ctx, d.Timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, d.NodeBin, d.Script, "episode")
	cmd.Dir = filepath.Dir(d.Script)
	cmd.Env = append(os.Environ(),
		"NOVEL_HARNESS_NAROU_PROTOCOL=1",
		"NOVEL_HARNESS_NAROU_REQUEST="+requestPath,
		"NOVEL_HARNESS_NAROU_COMPLETION="+completionPath,
	)
	var stderr limitedBuffer
	cmd.Stdout = &stderr
	cmd.Stderr = &stderr
	// The file may have been replaced while the request was staged.
	if !d.AllowsText(req.Provider, req.SourceID) {
		return CompletionManifest{}, ErrTextPermission
	}
	runErr := cmd.Run()
	if runErr != nil && runCtx.Err() != nil {
		return CompletionManifest{}, fmt.Errorf("acquisition: downloader timed out: %w", runCtx.Err())
	}
	manifestRaw, err := os.ReadFile(completionPath)
	if err != nil {
		return CompletionManifest{}, fmt.Errorf("acquisition: read completion manifest: %w (stderr: %s)", err, stderr.String())
	}
	var manifest CompletionManifest
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		return CompletionManifest{}, fmt.Errorf("acquisition: parse completion manifest: %w", err)
	}
	if runErr != nil && manifest.Status == "complete" {
		return CompletionManifest{}, fmt.Errorf("acquisition: downloader exited nonzero with a complete manifest")
	}
	return manifest, nil
}

// limitedBuffer bounds child diagnostics so a noisy downloader cannot grow
// the parent process without limit.
type limitedBuffer struct {
	buf bytes.Buffer
}

const maxChildOutput = 64 << 10

func (b *limitedBuffer) Write(p []byte) (int, error) {
	remaining := maxChildOutput - b.buf.Len()
	if remaining <= 0 {
		return len(p), nil
	}
	if len(p) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		return len(p), nil
	}
	_, _ = b.buf.Write(p)
	return len(p), nil
}

func (b *limitedBuffer) String() string { return b.buf.String() }

var _ io.Writer = (*limitedBuffer)(nil)

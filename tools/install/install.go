// Package install implements the `git tools` commands: install, list and
// uninstall release binaries for this project.
package install

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Default release endpoints for github.com/guionardo/git-tools.
const (
	DefaultBaseURL = "https://github.com/guionardo/git-tools/releases/download"
	DefaultAPIURL  = "https://api.github.com/repos/guionardo/git-tools/releases/latest"
)

// Tools lists every binary shipped in a release archive.
var Tools = []string{"git-url", "git-stats", "git-purge", "git-tools"}

// Options configures Install, List and Uninstall.
type Options struct {
	Dir     string
	From    string
	Version string
	DryRun  bool
	Tools   []string
	Out     io.Writer
	Client  *http.Client
	BaseURL string
	APIURL  string
	GOOS    string
	GOARCH  string
}

// Install downloads (or copies from --from) the release archive for the
// current platform, verifies its checksum and installs the selected tools.
func Install(ctx context.Context, opts Options) error {
	out := opts.Out
	if out == nil {
		out = io.Discard
	}
	goos, goarch := opts.goos(), opts.goarch()
	tools, err := selectTools(opts.Tools)
	if err != nil {
		return err
	}
	dir, err := targetDir(opts.Dir)
	if err != nil {
		return err
	}
	tag := opts.Version
	if tag == "" && !opts.DryRun {
		if tag, err = resolveTag(ctx, opts); err != nil {
			return err
		}
	}
	if opts.DryRun {
		_, _ = fmt.Fprintf(out, "Would install %s into %s\n", strings.Join(tools, ", "), dir)
		if opts.From != "" {
			_, _ = fmt.Fprintf(out, "Source: %s\n", opts.From)
		} else if tag != "" {
			asset := assetName(strings.TrimPrefix(tag, "v"), goos, goarch)
			_, _ = fmt.Fprintf(out, "Source: %s/%s/%s\n", opts.baseURL(), tag, asset)
		} else {
			_, _ = fmt.Fprintf(out, "Source: latest release from %s\n", opts.baseURL())
		}
		return nil
	}
	asset := assetName(strings.TrimPrefix(tag, "v"), goos, goarch)

	archive, checksums, cleanup, err := fetch(ctx, opts, tag, asset)
	if err != nil {
		return err
	}
	defer cleanup()
	if len(checksums) > 0 {
		if err := verifyChecksum(archive, asset, checksums); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create install directory %s: %w", dir, err)
	}
	installed, err := extract(archive, goos, tools, dir)
	if err != nil {
		return err
	}
	if len(installed) != len(tools) {
		missing := difference(tools, installed, goos)
		return fmt.Errorf("archive %s is missing %s", asset, strings.Join(missing, ", "))
	}

	_, _ = fmt.Fprintf(out, "Installed %s into %s\n", strings.Join(tools, ", "), dir)
	if !pathHas(dir) {
		_, _ = fmt.Fprint(out, pathHint(dir, goos))
	}
	return nil
}

// List prints every tool, whether it is installed and its reported version.
func List(ctx context.Context, opts Options) error {
	out := opts.Out
	if out == nil {
		out = io.Discard
	}
	dir, err := targetDir(opts.Dir)
	if err != nil {
		return err
	}
	for _, tool := range Tools {
		path := filepath.Join(dir, exeName(tool, runtime.GOOS))
		info, statErr := os.Stat(path)
		if statErr != nil {
			_, _ = fmt.Fprintf(out, "%-10s missing\n", tool)
			continue
		}
		version := "installed"
		cmdCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		if output, runErr := exec.CommandContext(cmdCtx, path, "--version").Output(); runErr == nil {
			if reported := strings.TrimSpace(string(output)); reported != "" {
				version = reported
			}
		}
		cancel()
		_, _ = fmt.Fprintf(out, "%-10s %s (%s)\n", tool, version, info.ModTime().Format("2006-01-02"))
	}
	return nil
}

// Uninstall removes the selected tools from the install directory.
func Uninstall(_ context.Context, opts Options) error {
	out := opts.Out
	if out == nil {
		out = io.Discard
	}
	tools, err := selectTools(opts.Tools)
	if err != nil {
		return err
	}
	dir, err := targetDir(opts.Dir)
	if err != nil {
		return err
	}
	for _, tool := range tools {
		path := filepath.Join(dir, exeName(tool, runtime.GOOS))
		if opts.DryRun {
			_, _ = fmt.Fprintf(out, "Would remove %s\n", path)
			continue
		}
		removeErr := os.Remove(path)
		switch {
		case removeErr == nil:
			_, _ = fmt.Fprintf(out, "Removed %s\n", path)
		case os.IsNotExist(removeErr):
			_, _ = fmt.Fprintf(out, "%s is not installed\n", tool)
		default:
			return fmt.Errorf("remove %s: %w", path, removeErr)
		}
	}
	return nil
}

func (o Options) goos() string {
	if o.GOOS != "" {
		return o.GOOS
	}
	return runtime.GOOS
}

func (o Options) goarch() string {
	if o.GOARCH != "" {
		return o.GOARCH
	}
	return runtime.GOARCH
}

func (o Options) baseURL() string {
	if o.BaseURL != "" {
		return strings.TrimSuffix(o.BaseURL, "/")
	}
	return DefaultBaseURL
}

func (o Options) apiURL() string {
	if o.APIURL != "" {
		return o.APIURL
	}
	return DefaultAPIURL
}

func (o Options) client() *http.Client {
	if o.Client != nil {
		return o.Client
	}
	return http.DefaultClient
}

func assetName(version, goos, goarch string) string {
	extension := "tar.gz"
	if goos == "windows" {
		extension = "zip"
	}
	return fmt.Sprintf("git-tools_%s_%s_%s.%s", version, goos, goarch, extension)
}

func resolveTag(ctx context.Context, opts Options) (string, error) {
	if opts.Version != "" {
		return opts.Version, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, opts.apiURL(), nil)
	if err != nil {
		return "", fmt.Errorf("build latest release request: %w", err)
	}
	resp, err := opts.client().Do(req)
	if err != nil {
		return "", fmt.Errorf("resolve latest release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("resolve latest release: %s", resp.Status)
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("decode latest release: %w", err)
	}
	if release.TagName == "" {
		return "", errors.New("latest release response has no tag_name")
	}
	return release.TagName, nil
}

func fetch(ctx context.Context, opts Options, tag, asset string) (archive string, checksums []byte, cleanup func(), err error) {
	noop := func() {}
	if opts.From != "" {
		return fetchLocal(opts.From, asset)
	}

	tmpDir, err := os.MkdirTemp("", "git-tools-install-*")
	if err != nil {
		return "", nil, noop, fmt.Errorf("create temp directory: %w", err)
	}
	cleanup = func() { _ = os.RemoveAll(tmpDir) }
	archive = filepath.Join(tmpDir, asset)
	if err := download(ctx, opts.client(), opts.baseURL()+"/"+tag+"/"+asset, archive); err != nil {
		cleanup()
		return "", nil, noop, err
	}
	checksumPath := filepath.Join(tmpDir, "checksums.txt")
	if err := download(ctx, opts.client(), opts.baseURL()+"/"+tag+"/checksums.txt", checksumPath); err != nil {
		cleanup()
		return "", nil, noop, err
	}
	checksums, err = os.ReadFile(checksumPath)
	if err != nil {
		cleanup()
		return "", nil, noop, fmt.Errorf("read checksums: %w", err)
	}
	return archive, checksums, cleanup, nil
}

func fetchLocal(from, asset string) (string, []byte, func(), error) {
	noop := func() {}
	info, err := os.Stat(from)
	if err != nil {
		return "", nil, noop, fmt.Errorf("read --from %s: %w", from, err)
	}
	if !info.IsDir() {
		checksums, _ := os.ReadFile(filepath.Join(filepath.Dir(from), "checksums.txt"))
		return from, checksums, noop, nil
	}
	archive := filepath.Join(from, asset)
	if _, err := os.Stat(archive); err != nil {
		return "", nil, noop, fmt.Errorf("archive %s not found in %s", asset, from)
	}
	checksums, _ := os.ReadFile(filepath.Join(from, "checksums.txt"))
	return archive, checksums, noop, nil
}

func download(ctx context.Context, client *http.Client, url, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request for %s: %w", url, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, resp.Status)
	}
	file, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("create %s: %w", dest, err)
	}
	if _, err := io.Copy(file, resp.Body); err != nil {
		_ = file.Close()
		return fmt.Errorf("write %s: %w", dest, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close %s: %w", dest, err)
	}
	return nil
}

func verifyChecksum(path, asset string, checksums []byte) error {
	var want string
	for line := range strings.SplitSeq(string(checksums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			want = fields[0]
			break
		}
	}
	if want == "" {
		return fmt.Errorf("checksum for %s not found", asset)
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer func() { _ = file.Close() }()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return fmt.Errorf("hash archive: %w", err)
	}
	got := hex.EncodeToString(sum.Sum(nil))
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("checksum mismatch for %s", asset)
	}
	return nil
}

func extract(archive, goos string, tools []string, dir string) ([]string, error) {
	wanted := make(map[string]bool, len(tools))
	for _, tool := range tools {
		wanted[exeName(tool, goos)] = true
	}
	var installed []string

	if strings.HasSuffix(archive, ".zip") {
		reader, err := zip.OpenReader(archive)
		if err != nil {
			return nil, fmt.Errorf("open archive: %w", err)
		}
		defer func() { _ = reader.Close() }()
		for _, entry := range reader.File {
			name := filepath.Base(entry.Name)
			if !wanted[name] {
				continue
			}
			body, err := entry.Open()
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", name, err)
			}
			err = installFile(dir, name, body)
			_ = body.Close()
			if err != nil {
				return nil, err
			}
			installed = append(installed, name)
		}
		return installed, nil
	}

	file, err := os.Open(archive)
	if err != nil {
		return nil, fmt.Errorf("open archive: %w", err)
	}
	defer func() { _ = file.Close() }()
	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("read gzip: %w", err)
	}
	defer func() { _ = gzipReader.Close() }()
	tarReader := tar.NewReader(gzipReader)
	for {
		header, err := tarReader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read tar: %w", err)
		}
		name := filepath.Base(header.Name)
		if !wanted[name] {
			continue
		}
		if err := installFile(dir, name, tarReader); err != nil {
			return nil, err
		}
		installed = append(installed, name)
	}
	return installed, nil
}

func installFile(dir, name string, body io.Reader) error {
	tmp, err := os.CreateTemp(dir, ".install-*")
	if err != nil {
		return fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	if _, err := io.Copy(tmp, body); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("write %s: %w", name, err)
	}
	if err := tmp.Chmod(0o750); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("chmod %s: %w", name, err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close %s: %w", name, err)
	}

	dest := filepath.Join(dir, name)
	_ = os.Remove(dest + ".old")
	_ = os.Rename(dest, dest+".old") // Windows cannot replace a running executable in place.
	if err := os.Rename(tmpName, dest); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("install %s: %w", dest, err)
	}
	_ = os.Remove(dest + ".old")
	return nil
}

func targetDir(override string) (string, error) {
	if override != "" {
		absolute, err := filepath.Abs(override)
		if err != nil {
			return "", fmt.Errorf("resolve install directory: %w", err)
		}
		return absolute, nil
	}
	if runtime.GOOS == "windows" {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			return "", errors.New("LOCALAPPDATA is not set; pass --dir")
		}
		return filepath.Join(base, "Programs", "git-tools", "bin"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".local", "bin"), nil
}

func pathHas(dir string) bool {
	clean := filepath.Clean(dir)
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		if entry != "" && filepath.Clean(entry) == clean {
			return true
		}
	}
	return false
}

func pathHint(dir, goos string) string {
	if goos == "windows" {
		return fmt.Sprintf("Add the directory to PATH:\n  setx PATH \"%%PATH%%;%s\"\n", dir)
	}
	return fmt.Sprintf("Add the directory to PATH:\n  export PATH=\"%s:$PATH\"\n", dir)
}

func exeName(tool, goos string) string {
	if goos == "windows" {
		return tool + ".exe"
	}
	return tool
}

func selectTools(requested []string) ([]string, error) {
	if len(requested) == 0 {
		return append([]string(nil), Tools...), nil
	}
	known := make(map[string]bool, len(Tools))
	for _, tool := range Tools {
		known[tool] = true
	}
	for _, tool := range requested {
		if !known[tool] {
			return nil, fmt.Errorf("unknown tool %q (available: %s)", tool, strings.Join(Tools, ", "))
		}
	}
	return requested, nil
}

func difference(want, have []string, goos string) []string {
	present := make(map[string]bool, len(have))
	for _, name := range have {
		present[name] = true
	}
	var missing []string
	for _, tool := range want {
		if !present[exeName(tool, goos)] {
			missing = append(missing, tool)
		}
	}
	return missing
}

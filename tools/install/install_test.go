package install

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func buildTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	tarWriter := tar.NewWriter(gzipWriter)
	for name, content := range files {
		require.NoError(t, tarWriter.WriteHeader(&tar.Header{
			Name: name,
			Mode: 0o755,
			Size: int64(len(content)),
		}))
		_, err := tarWriter.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, tarWriter.Close())
	require.NoError(t, gzipWriter.Close())
	return buffer.Bytes()
}

func buildZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		require.NoError(t, err)
		_, err = entry.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

func releaseDir(t *testing.T, tag, goos, goarch string, files map[string]string) (string, string) {
	t.Helper()
	version := strings.TrimPrefix(tag, "v")
	asset := assetName(version, goos, goarch)
	data := buildTarGz(t, files)
	if goos == "windows" {
		data = buildZip(t, files)
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, asset), data, 0o600))
	sum := sha256.Sum256(data)
	require.NoError(t, os.WriteFile(
		filepath.Join(dir, "checksums.txt"),
		[]byte(fmt.Sprintf("%x  %s\n", sum, asset)),
		0o600,
	))
	return dir, asset
}

func TestAssetName(t *testing.T) {
	require.Equal(t, "git-tools_0.0.3_linux_amd64.tar.gz", assetName("0.0.3", "linux", "amd64"))
	require.Equal(t, "git-tools_0.0.3_windows_arm64.zip", assetName("0.0.3", "windows", "arm64"))
}

func TestSelectToolsRejectsUnknown(t *testing.T) {
	_, err := selectTools([]string{"nope"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "available")
}

func TestInstallFromDirectory(t *testing.T) {
	script := "#!/bin/sh\necho 'git-url v9.9.9'\n"
	from, _ := releaseDir(t, "v9.9.9", runtime.GOOS, runtime.GOARCH, map[string]string{exeName("git-url", runtime.GOOS): script})
	target := t.TempDir()
	var out bytes.Buffer

	err := Install(context.Background(), Options{
		Dir:     target,
		From:    from,
		Version: "v9.9.9",
		Tools:   []string{"git-url"},
		Out:     &out,
	})
	require.NoError(t, err)
	require.Contains(t, out.String(), "Installed git-url")

	path := filepath.Join(target, exeName("git-url", runtime.GOOS))
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, script, string(content))
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.NotZero(t, info.Mode()&0o100)
	}
}

func TestInstallRejectsBadChecksum(t *testing.T) {
	from, asset := releaseDir(t, "v9.9.9", runtime.GOOS, runtime.GOARCH, map[string]string{exeName("git-url", runtime.GOOS): "stub"})
	require.NoError(t, os.WriteFile(
		filepath.Join(from, "checksums.txt"),
		[]byte(fmt.Sprintf("%064d  %s\n", 0, asset)),
		0o600,
	))

	err := Install(context.Background(), Options{
		Dir:     t.TempDir(),
		From:    from,
		Version: "v9.9.9",
		Tools:   []string{"git-url"},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "checksum mismatch")
}

func TestInstallDryRunWritesNothing(t *testing.T) {
	target := filepath.Join(t.TempDir(), "bin")
	var out bytes.Buffer

	err := Install(context.Background(), Options{
		Dir:     target,
		From:    "/does/not/exist",
		Version: "v9.9.9",
		DryRun:  true,
		Tools:   []string{"git-url"},
		Out:     &out,
	})
	require.NoError(t, err)
	require.Contains(t, out.String(), "Would install git-url")
	_, statErr := os.Stat(target)
	require.True(t, os.IsNotExist(statErr))
}

func TestInstallWindowsZip(t *testing.T) {
	from, _ := releaseDir(t, "v9.9.9", "windows", "amd64", map[string]string{"git-url.exe": "stub"})
	target := t.TempDir()

	err := Install(context.Background(), Options{
		Dir:     target,
		From:    from,
		Version: "v9.9.9",
		GOOS:    "windows",
		GOARCH:  "amd64",
		Tools:   []string{"git-url"},
	})
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(target, "git-url.exe"))
	require.NoError(t, err)
}

func TestInstallFromHTTPLatest(t *testing.T) {
	files := map[string]string{exeName("git-url", runtime.GOOS): "#!/bin/sh\necho 'git-url v7.7.7'\n"}
	version := strings.TrimPrefix("v7.7.7", "v")
	asset := assetName(version, runtime.GOOS, runtime.GOARCH)
	data := buildTarGz(t, files)
	if runtime.GOOS == "windows" {
		data = buildZip(t, files)
	}
	sum := sha256.Sum256(data)

	mux := http.NewServeMux()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		require.NoError(t, json.NewEncoder(w).Encode(map[string]string{"tag_name": "v7.7.7"}))
	})
	mux.HandleFunc("/download/v7.7.7/"+asset, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/download/v7.7.7/checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, "%x  %s\n", sum, asset)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	target := t.TempDir()
	err := Install(context.Background(), Options{
		Dir:     target,
		Tools:   []string{"git-url"},
		BaseURL: server.URL + "/download",
		APIURL:  server.URL + "/latest",
		Out:     &bytes.Buffer{},
	})
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(target, exeName("git-url", runtime.GOOS)))
	require.NoError(t, err)
}

func TestListAndUninstall(t *testing.T) {
	script := "#!/bin/sh\necho 'git-url v9.9.9'\n"
	from, _ := releaseDir(t, "v9.9.9", runtime.GOOS, runtime.GOARCH, map[string]string{exeName("git-url", runtime.GOOS): script})
	target := t.TempDir()

	require.NoError(t, Install(context.Background(), Options{
		Dir:     target,
		From:    from,
		Version: "v9.9.9",
		Tools:   []string{"git-url"},
		Out:     &bytes.Buffer{},
	}))

	var listOut bytes.Buffer
	require.NoError(t, List(context.Background(), Options{Dir: target, Out: &listOut}))
	require.Contains(t, listOut.String(), "git-url")
	if runtime.GOOS != "windows" {
		require.Contains(t, listOut.String(), "v9.9.9")
	}
	require.Contains(t, listOut.String(), "missing")

	var uninstallOut bytes.Buffer
	require.NoError(t, Uninstall(context.Background(), Options{
		Dir:   target,
		Tools: []string{"git-url"},
		Out:   &uninstallOut,
	}))
	require.Contains(t, uninstallOut.String(), "Removed")
	_, err := os.Stat(filepath.Join(target, exeName("git-url", runtime.GOOS)))
	require.True(t, os.IsNotExist(err))
}

func TestUninstallDryRun(t *testing.T) {
	target := t.TempDir()
	path := filepath.Join(target, exeName("git-url", runtime.GOOS))
	require.NoError(t, os.WriteFile(path, []byte("stub"), 0o600))
	var out bytes.Buffer

	require.NoError(t, Uninstall(context.Background(), Options{
		Dir:    target,
		Tools:  []string{"git-url"},
		DryRun: true,
		Out:    &out,
	}))
	require.Contains(t, out.String(), "Would remove")
	_, err := os.Stat(path)
	require.NoError(t, err)
}

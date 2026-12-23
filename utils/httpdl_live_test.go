package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"updatevscode/config"
)

func TestFetchLatestReleaseLive(t *testing.T) {
	rel, err := FetchLatestRelease()
	if err != nil {
		t.Fatal(err)
	}
	if rel.ProductVersion == "" || rel.URL == "" {
		t.Fatalf("incomplete release: %+v", rel)
	}
	version, err := GetLatestVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != rel.ProductVersion {
		t.Fatalf("GetLatestVersion = %q, release = %q", version, rel.ProductVersion)
	}
}

func TestDownloadArchiveHTTPTest(t *testing.T) {
	body := []byte("vscode-archive-bytes")
	sum := sha256.Sum256(body)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	tmp := t.TempDir()
	config.GlobalConfig.TempDir = tmp
	path, err := DownloadArchive(srv.URL+"/code-stable-x64.tar.gz", hex.EncodeToString(sum[:]))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(body) {
		t.Fatalf("downloaded %q", got)
	}

	_, err = DownloadArchive(srv.URL+"/code-stable-x64.tar.gz", "0000000000000000000000000000000000000000000000000000000000000000")
	if err == nil {
		t.Fatal("expected checksum mismatch")
	}
}

func TestFetchReleaseHTTPTest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"url":"https://example.test/a.tar.gz","productVersion":"1.2.3","sha256hash":"c1deb877948ed2fc6245ed022871e965c75111387ca7a379006008d5386e8255"}`))
	}))
	defer srv.Close()
	rel, err := fetchRelease(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if rel.ProductVersion != "1.2.3" {
		t.Fatalf("version = %q", rel.ProductVersion)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer bad.Close()
	if _, err := fetchRelease(bad.URL); err == nil {
		t.Fatal("expected status error")
	}
}

func TestConfigTempDirFallback(t *testing.T) {
	old := config.GlobalConfig.TempDir
	config.GlobalConfig.TempDir = ""
	defer func() { config.GlobalConfig.TempDir = old }()
	if configTempDir() != os.TempDir() && configTempDir() == "" {
		t.Fatal("expected a temp dir")
	}
	_ = filepath.Separator
}

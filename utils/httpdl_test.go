package utils

import (
	"strings"
	"testing"
)

func TestParseReleaseJSON(t *testing.T) {
	payload := `{
	  "url": "https://example.test/code-stable-x64.tar.gz",
	  "name": "1.151.1",
	  "productVersion": "1.151.1",
	  "sha256hash": "c1deb877948ed2fc6245ed022871e965c75111387ca7a379006008d5386e8255"
	}`
	got, err := parseReleaseJSON([]byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	if got.ProductVersion != "1.151.1" {
		t.Fatalf("version = %q", got.ProductVersion)
	}
	if got.SHA256 != "c1deb877948ed2fc6245ed022871e965c75111387ca7a379006008d5386e8255" {
		t.Fatalf("sha = %q", got.SHA256)
	}

	_, err = parseReleaseJSON([]byte(`{"name":"1.0.0"}`))
	if err == nil || !strings.Contains(err.Error(), "download URL") {
		t.Fatalf("expected missing URL error, got %v", err)
	}
}

func TestArchiveFilenameFromURL(t *testing.T) {
	got := archiveFilenameFromURL("https://example.test/path/code-stable-x64.tar.gz?x=1")
	if got != "code-stable-x64.tar.gz" {
		t.Fatalf("filename = %q", got)
	}
}

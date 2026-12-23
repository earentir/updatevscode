package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"updatevscode/config"
)

const (
	metadataTimeout = 30 * time.Second
	downloadTimeout = 30 * time.Minute
)

var metadataClient = &http.Client{Timeout: metadataTimeout}
var downloadClient = &http.Client{Timeout: downloadTimeout}

// Release is the latest VS Code archive metadata from the update API.
type Release struct {
	URL            string `json:"url"`
	Name           string `json:"name"`
	Version        string `json:"version"`
	ProductVersion string `json:"productVersion"`
	SHA256         string `json:"sha256hash"`
}

func httpGet(client *http.Client, url string) (*http.Response, error) {
	return client.Get(url)
}

func closeBody(resp *http.Response) {
	if resp == nil || resp.Body == nil {
		return
	}
	if err := resp.Body.Close(); err != nil {
		fmt.Println("Error closing response body:", err)
	}
}

func archiveFilenameFromURL(url string) string {
	name := regexp.MustCompile(`[^/]+$`).FindString(url)
	if name == "" {
		return "vscode-archive"
	}
	if i := strings.Index(name, "?"); i >= 0 {
		name = name[:i]
	}
	return name
}

func configTempDir() string {
	if config.GlobalConfig != nil && config.GlobalConfig.TempDir != "" {
		return config.GlobalConfig.TempDir
	}
	return os.TempDir()
}

// FetchLatestRelease queries the VS Code update API for the latest stable archive
// for the current host.
func FetchLatestRelease() (Release, error) {
	plat, err := HostPlatform()
	if err != nil {
		return Release{}, err
	}
	return FetchLatestReleaseFor(plat)
}

// FetchLatestReleaseFor queries the update API for a specific VS Code platform.
func FetchLatestReleaseFor(plat Platform) (Release, error) {
	return fetchRelease(LatestAPIURL(plat.ID))
}

// FetchLatestReleaseForTarget uses the existing install OS when present, otherwise the host.
func FetchLatestReleaseForTarget(installDir, backupDir string) (Release, Platform, error) {
	plat, err := PlatformForTarget(installDir, backupDir)
	if err != nil {
		return Release{}, Platform{}, err
	}
	rel, err := FetchLatestReleaseFor(plat)
	return rel, plat, err
}

func fetchRelease(apiURL string) (Release, error) {
	resp, err := httpGet(metadataClient, apiURL)
	if err != nil {
		return Release{}, err
	}
	defer closeBody(resp)
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("unexpected status code %d for %s", resp.StatusCode, apiURL)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Release{}, err
	}
	return parseReleaseJSON(body)
}

func parseReleaseJSON(data []byte) (Release, error) {
	var rel Release
	if err := json.Unmarshal(data, &rel); err != nil {
		return Release{}, fmt.Errorf("invalid VS Code update metadata: %w", err)
	}
	if rel.ProductVersion == "" {
		rel.ProductVersion = rel.Name
	}
	if rel.ProductVersion == "" {
		return Release{}, fmt.Errorf("VS Code update metadata is missing a product version")
	}
	if rel.URL == "" {
		return Release{}, fmt.Errorf("VS Code update metadata is missing a download URL")
	}
	if rel.SHA256 != "" && (len(rel.SHA256) != 64 || strings.Trim(rel.SHA256, "0123456789abcdefABCDEF") != "") {
		return Release{}, fmt.Errorf("invalid SHA256 in VS Code update metadata: %q", rel.SHA256)
	}
	return rel, nil
}

// GetLatestVersion returns the latest VS Code product version for the host.
func GetLatestVersion() (string, error) {
	rel, err := FetchLatestRelease()
	if err != nil {
		return "", err
	}
	return rel.ProductVersion, nil
}

// GetLatestVersionForTarget returns the latest version for the install OS, or the host for a new install.
func GetLatestVersionForTarget(installDir, backupDir string) (string, Platform, error) {
	rel, plat, err := FetchLatestReleaseForTarget(installDir, backupDir)
	if err != nil {
		return "", plat, err
	}
	return rel.ProductVersion, plat, nil
}

// DownloadArchive downloads an archive to a temp file and verifies its SHA256 checksum when provided.
func DownloadArchive(fileURL, expectedSHA256 string) (string, error) {
	resp, err := httpGet(downloadClient, fileURL)
	if err != nil {
		return "", err
	}
	defer closeBody(resp)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code %d for %s", resp.StatusCode, fileURL)
	}

	filename := archiveFilenameFromURL(fileURL)
	tempfile := filepath.Join(configTempDir(), filename)
	fmt.Println("URL:", fileURL)
	fmt.Println("Writing to:", tempfile)

	out, err := os.Create(tempfile)
	if err != nil {
		return "", err
	}

	var downloadedSize int64
	buffer := make([]byte, 32*1024)
	hasher := sha256.New()
	mw := io.MultiWriter(out, hasher)

	for {
		n, readErr := resp.Body.Read(buffer)
		if n > 0 {
			if _, writeErr := mw.Write(buffer[:n]); writeErr != nil {
				out.Close()
				return "", writeErr
			}
			downloadedSize += int64(n)
			if downloadedSize%(500*1024) < int64(n) {
				fmt.Print("#")
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			out.Close()
			return "", readErr
		}
	}
	fmt.Println()
	if err := out.Close(); err != nil {
		return "", err
	}

	if downloadedSize == 0 {
		return "", fmt.Errorf("downloaded file is empty")
	}

	if expectedSHA256 != "" {
		actual := hex.EncodeToString(hasher.Sum(nil))
		if !strings.EqualFold(actual, expectedSHA256) {
			return "", fmt.Errorf("checksum mismatch for %s: got %s, want %s", filename, actual, expectedSHA256)
		}
	}

	return tempfile, nil
}

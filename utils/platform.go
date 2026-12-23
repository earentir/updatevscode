package utils

import (
	"archive/tar"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/klauspost/compress/zstd"

	"updatevscode/config"
)

const (
	// UpdateAPIBase is the VS Code update API used to resolve the latest archive.
	UpdateAPIBase = "https://update.code.visualstudio.com/api/update"
	// DownloadBase is the stable download URL prefix.
	DownloadBase = "https://update.code.visualstudio.com"
)

// Platform is the VS Code download platform and archive type for this machine.
type Platform struct {
	ID      string
	Archive string // "tar.gz" or "zip"
}

// HostPlatform returns the VS Code download platform for the current machine.
func HostPlatform() (Platform, error) {
	return platformFor(runtime.GOOS, runtime.GOARCH)
}

// PlatformForTarget returns the download platform for an install.
// An existing VS Code tree keeps its own OS and architecture, even when the
// tool is running on a different host. A new/empty install uses the host.
func PlatformForTarget(installDir, backupDir string) (Platform, error) {
	if plat, ok, err := DetectInstallPlatform(installDir); err != nil {
		return Platform{}, err
	} else if ok {
		return plat, nil
	}
	if plat, ok, err := DetectBackupPlatform(backupDir); err != nil {
		return Platform{}, err
	} else if ok {
		return plat, nil
	}
	return HostPlatform()
}

// DetectInstallPlatform reports the OS/arch of an existing VS Code tree
// by inspecting the binaries in the install, skipping data and backups.
func DetectInstallPlatform(installDir string) (Platform, bool, error) {
	if installDir == "" || !IsDirExists(installDir) {
		return Platform{}, false, nil
	}
	best, err := scanInstallBinaries(installDir)
	if err != nil {
		return Platform{}, false, err
	}
	if !best.found {
		return Platform{}, false, nil
	}
	plat, err := platformFor(best.goos, best.goarch)
	return plat, err == nil, err
}

// DetectBackupPlatform reports the OS/arch stored in the newest readable backup.
func DetectBackupPlatform(backupDir string) (Platform, bool, error) {
	list, err := ListBackups(backupDir)
	if err != nil {
		return Platform{}, false, err
	}
	for i := len(list) - 1; i >= 0; i-- {
		plat, ok, err := platformFromBackup(list[i].Path)
		if err != nil || !ok {
			continue
		}
		return plat, true, nil
	}
	return Platform{}, false, nil
}

type detectedBinary struct {
	found  bool
	goos   string
	goarch string
	size   int64
}

func scanInstallBinaries(installDir string) (detectedBinary, error) {
	best, err := scanBinaryDir(installDir, false)
	if err != nil || best.found {
		return best, err
	}
	return scanBinaryDir(installDir, true)
}

func scanBinaryDir(installDir string, recursive bool) (detectedBinary, error) {
	var best detectedBinary
	consider := func(path string, info os.FileInfo) {
		if !info.Mode().IsRegular() || IsBackupFile(info.Name()) {
			return
		}
		goos, goarch, ok := identifyBinaryFile(path)
		if !ok {
			return
		}
		if !best.found || info.Size() > best.size {
			best = detectedBinary{found: true, goos: goos, goarch: goarch, size: info.Size()}
		}
	}
	if !recursive {
		entries, err := os.ReadDir(installDir)
		if err != nil {
			return best, err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				return best, err
			}
			consider(filepath.Join(installDir, entry.Name()), info)
		}
		return best, nil
	}
	err := filepath.Walk(installDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(installDir, path)
		if relErr != nil {
			return relErr
		}
		if info.IsDir() {
			if rel == config.DataDirName {
				return filepath.SkipDir
			}
			return nil
		}
		consider(path, info)
		return nil
	})
	return best, err
}

func identifyBinaryFile(path string) (string, string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", "", false
	}
	defer closeFile(f)
	return identifyBinaryReader(f)
}

func identifyBinaryReader(r io.ReaderAt) (string, string, bool) {
	var magic [4]byte
	if _, err := r.ReadAt(magic[:], 0); err != nil && err != io.EOF {
		return "", "", false
	}
	if magic[0] == 'M' && magic[1] == 'Z' {
		machine, err := peMachineReader(r)
		if err != nil {
			return "windows", runtime.GOARCH, true
		}
		return "windows", archFromPEMachine(machine), true
	}
	if magic[0] == 0x7f && magic[1] == 'E' && magic[2] == 'L' && magic[3] == 'F' {
		var hdr [20]byte
		if _, err := r.ReadAt(hdr[:], 0); err != nil {
			return "linux", runtime.GOARCH, true
		}
		machine := binary.LittleEndian.Uint16(hdr[18:20])
		if hdr[5] == 2 {
			machine = binary.BigEndian.Uint16(hdr[18:20])
		}
		return "linux", archFromELFMachine(machine), true
	}
	if goarch, ok := machOArch(magic, r); ok {
		return "darwin", goarch, true
	}
	return "", "", false
}

func archFromPEMachine(machine uint16) string {
	switch machine {
	case 0x8664:
		return "amd64"
	case 0xaa64:
		return "arm64"
	default:
		return runtime.GOARCH
	}
}

func archFromELFMachine(machine uint16) string {
	switch machine {
	case 0x3e:
		return "amd64"
	case 0xb7:
		return "arm64"
	case 0x28:
		return "arm"
	default:
		return runtime.GOARCH
	}
}

func machOArch(magic [4]byte, r io.ReaderAt) (string, bool) {
	le := binary.LittleEndian.Uint32(magic[:])
	be := binary.BigEndian.Uint32(magic[:])
	switch le {
	case 0xfeedface, 0xfeedfacf, 0xcefaedfe, 0xcffaedfe:
		return machOCPUArch(r, true), true
	case 0xcafebabe, 0xbebafeca:
		return runtime.GOARCH, true
	}
	switch be {
	case 0xfeedface, 0xfeedfacf, 0xcafebabe:
		return machOCPUArch(r, false), true
	}
	return "", false
}

func machOCPUArch(r io.ReaderAt, little bool) string {
	var cpu [4]byte
	if _, err := r.ReadAt(cpu[:], 4); err != nil {
		return runtime.GOARCH
	}
	var cputype uint32
	if little {
		cputype = binary.LittleEndian.Uint32(cpu[:])
	} else {
		cputype = binary.BigEndian.Uint32(cpu[:])
	}
	switch cputype {
	case 0x01000007, 0x00000007:
		return "amd64"
	case 0x0100000c, 0x0000000c:
		return "arm64"
	default:
		return runtime.GOARCH
	}
}

func peMachineReader(r io.ReaderAt) (uint16, error) {
	var mz [2]byte
	if _, err := r.ReadAt(mz[:], 0); err != nil {
		return 0, err
	}
	if mz[0] != 'M' || mz[1] != 'Z' {
		return 0, fmt.Errorf("not a PE executable")
	}
	var lfanew [4]byte
	if _, err := r.ReadAt(lfanew[:], 0x3c); err != nil {
		return 0, err
	}
	off := int64(binary.LittleEndian.Uint32(lfanew[:]))
	var sig [6]byte
	if _, err := r.ReadAt(sig[:], off); err != nil {
		return 0, err
	}
	if sig[0] != 'P' || sig[1] != 'E' || sig[2] != 0 || sig[3] != 0 {
		return 0, fmt.Errorf("not a PE executable")
	}
	return binary.LittleEndian.Uint16(sig[4:]), nil
}

func platformFromBackup(path string) (Platform, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return Platform{}, false, err
	}
	defer closeFile(f)
	zr, err := zstd.NewReader(f)
	if err != nil {
		return Platform{}, false, err
	}
	defer zr.Close()

	tr := tar.NewReader(zr)
	var best detectedBinary
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Platform{}, false, err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		name := strings.TrimPrefix(filepath.ToSlash(hdr.Name), "./")
		if name == "data" || strings.HasPrefix(name, "data/") || IsBackupFile(filepath.Base(name)) {
			continue
		}
		buf, _ := io.ReadAll(io.LimitReader(tr, 64*1024))
		goos, goarch, ok := identifyBinaryReader(bytesReaderAt(buf))
		if !ok {
			continue
		}
		if !best.found || hdr.Size > best.size {
			best = detectedBinary{found: true, goos: goos, goarch: goarch, size: hdr.Size}
		}
	}
	if !best.found {
		return Platform{}, false, nil
	}
	plat, err := platformFor(best.goos, best.goarch)
	return plat, err == nil, err
}

type bytesReaderAt []byte

func (b bytesReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func platformFor(goos, goarch string) (Platform, error) {
	switch goos {
	case "linux":
		switch goarch {
		case "amd64":
			return Platform{ID: "linux-x64", Archive: "tar.gz"}, nil
		case "arm64":
			return Platform{ID: "linux-arm64", Archive: "tar.gz"}, nil
		case "arm":
			return Platform{ID: "linux-armhf", Archive: "tar.gz"}, nil
		}
	case "windows":
		switch goarch {
		case "amd64":
			return Platform{ID: "win32-x64-archive", Archive: "zip"}, nil
		case "arm64":
			return Platform{ID: "win32-arm64-archive", Archive: "zip"}, nil
		}
	case "darwin":
		switch goarch {
		case "amd64":
			return Platform{ID: "darwin", Archive: "zip"}, nil
		case "arm64":
			return Platform{ID: "darwin-arm64", Archive: "zip"}, nil
		}
	}
	return Platform{}, fmt.Errorf("unsupported platform %s/%s", goos, goarch)
}

// LatestAPIURL returns the update API URL for the latest stable build.
func LatestAPIURL(platformID string) string {
	return UpdateAPIBase + "/" + platformID + "/stable/latest"
}

// VersionDownloadURL returns the archive URL for a specific product version.
func VersionDownloadURL(version, platformID string) string {
	return DownloadBase + "/" + version + "/" + platformID + "/stable"
}

// LatestDownloadURL returns the archive URL for the latest stable build.
func LatestDownloadURL(platformID string) string {
	return DownloadBase + "/latest/" + platformID + "/stable"
}

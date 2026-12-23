// Package config holds the configuration for the VS Code installer
package config

import "os"

const (
	// DataDirName is the portable VS Code data directory. It is always kept.
	DataDirName = "data"
)

// Config holds the configuration for the installer
type Config struct {
	InstallDir string
	BackupDir  string
	TempDir    string
	Verbose    bool
}

// GlobalConfig is the global configuration for the installer
var GlobalConfig = &Config{
	TempDir: os.TempDir(),
	Verbose: false,
}

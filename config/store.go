package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// FileConfig is the on-disk YAML configuration.
type FileConfig struct {
	InstallDir string `yaml:"install_dir"`
	BackupDir  string `yaml:"backup_dir,omitempty"`
}

// ConfigFilePath returns the path to the user config file.
// Linux/macOS: $XDG_CONFIG_HOME/updatevscode/config.yaml (usually ~/.config/...)
// Windows: %AppData%\updatevscode\config.yaml
func ConfigFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "updatevscode", "config.yaml"), nil
}

// Load reads the YAML config from disk. A missing file is not an error; paths stay unset.
func Load() (FileConfig, error) {
	path, err := ConfigFilePath()
	if err != nil {
		return FileConfig{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return FileConfig{}, nil
		}
		return FileConfig{}, err
	}
	var fc FileConfig
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return FileConfig{}, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return normalizeFileConfig(fc), nil
}

// Save writes the YAML config file.
func Save(fc FileConfig) error {
	path, err := ConfigFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	fc = normalizeFileConfig(fc)
	data, err := yaml.Marshal(fc)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Apply copies a file config into GlobalConfig.
func Apply(fc FileConfig) {
	fc = normalizeFileConfig(fc)
	GlobalConfig.InstallDir = fc.InstallDir
	GlobalConfig.BackupDir = fc.BackupDir
}

// LoadIntoGlobal loads the YAML config from disk into GlobalConfig.
func LoadIntoGlobal() error {
	fc, err := Load()
	Apply(fc)
	return err
}

// CurrentFileConfig returns the in-memory config as a FileConfig.
func CurrentFileConfig() FileConfig {
	return normalizeFileConfig(FileConfig{
		InstallDir: GlobalConfig.InstallDir,
		BackupDir:  GlobalConfig.BackupDir,
	})
}

// RequirePaths returns an error when the portable install path is unset.
func RequirePaths() error {
	if strings.TrimSpace(GlobalConfig.InstallDir) == "" {
		return fmt.Errorf("install_dir not set; run: updatevscode config --path <portable-vscode-dir>")
	}
	return nil
}

// EffectiveBackupDir returns the configured backup directory, or the install directory when unset.
func EffectiveBackupDir() string {
	if strings.TrimSpace(GlobalConfig.BackupDir) != "" {
		return GlobalConfig.BackupDir
	}
	return GlobalConfig.InstallDir
}

func normalizeFileConfig(fc FileConfig) FileConfig {
	return FileConfig{
		InstallDir: cleanPath(fc.InstallDir),
		BackupDir:  cleanPath(fc.BackupDir),
	}
}

func cleanPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path == "." {
		return ""
	}
	return filepath.Clean(path)
}

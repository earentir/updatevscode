// Package local provides functions to inspect the VS Code installation
package local

import (
	"fmt"

	"updatevscode/config"
	"updatevscode/utils"
)

// PrintLatestVersion prints the latest VS Code version available.
func PrintLatestVersion() error {
	installDir := ""
	backupDir := ""
	if config.GlobalConfig != nil {
		installDir = config.GlobalConfig.InstallDir
		backupDir = config.EffectiveBackupDir()
	}
	version, plat, err := utils.GetLatestVersionForTarget(installDir, backupDir)
	if err != nil {
		return err
	}
	fmt.Println("Latest version available:", version)
	fmt.Println("Target platform:", plat.ID)
	return nil
}

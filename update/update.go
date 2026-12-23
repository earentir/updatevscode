// Package update updates VS Code to the latest version
package update

import (
	"fmt"

	"updatevscode/config"
	"updatevscode/utils"
)

// VSCode updates the configured install to the latest version.
func VSCode() error {
	if err := config.RequirePaths(); err != nil {
		return err
	}
	backupDir := config.EffectiveBackupDir()
	if err := utils.CheckInstallPermissions(
		config.GlobalConfig.InstallDir,
		backupDir,
		config.GlobalConfig.TempDir,
	); err != nil {
		return err
	}

	fmt.Println("Checking the latest VS Code version...")
	rel, plat, err := utils.FetchLatestReleaseForTarget(config.GlobalConfig.InstallDir, backupDir)
	if err != nil {
		return fmt.Errorf("error finding the latest version: %w", err)
	}
	fmt.Println("Target platform:", plat.ID)
	fmt.Println("Latest version found:", rel.ProductVersion)

	if current, err := utils.InstalledVersion(config.GlobalConfig.InstallDir); err == nil {
		fmt.Println("Current version:", current)
		if current == rel.ProductVersion {
			fmt.Printf("VS Code %s is already installed.\n", current)
			if err := utils.EnsureDataDir(config.GlobalConfig.InstallDir); err != nil {
				return err
			}
			return notifyBackups()
		}
	}

	fmt.Println("Downloading the latest version:", rel.ProductVersion)
	archivePath, err := utils.DownloadArchive(rel.URL, rel.SHA256)
	if err != nil {
		return fmt.Errorf("error downloading the file: %w", err)
	}

	if utils.DirNotEmpty(config.GlobalConfig.InstallDir) {
		if _, err := utils.BackupNow(config.GlobalConfig.InstallDir, backupDir); err != nil {
			return fmt.Errorf("error backing up the current install: %w", err)
		}
		fmt.Println("Removing old VS Code files...")
		if err := utils.RemoveExceptData(config.GlobalConfig.InstallDir, backupDir); err != nil {
			return err
		}
	} else if err := utils.EnsureInstallDirs(config.GlobalConfig.InstallDir, backupDir); err != nil {
		return err
	}

	fmt.Println("Extracting the new VS Code version...")
	if err := utils.ExtractArchive(archivePath, config.GlobalConfig.InstallDir); err != nil {
		return fmt.Errorf("error extracting the VS Code archive: %w", err)
	}
	if err := utils.EnsureDataDir(config.GlobalConfig.InstallDir); err != nil {
		return err
	}
	if !utils.TreeReady(config.GlobalConfig.InstallDir) {
		return fmt.Errorf("updated tree at %s is not a usable VS Code installation", config.GlobalConfig.InstallDir)
	}

	if err := config.Save(config.CurrentFileConfig()); err != nil {
		return fmt.Errorf("update succeeded but could not save config: %w", err)
	}

	fmt.Printf("VS Code has been successfully updated to version %s\n", rel.ProductVersion)
	return notifyBackups()
}

func notifyBackups() error {
	n, err := utils.CountBackups(config.EffectiveBackupDir())
	if err != nil {
		return err
	}
	fmt.Printf("%d backup(s) left in %s\n", n, config.EffectiveBackupDir())
	return nil
}

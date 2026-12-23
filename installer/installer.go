// Package installer provides functions to install VS Code
package installer

import (
	"fmt"
	"os"

	"updatevscode/config"
	"updatevscode/utils"
)

// Install downloads and unpacks VS Code into the configured install directory.
func Install(version string, force bool, installDir, backupDir string) error {
	if installDir != "" {
		config.GlobalConfig.InstallDir = installDir
	}
	if backupDir != "" {
		config.GlobalConfig.BackupDir = backupDir
	}
	if err := config.RequirePaths(); err != nil {
		return err
	}

	backupDir = config.EffectiveBackupDir()
	if err := utils.CheckInstallPermissions(
		config.GlobalConfig.InstallDir,
		backupDir,
		config.GlobalConfig.TempDir,
	); err != nil {
		return err
	}
	if err := utils.EnsureInstallDirs(config.GlobalConfig.InstallDir, backupDir); err != nil {
		return err
	}

	rel, plat, err := resolveRelease(version, config.GlobalConfig.InstallDir, backupDir)
	if err != nil {
		return err
	}
	fmt.Println("Target platform:", plat.ID)

	if utils.DirNotEmpty(config.GlobalConfig.InstallDir) {
		if err := handleExistingInstallation(rel, force); err != nil {
			return err
		}
	} else {
		if err := installRelease(rel); err != nil {
			return err
		}
	}

	if err := config.Save(config.CurrentFileConfig()); err != nil {
		return fmt.Errorf("install succeeded but could not save config: %w", err)
	}
	printPathHint()
	return notifyBackups()
}

func handleExistingInstallation(rel utils.Release, force bool) error {
	current, err := utils.InstalledVersion(config.GlobalConfig.InstallDir)
	if err != nil {
		fmt.Printf("Existing installation is unusable (%v); replacing it.\n", err)
		return replaceInstall(rel)
	}
	fmt.Printf("VS Code is already installed. Current version: %s\n", current)
	if current == rel.ProductVersion && !force {
		fmt.Printf("VS Code version %s is already installed. Use the --force flag to reinstall it.\n", current)
		if err := utils.EnsureDataDir(config.GlobalConfig.InstallDir); err != nil {
			return err
		}
		return notifyBackups()
	}
	return replaceInstall(rel)
}

func replaceInstall(rel utils.Release) error {
	return installRelease(rel)
}

func installRelease(rel utils.Release) error {
	fmt.Printf("Installing VS Code version: %s\n", rel.ProductVersion)
	archivePath, err := downloadRelease(rel)
	if err != nil {
		return err
	}

	if utils.DirNotEmpty(config.GlobalConfig.InstallDir) {
		if _, err := utils.BackupNow(config.GlobalConfig.InstallDir, config.EffectiveBackupDir()); err != nil {
			return fmt.Errorf("error backing up the current install: %w", err)
		}
		fmt.Println("Removing old VS Code files...")
		if err := utils.RemoveExceptData(config.GlobalConfig.InstallDir, config.EffectiveBackupDir()); err != nil {
			return err
		}
	}

	fmt.Println("Extracting the new VS Code version...")
	if err := utils.ExtractArchive(archivePath, config.GlobalConfig.InstallDir); err != nil {
		return fmt.Errorf("error extracting VS Code: %w", err)
	}
	if err := utils.EnsureDataDir(config.GlobalConfig.InstallDir); err != nil {
		return err
	}
	if !utils.TreeReady(config.GlobalConfig.InstallDir) {
		return fmt.Errorf("extracted tree at %s is not a usable VS Code installation", config.GlobalConfig.InstallDir)
	}
	fmt.Printf("VS Code %s installed to %s\n", rel.ProductVersion, config.GlobalConfig.InstallDir)
	return nil
}

func downloadRelease(rel utils.Release) (string, error) {
	fmt.Printf("Downloading VS Code %s\n", rel.ProductVersion)
	return utils.DownloadArchive(rel.URL, rel.SHA256)
}

func resolveRelease(version, installDir, backupDir string) (utils.Release, utils.Platform, error) {
	latest, plat, err := utils.FetchLatestReleaseForTarget(installDir, backupDir)
	if err != nil {
		return utils.Release{}, plat, err
	}
	if version == "" || version == latest.ProductVersion {
		return latest, plat, nil
	}
	return utils.Release{
		URL:            utils.VersionDownloadURL(version, plat.ID),
		ProductVersion: version,
		Name:           version,
	}, plat, nil
}

func printPathHint() {
	fmt.Println("Add the VS Code install directory to your PATH if needed:")
	fmt.Printf("  %s\n", config.GlobalConfig.InstallDir)
	if _, err := os.Stat(utils.DataDirPath(config.GlobalConfig.InstallDir)); err == nil {
		fmt.Printf("Portable data directory: %s\n", utils.DataDirPath(config.GlobalConfig.InstallDir))
	}
}

func notifyBackups() error {
	n, err := utils.CountBackups(config.EffectiveBackupDir())
	if err != nil {
		return err
	}
	fmt.Printf("%d backup(s) left in %s\n", n, config.EffectiveBackupDir())
	return nil
}

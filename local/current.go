package local

import (
	"fmt"

	"updatevscode/config"
	"updatevscode/utils"
)

// RunCurrent verifies the managed VS Code installation.
// With brief, it prints only the version string.
func RunCurrent(brief bool) error {
	if err := config.RequirePaths(); err != nil {
		return err
	}
	installDir := config.GlobalConfig.InstallDir
	if brief {
		version, err := utils.InstalledVersion(installDir)
		if err != nil {
			return err
		}
		fmt.Println(version)
		return nil
	}

	rows := make([]checkRow, 0, 16)

	version, verr := utils.InstalledVersion(installDir)
	if verr != nil {
		fmt.Println("Current VS Code version: unknown")
	} else {
		fmt.Printf("Current VS Code version: %s\n", version)
	}
	fmt.Println()

	if _, err := utils.HostPlatform(); err != nil {
		rows = append(rows, checkRow{test: "Operating system is supported", kind: statusFail, detail: err.Error()})
		printCheckTable(rows)
		printCheckSummary(rows, "checks")
		return err
	}
	rows = append(rows, checkRow{test: "Operating system is supported", kind: statusOK, detail: "yes"})

	path, err := config.ConfigFilePath()
	if err != nil {
		addCheck(&rows, "Configuration file path", false, err.Error())
	} else {
		addCheck(&rows, "Configuration file path", true, path)
	}

	addCheckInfo(&rows, "Install directory", installDir)
	backupDir := config.EffectiveBackupDir()
	if config.GlobalConfig.BackupDir == "" {
		addCheckInfo(&rows, "Backup directory", backupDir+" (install dir)")
	} else {
		addCheckInfo(&rows, "Backup directory", backupDir)
	}
	addCheckInfo(&rows, "Kept directory", config.DataDirName)
	if plat, err := utils.PlatformForTarget(installDir, backupDir); err != nil {
		addCheck(&rows, "Download platform", false, err.Error())
	} else if _, ok, _ := utils.DetectInstallPlatform(installDir); ok {
		addCheckInfo(&rows, "Download platform", plat.ID+" (existing install)")
	} else {
		addCheckInfo(&rows, "Download platform", plat.ID+" (native)")
	}

	if !utils.IsDirExists(installDir) {
		addCheck(&rows, "Install directory exists", false, "missing "+installDir)
	} else {
		addCheck(&rows, "Install directory exists", true, installDir)
		if verr != nil {
			addCheck(&rows, "VS Code version is readable", false, verr.Error())
		} else {
			addCheck(&rows, "VS Code version is readable", true, version)
		}
		if utils.TreeReady(installDir) {
			addCheck(&rows, "VS Code tree is usable", true, "ok")
		} else {
			addCheck(&rows, "VS Code tree is usable", false, "package.json or binary missing")
		}
	}

	dataDir := utils.DataDirPath(installDir)
	if utils.IsDirExists(dataDir) {
		addCheck(&rows, "Portable data directory is kept", true, dataDir)
	} else {
		addCheckWarn(&rows, "Portable data directory is kept", "missing "+dataDir+" (created on install/update)")
	}

	return finishReport(rows, "checks")
}

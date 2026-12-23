package local

import (
	"fmt"

	"updatevscode/config"
	"updatevscode/utils"
)

// ListBackups prints stored .zstd backups.
func ListBackups() error {
	if err := config.RequirePaths(); err != nil {
		return err
	}
	backupDir := config.EffectiveBackupDir()
	list, err := utils.ListBackups(backupDir)
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Printf("No backups in %s\n", backupDir)
		return nil
	}
	for _, b := range list {
		fmt.Printf("%s  %d bytes\n", b.Name, b.Size)
	}
	fmt.Printf("%d backup(s) left in %s\n", len(list), backupDir)
	return nil
}

// SwitchBackup restores a stored backup, keeping the current data directory.
func SwitchBackup(name string) error {
	if err := config.RequirePaths(); err != nil {
		return err
	}
	installDir := config.GlobalConfig.InstallDir
	backupDir := config.EffectiveBackupDir()
	path, err := utils.ResolveBackup(backupDir, name)
	if err != nil {
		return err
	}
	if utils.DirNotEmpty(installDir) {
		if _, err := utils.BackupNow(installDir, backupDir); err != nil {
			return fmt.Errorf("error backing up the current install: %w", err)
		}
	}
	fmt.Println("Removing old VS Code files...")
	if err := utils.RemoveExceptData(installDir, backupDir); err != nil {
		return err
	}
	fmt.Printf("Restoring backup %s\n", path)
	if err := utils.RestoreBackup(path, installDir); err != nil {
		return err
	}
	if err := utils.EnsureDataDir(installDir); err != nil {
		return err
	}
	if !utils.TreeReady(installDir) {
		return fmt.Errorf("restored tree at %s is not a usable VS Code installation", installDir)
	}
	fmt.Printf("Switched to backup %s\n", path)
	n, err := utils.CountBackups(backupDir)
	if err != nil {
		return err
	}
	fmt.Printf("%d backup(s) left in %s\n", n, backupDir)
	return nil
}

// DeleteBackup removes one stored backup.
func DeleteBackup(name string) error {
	if err := config.RequirePaths(); err != nil {
		return err
	}
	backupDir := config.EffectiveBackupDir()
	if err := utils.DeleteBackup(backupDir, name); err != nil {
		return err
	}
	fmt.Printf("Deleted backup %s\n", name)
	n, err := utils.CountBackups(backupDir)
	if err != nil {
		return err
	}
	fmt.Printf("%d backup(s) left in %s\n", n, backupDir)
	return nil
}

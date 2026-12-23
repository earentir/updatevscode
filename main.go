package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"updatevscode/config"
	"updatevscode/installer"
	"updatevscode/local"
	"updatevscode/update"
)

var appversion = "1.0.0"

var verbose bool

var rootCmd = &cobra.Command{
	Use:           "updatevscode",
	Short:         "A simple VS Code installer and updater",
	Long:          "A simple VS Code installer and updater for portable installs",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		config.GlobalConfig.Verbose = verbose
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "Enable verbose output")
	rootCmd.Version = appversion
	rootCmd.SetVersionTemplate("updatevscode {{.Version}}\n")

	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(currentCmd)
	rootCmd.AddCommand(testCmd)
	rootCmd.AddCommand(latestCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(extensionsCmd)

	configCmd.AddCommand(configBackupCmd)
	configBackupCmd.AddCommand(configBackupListCmd)
	configBackupCmd.AddCommand(configBackupSwitchCmd)
	configBackupCmd.AddCommand(configBackupDeleteCmd)

	extensionsCmd.AddCommand(extensionsListCmd)
	extensionsCmd.AddCommand(extensionsNukeCmd)
}

var (
	installVersion   string
	installForce     bool
	installPath      string
	installBackupDir string
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install VS Code",
	RunE:  runInstall,
}

func init() {
	installCmd.Flags().StringVar(&installVersion, "version", "", "Specify VS Code version to install")
	installCmd.Flags().BoolVar(&installForce, "force", false, "Force install even if the same version is present")
	installCmd.Flags().StringVar(&installPath, "path", "", "Install to a custom path")
	installCmd.Flags().StringVar(&installBackupDir, "backup-dir", "", "Directory for .zstd backups")
}

func runInstall(cmd *cobra.Command, args []string) error {
	if err := config.LoadIntoGlobal(); err != nil {
		return err
	}
	return installer.Install(installVersion, installForce, installPath, installBackupDir)
}

var currentBrief bool

var currentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show current VS Code version and verify installation",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return local.RunCurrent(currentBrief)
	},
}

func init() {
	currentCmd.Flags().BoolVar(&currentBrief, "brief", false, "Print only the VS Code version")
}

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Test install permissions (no download or changes)",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return local.RunTest()
	},
}

var latestCmd = &cobra.Command{
	Use:   "latest",
	Short: "Print the latest VS Code version available",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return local.PrintLatestVersion()
	},
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update VS Code to the latest version",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return update.VSCode()
	},
}

var (
	configInstallDir string
	configBackupDir  string
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show or write the YAML configuration",
	RunE:  runConfig,
}

func init() {
	configCmd.Flags().StringVar(&configInstallDir, "path", "", "Set the VS Code install directory")
	configCmd.Flags().StringVar(&configBackupDir, "backup-dir", "", "Set the backup directory")
}

func runConfig(cmd *cobra.Command, args []string) error {
	if err := config.LoadIntoGlobal(); err != nil {
		return err
	}
	changed := cmd.Flags().Changed("path") || cmd.Flags().Changed("backup-dir")
	if changed {
		if cmd.Flags().Changed("path") {
			config.GlobalConfig.InstallDir = configInstallDir
		}
		if cmd.Flags().Changed("backup-dir") {
			config.GlobalConfig.BackupDir = configBackupDir
		}
		if err := config.Save(config.CurrentFileConfig()); err != nil {
			return err
		}
	}

	path, err := config.ConfigFilePath()
	if err != nil {
		return err
	}
	fc := config.CurrentFileConfig()
	fmt.Println("Config file:", path)
	fmt.Println("install_dir:", displayPath(fc.InstallDir))
	if fc.BackupDir == "" {
		if fc.InstallDir == "" {
			fmt.Println("backup_dir: (not set, defaults to install_dir)")
		} else {
			fmt.Println("backup_dir:", fc.InstallDir, "(default)")
		}
	} else {
		fmt.Println("backup_dir:", fc.BackupDir)
	}
	return nil
}

func displayPath(path string) string {
	if path == "" {
		return "(not set)"
	}
	return path
}

var configBackupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Manage VS Code backups",
}

var configBackupListCmd = &cobra.Command{
	Use:   "list",
	Short: "List stored backups",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return local.ListBackups()
	},
}

var configBackupSwitchCmd = &cobra.Command{
	Use:   "switch [NAME]",
	Short: "Restore a stored backup",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return local.SwitchBackup(args[0])
	},
}

var configBackupDeleteCmd = &cobra.Command{
	Use:   "delete [NAME]",
	Short: "Delete a stored backup",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return local.DeleteBackup(args[0])
	},
}

var extensionsCmd = &cobra.Command{
	Use:   "extensions",
	Short: "List or remove unused extensions and stale VSIX caches",
}

var extensionsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List unused extensions and stale CachedExtensionVSIXs",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return local.ListUnusedExtensions()
	},
}

var extensionsNukeAll bool

var extensionsNukeCmd = &cobra.Command{
	Use:   "nuke [NAME...]",
	Short: "Remove unused extensions and stale CachedExtensionVSIXs",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.LoadIntoGlobal(); err != nil {
			return err
		}
		return local.NukeUnusedExtensions(args, extensionsNukeAll)
	},
}

func init() {
	extensionsNukeCmd.Flags().BoolVar(&extensionsNukeAll, "all", false, "Remove every unused extension and stale cached VSIX")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		var reportExit local.ReportExit
		if !errors.As(err, &reportExit) && err.Error() != "" {
			fmt.Println(err)
		}
		os.Exit(1)
	}
}

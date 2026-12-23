package local

import (
	"updatevscode/config"
	"updatevscode/utils"
)

// RunTest runs install/update preflight tests (permissions only, no downloads).
func RunTest() error {
	if err := config.RequirePaths(); err != nil {
		return err
	}
	rows := make([]checkRow, 0, 8)

	if _, err := utils.HostPlatform(); err != nil {
		rows = append(rows, checkRow{test: "Operating system is supported", kind: statusFail, detail: err.Error()})
		printCheckTable(rows)
		printCheckSummary(rows, "tests")
		return err
	}
	rows = append(rows, checkRow{test: "Operating system is supported", kind: statusOK, detail: "yes"})

	path, err := config.ConfigFilePath()
	if err != nil {
		addCheck(&rows, "Configuration file path", false, err.Error())
	} else {
		addCheck(&rows, "Configuration file path", true, path)
	}

	addCheck(&rows, "Data directory is always kept", true, config.DataDirName)

	for _, c := range utils.InspectInstallPermissions(
		config.GlobalConfig.InstallDir,
		config.EffectiveBackupDir(),
		config.GlobalConfig.TempDir,
	) {
		test := c.Test
		if test == "" {
			test = c.Name
		}
		addCheck(&rows, test, c.Pass, c.Detail)
	}

	return finishReport(rows, "tests")
}

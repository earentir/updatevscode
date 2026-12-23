package local

import (
	"fmt"

	"updatevscode/config"
	"updatevscode/utils"
)

// ListUnusedExtensions prints leftover extension folders and stale cached VSIX files.
func ListUnusedExtensions() error {
	if err := config.RequirePaths(); err != nil {
		return err
	}
	items, err := utils.FindUnusedExtensions(config.GlobalConfig.InstallDir)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		fmt.Println("No unused extensions or cached VSIX leftovers found.")
		return nil
	}

	fmt.Printf("%-10s %-10s %12s  %s\n", "Kind", "Reason", "Size", "Name")
	var total int64
	for _, item := range items {
		fmt.Printf("%-10s %-10s %12s  %s\n", item.Kind, item.Reason, formatSize(item.Size), item.Name)
		total += item.Size
	}
	fmt.Printf("%d unused item(s), %s. Remove with: updatevscode extensions nuke --all\n", len(items), formatSize(total))
	return nil
}

// NukeUnusedExtensions removes unused extensions. With all, every unused item is removed.
func NukeUnusedExtensions(names []string, all bool) error {
	if err := config.RequirePaths(); err != nil {
		return err
	}
	if !all && len(names) == 0 {
		return fmt.Errorf("pass extension names or --all")
	}
	if all {
		names = nil
	}
	removed, err := utils.NukeUnused(config.GlobalConfig.InstallDir, names)
	if err != nil {
		return err
	}
	var total int64
	for _, item := range removed {
		fmt.Printf("Removed %s %s (%s)\n", item.Kind, item.Name, formatSize(item.Size))
		total += item.Size
	}
	fmt.Printf("Removed %d unused item(s), %s\n", len(removed), formatSize(total))
	return nil
}

func formatSize(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%.1f GiB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.1f MiB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.1f KiB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

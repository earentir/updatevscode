package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"updatevscode/config"
)

const (
	extensionsDirName = "extensions"
	userDataDirName   = "user-data"
	vsixCacheDirName  = "CachedExtensionVSIXs"
	obsoleteFileName  = ".obsolete"
	extensionsJSON    = "extensions.json"
)

// UnusedItem is one leftover extension folder or cached VSIX that can be removed.
type UnusedItem struct {
	Kind   string // extension, vsix, trash
	Reason string // obsolete, unused
	Name   string
	Path   string
	Size   int64
}

type installedExtension struct {
	RelativeLocation string `json:"relativeLocation"`
	Version          string `json:"version"`
	Identifier       struct {
		ID string `json:"id"`
	} `json:"identifier"`
}

// ExtensionsDir returns the portable extensions directory.
func ExtensionsDir(installDir string) string {
	return filepath.Join(installDir, config.DataDirName, extensionsDirName)
}

// VSIXCacheDir returns the portable CachedExtensionVSIXs directory.
func VSIXCacheDir(installDir string) string {
	return filepath.Join(installDir, config.DataDirName, userDataDirName, vsixCacheDirName)
}

// FindUnusedExtensions lists leftover extension folders and stale cached VSIX files.
func FindUnusedExtensions(installDir string) ([]UnusedItem, error) {
	installed, err := readInstalledExtensions(ExtensionsDir(installDir))
	if err != nil {
		return nil, err
	}
	obsolete, err := readObsolete(ExtensionsDir(installDir))
	if err != nil {
		return nil, err
	}

	var items []UnusedItem
	extItems, err := unusedExtensionFolders(ExtensionsDir(installDir), installed, obsolete)
	if err != nil {
		return nil, err
	}
	items = append(items, extItems...)

	cacheItems, err := unusedVSIXCache(VSIXCacheDir(installDir), installed, obsolete)
	if err != nil {
		return nil, err
	}
	items = append(items, cacheItems...)
	return items, nil
}

func unusedExtensionFolders(extDir string, installed, obsolete map[string]struct{}) ([]UnusedItem, error) {
	if !IsDirExists(extDir) {
		return nil, nil
	}
	entries, err := os.ReadDir(extDir)
	if err != nil {
		return nil, err
	}
	var items []UnusedItem
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if _, ok := installed[name]; ok {
			continue
		}
		reason := "unused"
		if _, ok := obsolete[name]; ok {
			reason = "obsolete"
		} else if len(installed) == 0 {
			// Without extensions.json, only .obsolete is a reliable unused signal.
			continue
		}
		path := filepath.Join(extDir, name)
		items = append(items, UnusedItem{
			Kind:   "extension",
			Reason: reason,
			Name:   name,
			Path:   path,
			Size:   pathSize(path),
		})
	}
	return items, nil
}

func unusedVSIXCache(cacheDir string, installed, obsolete map[string]struct{}) ([]UnusedItem, error) {
	if !IsDirExists(cacheDir) {
		return nil, nil
	}
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return nil, err
	}
	var items []UnusedItem
	for _, entry := range entries {
		name := entry.Name()
		path := filepath.Join(cacheDir, name)
		if name == ".trash" && entry.IsDir() {
			trashItems, err := unusedTrash(path)
			if err != nil {
				return nil, err
			}
			items = append(items, trashItems...)
			continue
		}
		if entry.IsDir() {
			continue
		}
		if _, ok := installed[name]; ok {
			continue
		}
		reason := "unused"
		if _, ok := obsolete[name]; ok {
			reason = "obsolete"
		}
		items = append(items, UnusedItem{
			Kind:   "vsix",
			Reason: reason,
			Name:   name,
			Path:   path,
			Size:   pathSize(path),
		})
	}
	return items, nil
}

func unusedTrash(trashDir string) ([]UnusedItem, error) {
	entries, err := os.ReadDir(trashDir)
	if err != nil {
		return nil, err
	}
	var items []UnusedItem
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(trashDir, entry.Name())
		items = append(items, UnusedItem{
			Kind:   "trash",
			Reason: "unused",
			Name:   filepath.ToSlash(filepath.Join(".trash", entry.Name())),
			Path:   path,
			Size:   pathSize(path),
		})
	}
	return items, nil
}

func readInstalledExtensions(extDir string) (map[string]struct{}, error) {
	out := map[string]struct{}{}
	data, err := os.ReadFile(filepath.Join(extDir, extensionsJSON))
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, err
	}
	var list []installedExtension
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", filepath.Join(extDir, extensionsJSON), err)
	}
	for _, ext := range list {
		name := strings.TrimSpace(ext.RelativeLocation)
		if name == "" && ext.Identifier.ID != "" && ext.Version != "" {
			name = ext.Identifier.ID + "-" + ext.Version
		}
		if name != "" {
			out[name] = struct{}{}
		}
	}
	return out, nil
}

func readObsolete(extDir string) (map[string]struct{}, error) {
	out := map[string]struct{}{}
	data, err := os.ReadFile(filepath.Join(extDir, obsoleteFileName))
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return out, nil
	}
	var raw map[string]bool
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", filepath.Join(extDir, obsoleteFileName), err)
	}
	for name, marked := range raw {
		if marked {
			out[name] = struct{}{}
		}
	}
	return out, nil
}

// NukeUnused removes unused items. If names is empty, every unused item is removed.
func NukeUnused(installDir string, names []string) ([]UnusedItem, error) {
	items, err := FindUnusedExtensions(installDir)
	if err != nil {
		return nil, err
	}
	wanted := map[string]struct{}{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name != "" {
			wanted[name] = struct{}{}
		}
	}

	var removed []UnusedItem
	for _, item := range items {
		if len(wanted) > 0 {
			if _, ok := wanted[item.Name]; !ok {
				continue
			}
		}
		if err := os.RemoveAll(item.Path); err != nil {
			return removed, fmt.Errorf("error removing %s: %w", item.Path, err)
		}
		removed = append(removed, item)
		if item.Kind == "extension" {
			cachePath := filepath.Join(VSIXCacheDir(installDir), item.Name)
			_ = os.RemoveAll(cachePath)
		}
	}
	if len(wanted) > 0 && len(removed) == 0 {
		return nil, fmt.Errorf("no matching unused extensions")
	}
	if err := pruneObsolete(ExtensionsDir(installDir), removed); err != nil {
		return removed, err
	}
	return removed, nil
}

func pruneObsolete(extDir string, removed []UnusedItem) error {
	path := filepath.Join(extDir, obsoleteFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var raw map[string]bool
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	changed := false
	for _, item := range removed {
		if item.Kind != "extension" {
			continue
		}
		if _, ok := raw[item.Name]; ok {
			delete(raw, item.Name)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	out, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0644)
}

func pathSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	if !info.IsDir() {
		return info.Size()
	}
	var total int64
	_ = filepath.Walk(path, func(_ string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return nil
		}
		total += fi.Size()
		return nil
	})
	return total
}

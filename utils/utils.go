// Package utils provides utility functions for the VS Code installer
package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"updatevscode/config"
)

// IsWritable checks if a path is writable
func IsWritable(path string) bool {
	tmpFilePath := filepath.Join(path, ".tmp-check")
	file, err := os.Create(tmpFilePath)
	if err != nil {
		return false
	}
	_ = file.Close()
	_ = os.Remove(tmpFilePath)
	return true
}

// DirNotEmpty checks if a directory is not empty
func DirNotEmpty(path string) bool {
	files, err := os.ReadDir(path)
	return err == nil && len(files) > 0
}

// IsDirExists checks if a directory exists
func IsDirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// PathExists reports whether path exists.
func PathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func Log(message string) {
	if config.GlobalConfig.Verbose {
		fmt.Println(message)
	}
}

// VerifyDownloadedFile checks that a downloaded file exists and is not empty.
func VerifyDownloadedFile(filePath string) error {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("error checking downloaded file: %v", err)
	}
	if fileInfo.Size() == 0 {
		return fmt.Errorf("downloaded file is empty")
	}
	return nil
}

func closeFile(f *os.File) {
	if f == nil {
		return
	}
	if err := f.Close(); err != nil {
		fmt.Println("Error closing file:", err)
	}
}

func firstPathElem(name string) string {
	name = strings.TrimPrefix(filepath.ToSlash(name), "./")
	name = strings.TrimPrefix(name, "/")
	if name == "" {
		return ""
	}
	parts := strings.Split(name, "/")
	return parts[0]
}

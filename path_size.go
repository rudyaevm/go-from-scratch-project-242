package code

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// GetPathSize returns the size of a file or directory in the specified format.
func GetPathSize(path string, recursive, human, all bool) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}

	var size int64

	if !info.IsDir() {
		size = info.Size()
	} else {
		size, err = getDirectorySize(path, recursive, all)
		if err != nil {
			return "", err
		}
	}

	if human {
		return formatSize(size), nil
	}

	return fmt.Sprintf("%dB", size), nil
}

func getDirectorySize(path string, recursive, all bool) (int64, error) {
	var size int64

	err := filepath.WalkDir(path, func(currentPath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if currentPath == path {
			return nil
		}

		if !all && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if entry.IsDir() {
			if !recursive {
				return filepath.SkipDir
			}
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		size += info.Size()

		return nil
	})
	if err != nil {
		return 0, err
	}

	return size, nil
}

func formatSize(size int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}

	value := float64(size)
	unit := 0

	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}

	if unit == 0 {
		return fmt.Sprintf("%dB", size)
	}

	return fmt.Sprintf("%.1f%s", value, units[unit])
}

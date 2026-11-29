package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Sorter() {
	path, err := os.Getwd()
	if err != nil {
		return
	}
	fileList, err := os.ReadDir(path)
	if err != nil {
		return
	}
	exePath, err := os.Executable()
	for _, file := range fileList {
		//skipping directories
		if file.IsDir() {
			continue
		}
		//skipping this executable
		oldPath := filepath.Join(path, file.Name())
		if err == nil && oldPath == exePath {
			continue
		}
		//sanitizing extensions
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(file.Name()), "."))
		if ext == "" {
			ext = "other"
		}
		//creating it's dir
		targetDir := filepath.Join(path, ext)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			fmt.Printf("Failed to create folder %s: %v\n", ext, err)
			continue
		}
		newPath := filepath.Join(targetDir, file.Name())
		//checking if a file already exists
		// if it does - err == nil - file exists - skips moving
		_, err = os.Stat(newPath)
		if err == nil {
			fmt.Printf("Skipping %s: already exists in %s/\n", file.Name(), ext)
			continue
		}
		err = os.Rename(oldPath, newPath)
		if err != nil {
			continue
		}
	}
}

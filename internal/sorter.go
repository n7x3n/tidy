package internal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Sorter() {
	path, err := os.Getwd()
	if err != nil {
		fmt.Println("Error: couldn't get working directory")
		return
	}
	fileList, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("Error: couldn't read contents of working directory")
		return
	}
	exeInfo := getExeInfo()
	sorted := 0
	skipped := 0
	failed := 0
	for _, file := range fileList {
		//checking if a file is dir, symlink, executable or starts with .
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) {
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
			failed++
			continue
		}
		oldPath := filepath.Join(path, file.Name())
		newPath := filepath.Join(targetDir, file.Name())
		//checking if a file already exists
		// if it does - err == nil - file exists - skips moving
		_, err = os.Lstat(newPath)
		if err == nil {
			fmt.Printf("Skipping %s: already exists in %s/\n", file.Name(), ext)
			skipped++
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Printf("Error: failed to check %s: %v\n", newPath, err)
			failed++
			continue
		}
		err = os.Rename(oldPath, newPath)
		if err != nil {
			fmt.Printf("Error: failed to rename file %s\n", file.Name())
			failed++
			continue
		}
		sorted++
	}
	fmt.Printf("\033[32mSorted %v files\033[0m, \033[33mskipped %v files\033[0m, \033[31mfailed %v files\033[0m\n", sorted, skipped, failed)
}

package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func EmptyDirRemover(path string, dryRun bool) {
	fileList, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("Error: couldn't read contents of directory")
		return
	}
	if dryRun {
		fmt.Println("\033[4m\033[1mCleaner:\033[0m")
	}
	var deletedDirs []string
	for _, file := range fileList {
		if file.IsDir() {
			if file.Type()&os.ModeSymlink != 0 {
				continue
			}
			if strings.HasPrefix(file.Name(), ".") {
				continue
			}
			subPath := filepath.Join(path, file.Name())
			cleanSubDir(subPath, &deletedDirs, dryRun)
		}
	}
	for _, subPath := range deletedDirs {
		delDir, err := filepath.Rel(path, subPath)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
		fmt.Printf("%v\n", delDir)
	}
	if dryRun {
		fmt.Printf("Program would:\n\033[32mRemove %d directories\033[0m\n", len(deletedDirs))
		return
	}
	if len(deletedDirs) == 0 {
		fmt.Println("No empty directories found")
	} else {
		fmt.Printf("\033[32mRemoved %d directories\033[0m\n", len(deletedDirs))
	}
}

func cleanSubDir(path string, deletedDirs *[]string, dryRun bool) bool {
	fileList, err := os.ReadDir(path)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return false
	}
	remaining := 0
	for _, file := range fileList {
		if file.IsDir() {
			if file.Type()&os.ModeSymlink != 0 {
				remaining++
				continue
			}
			if strings.HasPrefix(file.Name(), ".") {
				remaining++
				continue
			}
			subPath := filepath.Join(path, file.Name())
			subDirdeleted := cleanSubDir(subPath, deletedDirs, dryRun)
			if !subDirdeleted {
				remaining++
			}
		} else {
			remaining++
		}
	}
	if remaining == 0 {
		if !dryRun {
			err := os.Remove(path)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				return false
			}
		}
		*deletedDirs = append(*deletedDirs, path)
	} else {
		return false
	}
	return true
}

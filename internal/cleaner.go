package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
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

func JunkCleaner(path string, dryRun bool) {
	fileList, err := os.ReadDir(path)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	var failed, skipped, removed int
	exeInfo := getExeInfo()
	for _, file := range fileList {
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) {
			continue
		}
		var isJunk bool
		fileMetadata, err := file.Info()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			failed++
			continue
		}
		ext := ExtensionSanitize(file)
		switch ext {
		case "crdownload", "part", "opdownload", "download":
			if time.Since(fileMetadata.ModTime()) >= 12*time.Hour {
				isJunk = true
			} else {
				skipped++
				continue
			}
		case "tmp":
			if time.Since(fileMetadata.ModTime()) >= 12*time.Hour {
				isJunk = true
			} else {
				skipped++
				continue
			}
		}
		if fileMetadata.Size() == 0 && !strings.EqualFold(file.Name(), "__init__.py") && time.Since(fileMetadata.ModTime()) >= 1*time.Hour {
			isJunk = true
		}

		if isJunk {
			if dryRun {
				fmt.Printf("Would remove: %v\n", file.Name())
				removed++
			} else {
				err := os.Remove(filepath.Join(path, file.Name()))
				if err != nil {
					failed++
					continue
				}
				removed++
			}
		} else {
			skipped++
		}
	}
	if dryRun {
		fmt.Printf("Program would:\n\033[32mRemove %v files\033[0m, \033[33mskip %v files\033[0m\n", removed, skipped)
		return
	}
	fmt.Printf("\033[32mRemoved %v files\033[0m, \033[33mskipped %v files\033[0m, \033[31mfailed %v files\033[0m\n", removed, skipped, failed)
}

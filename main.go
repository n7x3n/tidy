package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

func main() {
	if handleFlags() {
		return
	}
	fmt.Println("No flags passed. Exiting...")
}

func renamer() {
	path, err := os.Getwd()
	if err != nil {
		return
	}
	fileList, err := os.ReadDir(path)
	if err != nil {
		return
	}
	existing := make(map[string]bool)
	for _, entry := range fileList {
		existing[entry.Name()] = true
	}
	for _, file := range fileList {
		if file.IsDir() {
			continue
		}
		name := file.Name()
		lowerName := strings.ToLower(name)
		noSpaceName := strings.ReplaceAll(lowerName, " ", "-")
		for strings.Contains(noSpaceName, "--") {
			noSpaceName = strings.ReplaceAll(noSpaceName, "--", "-")
		}
		finalName := removeDiacritics(noSpaceName)
		oldPath := filepath.Join(path, name)
		newPath := filepath.Join(path, finalName)
		if oldPath == newPath {
			continue
		}
		if existing[finalName] {
			fmt.Println("Skipping file, file already exists with this name")
			continue
		}
		err = os.Rename(oldPath, newPath)
		if err != nil {
			fmt.Printf("Failed to rename: %s\n", name)
			continue
		}
		delete(existing, name)
		existing[finalName] = true
	}
	fmt.Println("Files has been successfully renamed")
}
func removeDiacritics(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	result, _, err := transform.String(t, s)
	if err != nil {
		fmt.Println("Error while removing diacritics")
		return s
	}
	return result
}

func sorter() {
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

func handleFlags() bool {
	renameFlag := flag.Bool("rename", false, "renames files in current dir")
	sortFlag := flag.Bool("sort", false, "sorts files in current dir to subdir based on file ext")
	flag.Parse()
	if *renameFlag {
		renamer()
		return true
	}
	if *sortFlag {
		sorter()
		return true
	}
	return false
}

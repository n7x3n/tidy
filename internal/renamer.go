package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

func Renamer() {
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

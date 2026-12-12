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

var specialLatinReplacer = strings.NewReplacer(
	"Đ", "D", "đ", "d",
	"Ł", "L", "ł", "l",
	"Ø", "O", "ø", "o",
	"Ŧ", "T", "ŧ", "t",
	"Þ", "Th", "þ", "th",
	"Ð", "D", "ð", "d",
	"Æ", "AE", "æ", "ae",
	"Œ", "OE", "œ", "oe",
	"ß", "ss", "ẞ", "SS",
)

func Renamer(dryRun bool, path string) {
	fileList, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("Error: couldn't read contents of working directory")
		return
	}
	existing := make(map[string]bool)
	for _, entry := range fileList {
		existing[entry.Name()] = true
	}
	exeInfo := getExeInfo()
	renamed := 0
	skipped := 0
	failed := 0
	if dryRun {
		fmt.Println("\033[4m\033[1mRenamer:\033[0m")
	}
	for _, file := range fileList {
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) {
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
			skipped++
			continue
		}
		if existing[finalName] {
			fmt.Printf("Skipping %s, %s already exists with this name\n", name, finalName)
			skipped++
			continue
		}
		if dryRun {
			fmt.Printf("%s -> %s\n", name, finalName)
			existing[finalName] = true
			renamed++
			continue
		}
		err = os.Rename(oldPath, newPath)
		if err != nil {
			fmt.Printf("Failed to rename %s: %v\n", name, err)
			failed++
			continue
		}
		delete(existing, name)
		existing[finalName] = true
		renamed++
	}
	if dryRun {
		fmt.Printf("Program would:\n\033[32mRename %v files\033[0m, \033[33mskip %v files\033[0m\n", renamed, skipped)
		return
	}
	fmt.Printf("\033[32mRenamed %v files\033[0m, \033[33mskipped %v files\033[0m, \033[31mfailed %v files\033[0m\n", renamed, skipped, failed)
}
func removeDiacritics(s string) string {
	replaced := specialLatinReplacer.Replace(s)
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	result, _, err := transform.String(t, replaced)
	if err != nil {
		fmt.Println("Error while removing diacritics")
		return s
	}
	return result
}

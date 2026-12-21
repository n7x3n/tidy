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

type RenameOptions struct {
	DryRun     bool
	Path       string
	ReplaceOld string
	ReplaceNew string
	Prefix     string
	Suffix     string
}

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

func Renamer(opts RenameOptions) {
	fileList, err := os.ReadDir(opts.Path)
	if err != nil {
		fmt.Println("Error: couldn't read contents of directory")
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
	if opts.DryRun {
		fmt.Println("\033[4m\033[1mRenamer:\033[0m")
	}
	hasModifiers := opts.ReplaceOld != "" || opts.Prefix != "" || opts.Suffix != ""
	for _, file := range fileList {
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) {
			continue
		}
		name := file.Name()
		var finalName string
		if !hasModifiers {
			lowerName := strings.ToLower(name)
			noSpaceName := strings.ReplaceAll(lowerName, " ", "-")
			for strings.Contains(noSpaceName, "--") {
				noSpaceName = strings.ReplaceAll(noSpaceName, "--", "-")
			}
			finalName = removeDiacritics(noSpaceName)
		} else {
			finalName = name
			if opts.ReplaceOld != "" {
				finalName, err = stringReplacer(finalName, opts.ReplaceOld, opts.ReplaceNew)
				if err != nil {
					skipped++
					continue
				}
			}
			if opts.Prefix != "" {
				finalName = prefixAdder(finalName, opts.Prefix)
			}
			if opts.Suffix != "" {
				finalName = suffixAdder(finalName, opts.Suffix)
			}
		}
		oldPath := filepath.Join(opts.Path, name)
		newPath := filepath.Join(opts.Path, finalName)
		if oldPath == newPath {
			skipped++
			continue
		}
		if existing[finalName] {
			fmt.Printf("Skipping %s, %s already exists with this name\n", name, finalName)
			skipped++
			continue
		}
		if opts.DryRun {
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
	if opts.DryRun {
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

func stringReplacer(name, oldStr, newStr string) (string, error) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	newBase := strings.ReplaceAll(base, oldStr, newStr)
	if newBase == "" {
		return name, fmt.Errorf("Error: remaining name is empty")
	}
	return newBase + ext, nil
}
func prefixAdder(name, prefix string) string {
	if strings.HasSuffix(prefix, "_") || strings.HasSuffix(prefix, "-") || strings.HasSuffix(prefix, " ") {
		return prefix + name
	}
	return prefix + "-" + name
}
func suffixAdder(name, suffix string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if strings.HasPrefix(suffix, " ") || strings.HasPrefix(suffix, "-") || strings.HasPrefix(suffix, "_") {
		return base + suffix + ext
	}
	return base + "-" + suffix + ext
}

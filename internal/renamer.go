package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
	Number     bool
	DatePrefix bool
	Style      string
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
	fileSlice := countFiles(fileList, exeInfo)
	if len(fileSlice) == 0 {
		fmt.Println("No files to rename")
		return
	}
	hasModifiers := opts.ReplaceOld != "" || opts.Prefix != "" || opts.Suffix != "" || opts.Number || opts.DatePrefix
	counter := 1
	digits := len(strconv.Itoa(len(fileSlice)))
	if digits < 2 {
		digits = 2
	}
	for _, file := range fileSlice {
		name := file.Name()
		var finalName string
		if !hasModifiers {
			finalName, err = normalizeName(name, opts.Style)
			if err != nil {
				fmt.Println(err)
				skipped++
				continue
			}
		} else {
			finalName = name
			if opts.ReplaceOld != "" {
				finalName, err = stringReplacer(finalName, opts.ReplaceOld, opts.ReplaceNew)
				if err != nil {
					skipped++
					continue
				}
			}
			if opts.Number {
				finalName = addnumbering(finalName, counter, digits)
				counter++
			}
			if opts.DatePrefix {
				finalName, err = addDatePrefix(finalName, file)
				if err != nil {
					fmt.Println(err)
					failed++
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
func addnumbering(name string, counter, digits int) string {
	return fmt.Sprintf("%0*d-%s", digits, counter, name)
}
func countFiles(originalSlice []os.DirEntry, exeInfo os.FileInfo) []os.DirEntry {
	var sliceOfFiles []os.DirEntry
	for _, item := range originalSlice {
		if shouldSkipEntry(item) || isCurrentExecutable(item, exeInfo) {
			continue
		}
		sliceOfFiles = append(sliceOfFiles, item)
	}
	return sliceOfFiles
}
func suffixAdder(name, suffix string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if strings.HasPrefix(suffix, " ") || strings.HasPrefix(suffix, "-") || strings.HasPrefix(suffix, "_") {
		return base + suffix + ext
	}
	return base + "-" + suffix + ext
}

func addDatePrefix(name string, file os.DirEntry) (string, error) {
	fileInfo, err := file.Info()
	if err != nil {
		return name, err
	}
	date := fileInfo.ModTime().Format("2006-01-02")
	return date + "-" + name, nil
}

func normalizeName(name, style string) (string, error) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	ext = strings.ToLower(ext)
	cleanBase := strings.ToLower(removeDiacritics(base))
	words := strings.FieldsFunc(cleanBase, func(r rune) bool { return r == ' ' || r == '-' || r == '_' })
	if len(words) == 0 {
		return "", fmt.Errorf("Error: filename %s contains no words", name)
	}
	switch style {
	case "snake":
		return strings.Join(words, "_") + ext, nil
	case "camel":
		for i, word := range words[1:] {
			r := []rune(word)
			r[0] = unicode.ToUpper(r[0])
			words[i+1] = string(r)
		}
		return strings.Join(words, "") + ext, nil
	default:
		//kebab case
		return strings.Join(words, "-") + ext, nil
	}
}

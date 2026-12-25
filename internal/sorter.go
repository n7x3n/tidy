package internal

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

//go:embed categories.json
var categoriesJSON []byte

func Sorter(dryRun bool, path string, sortMode string) {
	fileList, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("Error: couldn't read contents of directory")
		return
	}
	exeInfo := getExeInfo()
	sorted := 0
	skipped := 0
	failed := 0
	if dryRun {
		fmt.Println("\033[4m\033[1mSorter:\033[0m")
	}
	var categoryMap map[string]string
	if sortMode == "category" {
		categoryMap, err = loadCategories()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
	}
	var prefixCounts map[string]int
	if sortMode == "prefix" {
		prefixCounts = countPrefixes(fileList, exeInfo)
	}
	//countPrefixes
	for _, file := range fileList {
		//checking if a file is dir, symlink, executable or starts with .
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) {
			continue
		}
		var dir string
		switch sortMode {
		case "ext":
			dir = ExtensionSanitize(file)
		case "date":
			dir, err = sortByDate(file)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				failed++
				continue
			}
		case "size":
			dir, err = sortBySize(file)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				failed++
				continue
			}
		case "prefix":
			prefix := extractPrefix(file)
			if prefixCounts[prefix] < 2 {
				skipped++
				continue
			}
			dir = prefix
		case "year":
			fileInfo, err := file.Info()
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				failed++
				continue
			}
			dir = fileInfo.ModTime().Format("2006")
		case "first-letter":
			base := strings.ToLower(removeDiacritics(file.Name()))
			r := []rune(base)
			if len(r) > 0 && unicode.IsLetter(r[0]) || unicode.IsDigit(r[0]) {
				dir = string(r[0])
			} else {
				dir = "other"
			}
		default:
			dir = sortByCategory(file, categoryMap)
		}
		//creates target directory
		targetDir := filepath.Join(path, dir)
		//creates old, existing path
		oldPath := filepath.Join(path, file.Name())
		//creates new path, where the file should move
		newPath := filepath.Join(targetDir, file.Name())
		//checking if a file already exists
		// if it does - err == nil - file exists - skips moving
		_, err = os.Lstat(newPath)
		if err == nil {
			fmt.Printf("Skipping %s: already exists in %s/\n", file.Name(), dir)
			skipped++
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Printf("Error: failed to check %s: %v\n", newPath, err)
			failed++
			continue
		}
		if dryRun {
			shortPath := filepath.Join(dir, file.Name())
			fmt.Printf("%s -> %s\n", file.Name(), shortPath)
			sorted++
			continue
		}
		//creating it's dir
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			fmt.Printf("Failed to create folder %s: %v\n", dir, err)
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
	if dryRun {
		fmt.Printf("Program would:\n\033[32mSort %v files\033[0m, \033[33mskip %v files\033[0m\n", sorted, skipped)
		return
	}
	fmt.Printf("\033[32mSorted %v files\033[0m, \033[33mskipped %v files\033[0m, \033[31mfailed %v files\033[0m\n", sorted, skipped, failed)
}
func ExtensionSanitize(file os.DirEntry) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(file.Name()), "."))
	if ext == "" {
		ext = "other"
	}
	return ext
}

// helpers for sorting by category
func sortByCategory(file os.DirEntry, categoryMap map[string]string) string {
	ext := ExtensionSanitize(file)
	val, ok := categoryMap[ext]
	if ok {
		return val
	} else {
		return "other"
	}

}
func loadCategories() (map[string]string, error) {
	var grouped map[string][]string
	err := json.Unmarshal(categoriesJSON, &grouped)
	if err != nil {
		fmt.Println("Error: loading categories has failed")
		return nil, err
	}
	categories := make(map[string]string)
	for category, exts := range grouped {
		for _, ext := range exts {
			categories[strings.ToLower(ext)] = category
		}
	}
	return categories, nil
}

func sortByDate(file os.DirEntry) (string, error) {
	fileData, err := file.Info()
	if err != nil {
		return "", err
	}
	return fileData.ModTime().Format("2006-01"), nil
}
func sortBySize(file os.DirEntry) (string, error) {
	fileData, err := file.Info()
	if err != nil {
		return "", err
	}
	//if bigger than 1 GB
	if fileData.Size() >= 1024*1024*1024 {
		return "large", nil
	} else
	//if bigger than 100 MB
	if fileData.Size() >= 1024*1024*100 {
		return "medium", nil
	} else
	//if bigger than 1 MB
	if fileData.Size() >= 1024*1024 {
		return "small", nil
	}
	//if smaller than 1 MB
	return "tiny", nil
}

func extractPrefix(file os.DirEntry) string {
	name := strings.TrimSuffix(file.Name(), filepath.Ext(file.Name()))
	prefixCount := strings.IndexAny(name, "-_ ")
	if prefixCount <= 0 {
		return ""
	}
	prefix := name[:prefixCount]
	return strings.ToLower(prefix)
}
func countPrefixes(filelist []os.DirEntry, exeInfo os.FileInfo) map[string]int {
	counts := make(map[string]int)
	for _, file := range filelist {
		//if there is a directory that isn't dotted
		//it could be a dir from an already used prefix
		//adds one
		if file.IsDir() && !strings.HasPrefix(file.Name(), ".") {
			counts[strings.ToLower(file.Name())]++
			continue
		}
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) {
			continue
		}
		prefix := extractPrefix(file)
		if prefix != "" {
			counts[prefix]++
		}
	}
	return counts
}

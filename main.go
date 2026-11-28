package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var fileList []string

func main() {
	if HandleFlags() {
		return
	}
}

func HandleFlags() bool {
	renameFlag := flag.Bool("rename", false, "rename files")
	sortFlag := flag.Bool("sort", false, "sort files")
	flag.Parse()
	if *renameFlag {
		renamer()
		return true
	}
	if *sortFlag {
		//
		return true
	}
	return false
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
	fmt.Println(fileList)
	for _, file := range fileList {
		name := file.Name()
		lowerName := strings.ToLower(name)
		noSpaceName := strings.ReplaceAll(lowerName, " ", "-")
		finalName := removeDiacritics(noSpaceName)
		oldPath := fmt.Sprintf("%s/%s", path, name)
		newPath := fmt.Sprintf("%s/%s", path, finalName)
		os.Rename(oldPath, newPath)
		fmt.Printf("File %s has been successfully renamed to: %s\n", name, noSpaceName)
	}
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

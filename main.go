package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/n7x3n/tidy/internal"
	"github.com/n7x3n/tidy/internal/docs"
	"github.com/n7x3n/tidy/internal/selfmanage"
)

func main() {
	selfmanage.WinOldPurger()
	if handleFlags() {
		return
	}
	fmt.Println("No flags passed. Exiting...")
}

func handleFlags() bool {
	renameFlag := flag.Bool("rename", false, "renames files in current dir")
	sortFlag := flag.Bool("sort", false, "sorts files into directories (default: by category)")
	docsFlag := flag.Bool("docs", false, "prints help docs to the screen")
	versionFlag := flag.Bool("version", false, "prints version of tidy")
	updateFlag := flag.Bool("update", false, "Updates tidy to newest version")
	archiveFlag := flag.Bool("archive", false, "archives files older than 4 months into zip")
	allFlag := flag.Bool("all", false, "Runs rename, archive and sort at once")
	monthsFlag := flag.Int("months", 4, "argument for archiver")
	dryRunFlag := flag.Bool("dry-run", false, "runs program without execution")
	dirFlag := flag.String("dir", ".", "target directory")
	sortByExtFlag := flag.Bool("by-ext", false, "Sort files by file extension")
	sortByDateFlag := flag.Bool("by-date", false, "Sorts files into year/month categories")
	sortBySizeFlag := flag.Bool("by-size", false, "sorts files by size")
	sortByPrefixflag := flag.Bool("by-prefix", false, "sorts files by prefix")
	flag.Parse()
	if *versionFlag {
		selfmanage.Showversion()
		selfmanage.NewVersionChecker()
		return true
	}
	if *updateFlag {
		if selfmanage.UpdateCheck() {
			return true
		}
	}
	if *docsFlag {
		docs.PrintDocs()
		selfmanage.NewVersionChecker()
		return true
	}
	sortMode, err := getSortMode(*sortByExtFlag, *sortByDateFlag, *sortBySizeFlag, *sortByPrefixflag)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return true
	}
	path, err := getDir(*dirFlag)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		return true
	}
	if *allFlag {
		internal.Renamer(*dryRunFlag, path)
		internal.Archiver(*monthsFlag, *dryRunFlag, path)
		internal.Sorter(*dryRunFlag, path, sortMode)
		return true
	}
	var ran bool
	if *renameFlag {
		internal.Renamer(*dryRunFlag, path)
		ran = true
	}
	if *archiveFlag {
		internal.Archiver(*monthsFlag, *dryRunFlag, path)
		ran = true
	}
	if *sortFlag {
		internal.Sorter(*dryRunFlag, path, sortMode)
		ran = true
	}
	if ran == true {
		return true
	}
	return false
}

func getDir(path string) (filePath string, err error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("no path passed")
	}
	absDir, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	realDir, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(realDir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("passed path %s is a path for file", realDir)
	}
	return realDir, nil
}

func getSortMode(byExt, byDate, bySize, byPrefix bool) (string, error) {
	count := 0
	mode := "category"
	if byExt {
		mode = "ext"
		count++
	}
	if byDate {
		mode = "date"
		count++
	}
	if bySize {
		mode = "size"
		count++
	}
	if byPrefix {
		mode = "prefix"
		count++
	}
	if count > 1 {
		return mode, fmt.Errorf("2 or more sort modes passed")
	}
	return mode, nil
}

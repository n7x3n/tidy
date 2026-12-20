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
	handleArgs()
}

func handleArgs() {
	if len(os.Args) < 2 {
		fmt.Println("No command passed. Run 'tidy docs' for help")
		return
	}
	switch os.Args[1] {
	case "rename":
		fs := flag.NewFlagSet("rename", flag.ExitOnError)
		dryRunFlag := fs.Bool("dry-run", false, "preview without modifying files")
		dirFlag := fs.String("dir", ".", "target directory")
		replacerFlag := fs.String("replace", "", "replaces old string with new one (old:new)")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			return
		}
		opts := internal.RenameOptions{
			DryRun: *dryRunFlag,
			Path:   path,
		}
		if *replacerFlag != "" {
			oldStr, newStr, found := strings.Cut(*replacerFlag, ":")
			if !found || oldStr == "" {
				fmt.Println("Error: --replace must be in format old:new")
				return
			}
			if strings.ContainsAny(newStr, "/\\") {
				fmt.Printf("Error: new string %s contains slashes\n", newStr)
				return
			}
			opts.ReplaceOld = oldStr
			opts.ReplaceNew = newStr
		}
		internal.Renamer(opts)
	case "sort":
		fs := flag.NewFlagSet("sort", flag.ExitOnError)
		dryRunFlag := fs.Bool("dry-run", false, "runs program without execution")
		dirFlag := fs.String("dir", ".", "target directory")
		sortByExtFlag := fs.Bool("by-ext", false, "Sort files by file extension")
		sortByDateFlag := fs.Bool("by-date", false, "Sorts files into year/month categories")
		sortBySizeFlag := fs.Bool("by-size", false, "sorts files by size")
		sortByPrefixflag := fs.Bool("by-prefix", false, "sorts files by prefix")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			return
		}
		sortMode, err := getSortMode(*sortByExtFlag, *sortByDateFlag, *sortBySizeFlag, *sortByPrefixflag)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		internal.Sorter(*dryRunFlag, path, sortMode)
	case "archive":
		fs := flag.NewFlagSet("archive", flag.ExitOnError)
		monthsFlag := fs.Int("months", 4, "argument for archiver")
		dryRunFlag := fs.Bool("dry-run", false, "runs program without execution")
		dirFlag := fs.String("dir", ".", "target directory")
		keepFlag := fs.Bool("keep", false, "keeps archived files")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			return
		}
		internal.Archiver(*monthsFlag, *dryRunFlag, path, *keepFlag)
	case "all":
		fs := flag.NewFlagSet("all", flag.ExitOnError)
		dryRunFlag := fs.Bool("dry-run", false, "runs program without execution")
		dirFlag := fs.String("dir", ".", "target directory")
		monthsFlag := fs.Int("months", 4, "argument for archiver")
		sortByExtFlag := fs.Bool("by-ext", false, "Sort files by file extension")
		sortByDateFlag := fs.Bool("by-date", false, "Sorts files into year/month categories")
		sortBySizeFlag := fs.Bool("by-size", false, "sorts files by size")
		sortByPrefixflag := fs.Bool("by-prefix", false, "sorts files by prefix")
		keepFlag := fs.Bool("keep", false, "keeps archived files")
		replacerFlag := fs.String("replace", "", "replaces old string with new one (old:new)")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			return
		}
		sortMode, err := getSortMode(*sortByExtFlag, *sortByDateFlag, *sortBySizeFlag, *sortByPrefixflag)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		opts := internal.RenameOptions{
			DryRun: *dryRunFlag,
			Path:   path,
		}
		if *replacerFlag != "" {
			oldStr, newStr, found := strings.Cut(*replacerFlag, ":")
			if !found || oldStr == "" {
				fmt.Println("Error: --replace must be in format old:new")
				return
			}
			if strings.ContainsAny(newStr, "/\\") {
				fmt.Printf("Error: new string %s contains slashes\n", newStr)
				return
			}
			opts.ReplaceOld = oldStr
			opts.ReplaceNew = newStr
		}
		internal.Renamer(opts)
		internal.Archiver(*monthsFlag, *dryRunFlag, path, *keepFlag)
		internal.Sorter(*dryRunFlag, path, sortMode)
	case "clean-empty":
		fs := flag.NewFlagSet("clean-empty", flag.ExitOnError)
		dryRunFlag := fs.Bool("dry-run", false, "runs program without execution")
		dirFlag := fs.String("dir", ".", "target directory")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		internal.EmptyDirRemover(path, *dryRunFlag)
	case "clean-junk":
		fs := flag.NewFlagSet("clean-junk", flag.ExitOnError)
		dryRunFlag := fs.Bool("dry-run", false, "runs program without execution")
		dirFlag := fs.String("dir", ".", "target directory")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		internal.JunkCleaner(path, *dryRunFlag)
	case "docs":
		docs.PrintDocs()
		selfmanage.NewVersionChecker()
	case "update":
		selfmanage.UpdateCheck()
	case "--version", "-version", "-v":
		selfmanage.Showversion()
		selfmanage.NewVersionChecker()
	default:
		fmt.Printf("Unknown command: %s\nRun 'tidy docs' for help\n", os.Args[1])
	}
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

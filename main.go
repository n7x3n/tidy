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
		prefixFlag := fs.String("add-prefix", "", "adds prefix to filename")
		suffixFlag := fs.String("add-suffix", "", "adds suffix to the file")
		numberFlag := fs.Bool("number", false, "Numbers files")
		datePrefixFlag := fs.Bool("date-prefix", false, "adds date as a prefix")
		styleFlag := fs.String("style", "kebab", "switches between camel, snake and kebab case")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			return
		}
		opts := internal.RenameOptions{
			DryRun:     *dryRunFlag,
			Path:       path,
			Number:     *numberFlag,
			DatePrefix: *datePrefixFlag,
		}
		opts, err = renamerModifierChecker(*replacerFlag, *prefixFlag, *suffixFlag, *styleFlag, opts)
		if err != nil {
			fmt.Println(err)
			return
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
		sortByYearFlag := fs.Bool("by-year", false, "sorts files by year (2006/, 2022/..)")
		sortByFirstLetterFlag := fs.Bool("by-first-letter", false, "sorts files by their initial character")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			return
		}
		sortMode, err := getSortMode(*sortByExtFlag, *sortByDateFlag, *sortBySizeFlag, *sortByPrefixflag, *sortByYearFlag, *sortByFirstLetterFlag)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		internal.Sorter(*dryRunFlag, path, sortMode)
	case "archive":
		fs := flag.NewFlagSet("archive", flag.ExitOnError)
		yearsFlag := fs.Int("years", 0, "sets age of archived files")
		monthsFlag := fs.Int("months", 0, "sets age of archived files")
		daysflag := fs.Int("days", 0, "sets age of archived files")
		dryRunFlag := fs.Bool("dry-run", false, "runs program without execution")
		dirFlag := fs.String("dir", ".", "target directory")
		keepFlag := fs.Bool("keep", false, "keeps archived files")
		formatFlag := fs.String("format", "zip", "switches between zip, tar and tar.gz archives")
		outputFlag := fs.String("output", "", "sets name for archive")
		fs.Parse(os.Args[2:])
		archiveFormat := "zip"
		if *formatFlag != "" {
			f := strings.ToLower(*formatFlag)
			if f != "zip" && f != "tar" && f != "tar.gz" {
				fmt.Printf("Error: wrong archive name passed: %s\n", *formatFlag)
				return
			}
			archiveFormat = f
		}
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			return
		}
		archOpts := internal.ArchiveOptions{
			Years:     *yearsFlag,
			Months:    *monthsFlag,
			Days:      *daysflag,
			Path:      path,
			DryRun:    *dryRunFlag,
			KeepFiles: *keepFlag,
			Format:    archiveFormat,
			Output:    *outputFlag,
		}
		internal.Archiver(archOpts)
	case "all":
		fs := flag.NewFlagSet("all", flag.ExitOnError)
		dryRunFlag := fs.Bool("dry-run", false, "runs program without execution")
		dirFlag := fs.String("dir", ".", "target directory")
		yearsFlag := fs.Int("years", 0, "sets age of archived files")
		monthsFlag := fs.Int("months", 0, "sets age of archived files")
		daysflag := fs.Int("days", 0, "sets age of archived files")
		sortByExtFlag := fs.Bool("by-ext", false, "Sort files by file extension")
		sortByDateFlag := fs.Bool("by-date", false, "Sorts files into year/month categories")
		sortBySizeFlag := fs.Bool("by-size", false, "sorts files by size")
		sortByPrefixflag := fs.Bool("by-prefix", false, "sorts files by prefix")
		sortByYearFlag := fs.Bool("by-year", false, "sorts files by year (2006/, 2022/..)")
		sortByFirstLetterFlag := fs.Bool("by-first-letter", false, "sorts files by their initial character")
		keepFlag := fs.Bool("keep", false, "keeps archived files")
		replacerFlag := fs.String("replace", "", "replaces old string with new one (old:new)")
		prefixFlag := fs.String("add-prefix", "", "adds prefix to filename")
		suffixFlag := fs.String("add-suffix", "", "adds suffix to the file")
		formatFlag := fs.String("format", "", "switches between zip, tar and tar.gz archives")
		numberFlag := fs.Bool("number", false, "Numbers files")
		datePrefixFlag := fs.Bool("date-prefix", false, "adds date as a prefix")
		styleFlag := fs.String("style", "kebab", "switches between camel, snake and kebab case")
		outputFlag := fs.String("output", "", "sets name for archive")
		fs.Parse(os.Args[2:])
		archiveFormat := "zip"
		if *formatFlag != "" {
			f := strings.ToLower(*formatFlag)
			if f != "zip" && f != "tar" && f != "tar.gz" {
				fmt.Printf("Error: wrong archive name passed: %s\n", *formatFlag)
				return
			}
			archiveFormat = f
		}
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
			return
		}
		sortMode, err := getSortMode(*sortByExtFlag, *sortByDateFlag, *sortBySizeFlag, *sortByPrefixflag, *sortByYearFlag, *sortByFirstLetterFlag)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		opts := internal.RenameOptions{
			DryRun:     *dryRunFlag,
			Path:       path,
			Number:     *numberFlag,
			DatePrefix: *datePrefixFlag,
		}
		opts, err = renamerModifierChecker(*replacerFlag, *prefixFlag, *suffixFlag, *styleFlag, opts)
		if err != nil {
			fmt.Println(err)
			return
		}
		archOpts := internal.ArchiveOptions{
			Years:     *yearsFlag,
			Months:    *monthsFlag,
			Days:      *daysflag,
			Path:      path,
			DryRun:    *dryRunFlag,
			KeepFiles: *keepFlag,
			Format:    archiveFormat,
			Output:    *outputFlag,
		}
		internal.Renamer(opts)
		internal.Archiver(archOpts)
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
	case "dedupe":
		fs := flag.NewFlagSet("dedupe", flag.ExitOnError)
		dryRunFlag := fs.Bool("dry-run", false, "runs program without execution")
		dirFlag := fs.String("dir", ".", "target directory")
		preferFlag := fs.String("prefer", "", "preferred file to keep (oldest/newest/shortest)")
		fs.Parse(os.Args[2:])
		path, err := getDir(*dirFlag)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		mode, err := getPreferMode(*preferFlag)
		if err != nil {
			fmt.Println(err)
			return
		}
		dedupeOpts := internal.DedupeOptions{
			DryRun: *dryRunFlag,
			Path:   path,
			Prefer: mode,
		}
		internal.Deduper(dedupeOpts)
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

func getSortMode(byExt, byDate, bySize, byPrefix, byYear, byFirstLetter bool) (string, error) {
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
	if byYear {
		mode = "year"
		count++
	}
	if byFirstLetter {
		mode = "first-letter"
		count++
	}
	if count > 1 {
		return mode, fmt.Errorf("2 or more sort modes passed")
	}
	return mode, nil
}

func renamerModifierChecker(replacer, prefix, suffix, style string, opts internal.RenameOptions) (internal.RenameOptions, error) {
	illegalChars := `/\:*?"<>|`
	if replacer != "" {
		oldStr, newStr, found := strings.Cut(replacer, ":")
		if !found || oldStr == "" {
			return opts, fmt.Errorf("Error: --replace must be in format old:new")
		}
		if strings.ContainsAny(newStr, illegalChars) {
			return opts, fmt.Errorf("Error: replacer contains illegal characters")
		}
		opts.ReplaceOld = oldStr
		opts.ReplaceNew = newStr
	}
	if prefix != "" {
		if strings.TrimSpace(prefix) == "" || strings.HasPrefix(prefix, ".") {
			return opts, fmt.Errorf("Error: illegal prefix")
		}
		if strings.ContainsAny(prefix, illegalChars) {
			return opts, fmt.Errorf("Error: prefix contains illegal characters")
		}
		opts.Prefix = prefix
	}
	if suffix != "" {
		if strings.TrimSpace(suffix) == "" || strings.HasSuffix(suffix, " ") || strings.HasSuffix(suffix, ".") {
			return opts, fmt.Errorf("Error: illegal suffix")
		}
		if strings.ContainsAny(suffix, illegalChars) {
			return opts, fmt.Errorf("Error: suffix contains illegal chars")
		}
		opts.Suffix = suffix
	}
	if style != "kebab" {
		style = strings.ToLower(strings.TrimSpace(style))
		if style != "kebab" && style != "snake" && style != "camel" {
			return opts, fmt.Errorf("Unknown style: only kebab, snake and camel are accepted")
		}
		opts.Style = style
	}
	return opts, nil
}

func getPreferMode(preferMode string) (string, error) {
	mode := strings.ToLower(preferMode)
	if preferMode == "" {
		mode = "shortest"
	}
	if mode == "oldest" || mode == "shortest" || mode == "newest" || mode == "longest" {
		return mode, nil
	} else {
		return "", fmt.Errorf("Error: invalid preferMode")
	}
}

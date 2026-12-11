package main

import (
	"flag"
	"fmt"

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
	sortFlag := flag.Bool("sort", false, "sorts files in current dir to subdir based on file ext")
	docsFlag := flag.Bool("docs", false, "prints help docs to the screen")
	versionFlag := flag.Bool("version", false, "prints version of tidy")
	updateFlag := flag.Bool("update", false, "Updates tidy to newest version")
	archiveFlag := flag.Bool("archive", false, "archives files older than 4 months into zip")
	allFlag := flag.Bool("all", false, "Runs rename, archive and sort at once")
	monthsFlag := flag.Int("months", 4, "argument for archiver")
	dryRunFlag := flag.Bool("dry-run", false, "runs program without execution")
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
	if *allFlag {
		internal.Renamer(*dryRunFlag)
		internal.Archiver(*monthsFlag, *dryRunFlag)
		internal.Sorter(*dryRunFlag)
		return true
	}
	var ran bool
	if *renameFlag {
		internal.Renamer(*dryRunFlag)
		ran = true
	}
	if *archiveFlag {
		internal.Archiver(*monthsFlag, *dryRunFlag)
		ran = true
	}
	if *sortFlag {
		internal.Sorter(*dryRunFlag)
		ran = true
	}
	if ran == true {
		return true
	}
	return false
}

package main

import (
	"flag"
	"fmt"

	"github.com/n7x3n/tidy/internal"
	"github.com/n7x3n/tidy/internal/docs"
	"github.com/n7x3n/tidy/internal/selfmanage"
)

func main() {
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
	flag.Parse()
	if *renameFlag {
		internal.Renamer()
		selfmanage.NewVersionChecker()
		return true
	}
	if *sortFlag {
		internal.Sorter()
		selfmanage.NewVersionChecker()
		return true
	}
	if *docsFlag {
		docs.PrintDocs()
		selfmanage.NewVersionChecker()
		return true
	}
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
	return false
}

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
	flag.Parse()
	if *renameFlag {
		internal.Renamer()
		return true
	}
	if *sortFlag {
		internal.Sorter()
		return true
	}
	if *docsFlag {
		docs.PrintDocs()
		return true
	}
	if *versionFlag {
		selfmanage.Showversion()
		return true
	}
	return false
}

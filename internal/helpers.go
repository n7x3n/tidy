package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func getExeInfo() os.FileInfo {
	exePath, err := os.Executable()
	if err != nil {
		return nil
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	info, err := os.Stat(exePath)
	if err != nil {
		return nil
	}
	return info
}

func isCurrentExecutable(entry os.DirEntry, exeInfo os.FileInfo) bool {
	if exeInfo == nil {
		return false
	}
	info, err := entry.Info()
	if err != nil {
		return false
	}
	return os.SameFile(exeInfo, info)
}
func shouldSkipEntry(entry os.DirEntry) bool {
	if entry.IsDir() {
		return true
	}
	if entry.Type()&os.ModeSymlink != 0 {
		return true
	}
	if strings.HasPrefix(entry.Name(), ".") {
		return true
	}
	return false
}

func isArchive(file os.DirEntry) bool {
	if strings.EqualFold(".zip", filepath.Ext(file.Name())) {
		return true
	}
	if strings.EqualFold(".tar", filepath.Ext(file.Name())) {
		return true
	}
	if strings.EqualFold(".gz", filepath.Ext(file.Name())) {
		return true
	}
	if strings.EqualFold(".7z", filepath.Ext(file.Name())) {
		return true
	}
	if strings.EqualFold(".rar", filepath.Ext(file.Name())) {
		return true
	}
	return false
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

func progressBar(label string, done, total int) {
	if total <= 0 {
		return
	}
	/*if done == total {
		fmt.Print("\r\033[K")
		return
	}*/
	barWidth := 20
	filled := done * barWidth / total
	empty := barWidth - filled
	fmt.Printf("\r%s (%v%v) [%v/%v]", label, strings.Repeat("#", filled), strings.Repeat("-", empty), done, total)
}

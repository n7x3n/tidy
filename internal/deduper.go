package internal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type DedupeOptions struct {
	DryRun bool
	Path   string
}

func Deduper(opts DedupeOptions) {
	fileList, err := os.ReadDir(opts.Path)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	exeInfo := getExeInfo()
	deduped := 0
	//skipped := 0
	failed := 0
	if opts.DryRun {
		fmt.Println("\033[4m\033[1mDeduplicator:\033[0m")
	}
	fileSlice := countFiles(fileList, exeInfo)
	bySize := make(map[int64][]string)
	for _, file := range fileSlice {
		name := file.Name()
		fileInfo, err := file.Info()
		if err != nil {
			failed++
			continue
		}
		size := fileInfo.Size()
		if size == 0 {
			continue
		}
		bySize[size] = append(bySize[size], name)
	}
	var candidates []string
	for _, files := range bySize {
		if len(files) >= 2 {
			candidates = append(candidates, files...)
		}
	}
	if len(candidates) < 2 {
		fmt.Println("No duplicates found")
		return
	}
	var partialCandidates []string
	byPartial := make(map[string][]string)
	//partial hashing
	for _, file := range candidates {
		path := filepath.Join(opts.Path, file)
		h, err := hashFile(path, true)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			failed++
			continue
		}
		byPartial[h] = append(byPartial[h], file)
	}
	for _, files := range byPartial {
		if len(files) >= 2 {
			partialCandidates = append(partialCandidates, files...)
		}
	}
	if len(partialCandidates) < 2 {
		fmt.Println("No duplicates found")
		return
	}
	byFullHash := make(map[string][]string)
	//full hashing
	progressBar("Hashing", 0, len(partialCandidates))
	for i, file := range partialCandidates {
		path := filepath.Join(opts.Path, file)
		h, err := hashFile(path, false)
		if err != nil {
			fmt.Printf("\r\033[KError: %v\n", err)
			failed++
			continue
		}
		byFullHash[h] = append(byFullHash[h], file)
		progressBar("Hashing", i+1, len(partialCandidates))
	}
	//clear progressBar
	fmt.Print("\r\033[K")
	for _, group := range byFullHash {
		if len(group) < 2 {
			continue
		}
		keep := group[0]
		//looking for shortest name
		for _, name := range group[1:] {
			if len(name) < len(keep) || (len(name) == len(keep) && name < keep) {
				keep = name
			}
		}
		//removing duplicates
		for _, name := range group {
			if name == keep {
				continue
			}
			if opts.DryRun {
				fmt.Printf("Would delete %s (duplicate of %s)\n", name, keep)
				deduped++
				continue
			}
			err := os.Remove(filepath.Join(opts.Path, name))
			if err != nil {
				fmt.Printf("Failed to delete %s: %v\n", name, err)
				failed++
				continue
			}
			deduped++
		}
	}
	if deduped == 0 && failed == 0 {
		fmt.Println("No duplicates found")
		return
	}
	if opts.DryRun {
		fmt.Printf("Program would:\n\033[32mDelete %d duplicates\033[0m, \033[31mfail %d\033[0m\n",
			deduped, failed)
		return
	}
	fmt.Printf("\033[32mDeleted %d duplicates\033[0m, \033[31mfailed %d\033[0m\n", deduped, failed)

}

func hashFile(path string, partial bool) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if partial {
		_, err := io.CopyN(hash, file, 4096)
		if err != nil && err != io.EOF {
			return "", err
		}
	} else {
		_, err := io.Copy(hash, file)
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

package internal

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
)

type DedupeOptions struct {
	DryRun bool
	Path   string
	Prefer string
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
	var wg sync.WaitGroup
	var mu sync.Mutex
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	done := 0
	jobs := make(chan string, 16)
	workers := min(4, len(partialCandidates))
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for file := range jobs {
				if ctx.Err() != nil {
					return
				}
				path := filepath.Join(opts.Path, file)
				h, err := hashFile(path, false)
				if err != nil {
					mu.Lock()
					fmt.Printf("\r\033[KError: %v\n", err)
					failed++
					done++
					mu.Unlock()
					continue
				}
				mu.Lock()
				done++
				byFullHash[h] = append(byFullHash[h], file)
				progressBar("Hashing", done, len(partialCandidates))
				mu.Unlock()
			}
		}()
	}
sendLoop:
	for _, name := range partialCandidates {
		select {
		case jobs <- name:
		case <-ctx.Done():
			break sendLoop
		}
	}
	close(jobs)
	wg.Wait()
	//clear progressBar
	fmt.Print("\r\033[K")
	if ctx.Err() != nil {
		fmt.Println("Cancelled")
		return
	}
	for _, group := range byFullHash {
		if len(group) < 2 {
			continue
		}
		var keep string
		keep, err = findSurvivor(opts.Prefer, opts.Path, group)
		if err != nil {
			failed++
			continue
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

func findSurvivor(mode, path string, group []string) (string, error) {
	keep := group[0]
	switch mode {
	case "longest":
		for _, name := range group[1:] {
			if len(name) > len(keep) || (len(name) == len(keep) && name > keep) {
				keep = name
			}
		}
		return keep, nil
	case "oldest":
		for _, name := range group[1:] {
			infoA, err := os.Stat(filepath.Join(path, name))
			if err != nil {
				return "", err
			}
			infoB, err := os.Stat(filepath.Join(path, keep))
			if err != nil {
				return "", err
			}
			if infoA.ModTime().Before(infoB.ModTime()) {
				keep = name
			}
		}
		return keep, nil
	case "newest":
		for _, name := range group[1:] {
			infoA, err := os.Stat(filepath.Join(path, name))
			if err != nil {
				return "", err
			}
			infoB, err := os.Stat(filepath.Join(path, keep))
			if err != nil {
				return "", err
			}
			if infoA.ModTime().After(infoB.ModTime()) {
				keep = name
			}
		}
		return keep, nil
	default:
		//shortest
		for _, name := range group[1:] {
			if len(name) < len(keep) || (len(name) == len(keep) && name < keep) {
				keep = name
			}
		}
		return keep, nil
	}
}

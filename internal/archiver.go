package internal

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func Archiver(months int, dryRun bool, path string, keepFiles bool) {
	fileList, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("Error: couldn't read contents of directory")
		return
	}
	exeInfo := getExeInfo()
	cutoff := time.Now().AddDate(0, -4, 0)
	if months > 0 {
		cutoff = time.Now().AddDate(0, -months, 0)
	} else {
		fmt.Println("Error: failed to process value passed through months argument\nFalling back to default (4 months)")
	}
	tmpZipPath := filepath.Join(path, "archive.zip.tmp")
	var archivedFiles []string
	var toArchive []string
	skipped := 0
	failed := 0
	if dryRun {
		fmt.Println("\033[4m\033[1mArchiver:\033[0m")
	}
	for _, file := range fileList {
		//checking if a file is dir, symlink, executable or starts with .
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) {
			continue
		}
		if isArchive(file) {
			skipped++
			continue
		}
		fileMetadata, err := file.Info()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			failed++
			continue
		}
		//if file's modification time is older than cutoff
		if fileMetadata.ModTime().Before(cutoff) {
			if dryRun {
				fmt.Printf("%s -> zip\n", file.Name())
				archivedFiles = append(archivedFiles, file.Name())
				continue
			}
			toArchive = append(toArchive, file.Name())
		} else {
			skipped++
		}
	}
	if dryRun {
		fmt.Printf("Program would:\n\033[32mArchive %d files\033[0m into \033[3m\033[4mzip\033[0m, \033[33mskip %d\033[0m, \033[31mfail %d\033[0m\n", len(archivedFiles),
			skipped, failed)
		return
	}
	if len(toArchive) == 0 {
		fmt.Println("No files to archive")
		return
	}
	archivedFiles, failed, err = writeZip(toArchive, failed, path)
	if err != nil {
		return
	}
	if len(archivedFiles) == 0 {
		fmt.Printf("\033[32mArchived 0 files\033[0m, \033[33mskipped %v files\033[0m, \033[31mfailed %v files\033[0m\n", skipped, failed)
		return
	}
	zipName := fmt.Sprintf("%s.zip", time.Now().Format("2006-01-02_150405"))
	newZipPath := filepath.Join(path, zipName)
	err = os.Rename(tmpZipPath, newZipPath)
	if err != nil {
		fmt.Printf("Error: couldn't rename zip file %v\n", err)
		os.Remove(tmpZipPath)
		return
	}
	if !keepFiles {
		for _, file := range archivedFiles {
			err := os.Remove(file)
			if err != nil {
				fmt.Printf("Error: couldn't remove file %s %v\n", file, err)
			}
		}
	}
	fmt.Printf("\033[32mArchived %d files\033[0m into \033[3m\033[4m%s\033[0m, \033[33mskipped %d\033[0m, \033[31mfailed %d\033[0m\n", len(archivedFiles), zipName,
		skipped, failed)
}

func writeZip(toArchive []string, failed int, path string) ([]string, int, error) {
	tmpZipPath := filepath.Join(path, "archive.zip.tmp")
	archive, err := os.Create(tmpZipPath)
	var archivedFiles []string
	if err != nil {
		fmt.Printf("Error: couldn't create zip %v\n", err)
		return archivedFiles, failed, err
	}
	zipWriter := zip.NewWriter(archive)
	for _, file := range toArchive {
		filePath := filepath.Join(path, file)
		data, err := os.Open(filePath)
		if err != nil {
			fmt.Printf("Error: couldn't read file %s\n", file)
			failed++
			continue
		}
		fileMetadata, err := data.Stat()
		if err != nil {
			data.Close()
			failed++
			continue
		}
		header, err := zip.FileInfoHeader(fileMetadata)
		if err != nil {
			data.Close()
			fmt.Printf("Error: couldn't create header for %s: %v\n", file, err)
			failed++
			continue
		}
		header.Name = file
		header.Method = zip.Deflate
		slot, err := zipWriter.CreateHeader(header)
		if err != nil {
			data.Close()
			fmt.Printf("Error: couldn't create slot for file %s\n", file)
			failed++
			continue
		}
		_, err = io.Copy(slot, data)
		if err != nil {
			data.Close()
			zipWriter.Close()
			archive.Close()
			os.Remove(tmpZipPath)
			fmt.Printf("Error: couldn't copy file %s to it slot in zip %v\n", file, err)
			return archivedFiles, failed, err
		}
		data.Close()
		archivedFiles = append(archivedFiles, filePath)
	}
	if len(archivedFiles) == 0 {
		zipWriter.Close()
		archive.Close()
		os.Remove(tmpZipPath)
		return archivedFiles, failed, nil
	}
	err = zipWriter.Close()
	if err != nil {
		fmt.Printf("Error: couldn't close zip %v\n", err)
		archive.Close()
		os.Remove(tmpZipPath)
		return archivedFiles, failed, err
	}
	err = archive.Close()
	if err != nil {
		fmt.Printf("Error: couldn't close archive %v\n", err)
		os.Remove(tmpZipPath)
		return archivedFiles, failed, err
	}
	return archivedFiles, failed, err
}

package internal

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func Archiver(months int, dryRun bool) {
	path, err := os.Getwd()
	if err != nil {
		fmt.Println("Error: couldn't get working directory")
		return
	}
	fileList, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("Error: couldn't read contents of working directory")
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
	var zipWriter *zip.Writer
	var archive *os.File
	var archivedFiles []string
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
			if archive == nil {
				archive, err = os.Create(tmpZipPath)
				if err != nil {
					fmt.Printf("Error: couldn't create zip %v\n", err)
					return
				}
				zipWriter = zip.NewWriter(archive)
			}

			filePath := filepath.Join(path, file.Name())
			data, err := os.Open(filePath)
			if err != nil {
				fmt.Printf("Error: couldn't read file %s\n", file.Name())
				failed++
				continue
			}
			header, err := zip.FileInfoHeader(fileMetadata)
			if err != nil {
				data.Close()
				fmt.Printf("Error: couldn't create header for %s: %v\n", file.Name(), err)
				failed++
				continue
			}
			header.Name = file.Name()
			header.Method = zip.Deflate
			slot, err := zipWriter.CreateHeader(header)
			if err != nil {
				data.Close()
				fmt.Printf("Error: couldn't create slot for file %s\n", file.Name())
				failed++
				continue
			}
			_, err = io.Copy(slot, data)
			if err != nil {
				data.Close()
				zipWriter.Close()
				archive.Close()
				os.Remove(tmpZipPath)
				fmt.Printf("Error: couldn't copy file %s to it slot in zip %v\n", file.Name(), err)
				return
			}
			data.Close()
			archivedFiles = append(archivedFiles, filePath)
		} else {
			skipped++
		}
	}
	if dryRun {
		fmt.Printf("Program would:\n\033[32mArchive %d files\033[0m into \033[3m\033[4mzip\033[0m, \033[33mskip %d\033[0m, \033[31mfail %d\033[0m\n", len(archivedFiles),
			skipped, failed)
		return
	}
	if archive == nil {
		fmt.Println("No files to archive")
		return
	}
	if len(archivedFiles) == 0 {
		zipWriter.Close()
		archive.Close()
		os.Remove(tmpZipPath)
		fmt.Printf("\033[32mArchived 0 files\033[0m, \033[33mskipped %v files\033[0m, \033[31mfailed %v files\033[0m\n", skipped, failed)
		return
	}
	err = zipWriter.Close()
	if err != nil {
		fmt.Printf("Error: couldn't close zip %v\n", err)
		archive.Close()
		os.Remove(tmpZipPath)
		return
	}
	err = archive.Close()
	if err != nil {
		fmt.Printf("Error: couldn't close archive %v\n", err)
		os.Remove(tmpZipPath)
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
	for _, file := range archivedFiles {
		err := os.Remove(file)
		if err != nil {
			fmt.Printf("Error: couldn't remove file %s %v\n", file, err)
		}
	}
	fmt.Printf("\033[32mArchived %d files\033[0m into \033[3m\033[4m%s\033[0m, \033[33mskipped %d\033[0m, \033[31mfailed %d\033[0m\n", len(archivedFiles), zipName,
		skipped, failed)
}

package internal

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func Archiver() {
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
	tmpZipPath := filepath.Join(path, "archive.zip.tmp")
	var zipWriter *zip.Writer
	var archive *os.File
	var archivedFiles []string
	for _, file := range fileList {
		//checking if a file is dir, symlink, executable or starts with .
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) || isArchive(file) {
			continue
		}
		fileMetadata, err := file.Info()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
		//if file's modification time is older than cutoff
		if fileMetadata.ModTime().Before(cutoff) {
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
				continue
			}
			header, err := zip.FileInfoHeader(fileMetadata)
			if err != nil {
				data.Close()
				fmt.Printf("Error: couldn't create header for %s: %v\n", file.Name(), err)
				continue
			}
			header.Name = file.Name()
			header.Method = zip.Deflate
			slot, err := zipWriter.CreateHeader(header)
			if err != nil {
				data.Close()
				fmt.Printf("Error: couldn't create slot for file %s\n", file.Name())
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

		}
	}
	if archive == nil {
		fmt.Println("No files to archive")
		return
	}
	if len(archivedFiles) == 0 {
		zipWriter.Close()
		archive.Close()
		os.Remove(tmpZipPath)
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
}

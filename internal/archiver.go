package internal

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ArchiveOptions struct {
	Years     int
	Months    int
	Days      int
	DryRun    bool
	KeepFiles bool
	Path      string
	Format    string
	Output    string
}

func Archiver(opts ArchiveOptions) {
	fileList, err := os.ReadDir(opts.Path)
	if err != nil {
		fmt.Println("Error: couldn't read contents of directory")
		return
	}
	archiveName, err := getArchiveName(opts)
	if err != nil {
		fmt.Println(err)
		return
	}
	exeInfo := getExeInfo()
	if opts.Years < 0 || opts.Months < 0 || opts.Days < 0 {
		fmt.Println("Error: archive age values cannot be negative")
		return
	}
	var cutoff time.Time
	if opts.Years == 0 && opts.Months == 0 && opts.Days == 0 {
		cutoff = time.Now().AddDate(0, -4, 0)
	} else {
		cutoff = time.Now().AddDate(-opts.Years, -opts.Months, -opts.Days)
	}
	tmpArchPath := filepath.Join(opts.Path, "archive.tmp")
	var archivedFiles []string
	var toArchive []string
	skipped := 0
	failed := 0
	if opts.DryRun {
		fmt.Println("\033[4m\033[1mArchiver:\033[0m")
	}
	for _, file := range fileList {
		//checking if a file is dir, symlink, executable or starts with .
		if shouldSkipEntry(file) || isCurrentExecutable(file, exeInfo) || file.Name() == "archive.tmp" {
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
			if opts.DryRun {
				fmt.Printf("%s -> %s\n", file.Name(), opts.Format)
				archivedFiles = append(archivedFiles, file.Name())
				continue
			}
			toArchive = append(toArchive, file.Name())
		} else {
			skipped++
		}
	}
	if opts.DryRun {
		fmt.Printf("Program would:\n\033[32mArchive %d files\033[0m into \033[3m\033[4m%s\033[0m, \033[33mskip %d\033[0m, \033[31mfail %d\033[0m\n", len(archivedFiles), archiveName, skipped, failed)
		return
	}
	if len(toArchive) == 0 {
		fmt.Println("No files to archive")
		return
	}
	var runGzip bool
	switch opts.Format {
	case "tar":
		runGzip = false
		archivedFiles, failed, err = writeTar(tmpArchPath, toArchive, failed, opts.Path, runGzip)
		if err != nil {
			return
		}
	case "tar.gz":
		runGzip = true
		archivedFiles, failed, err = writeTar(tmpArchPath, toArchive, failed, opts.Path, runGzip)
		if err != nil {
			return
		}
	default:
		archivedFiles, failed, err = writeZip(tmpArchPath, toArchive, failed, opts.Path)
		if err != nil {
			return
		}
	}

	if len(archivedFiles) == 0 {
		fmt.Printf("\033[32mArchived 0 files\033[0m, \033[33mskipped %v files\033[0m, \033[31mfailed %v files\033[0m\n", skipped, failed)
		return
	}
	newZipPath := filepath.Join(opts.Path, archiveName)
	err = os.Rename(tmpArchPath, newZipPath)
	if err != nil {
		fmt.Printf("Error: couldn't rename archive %v\n", err)
		os.Remove(tmpArchPath)
		return
	}
	if !opts.KeepFiles {
		for _, file := range archivedFiles {
			err := os.Remove(file)
			if err != nil {
				fmt.Printf("Error: couldn't remove file %s %v\n", file, err)
			}
		}
	}
	fmt.Printf("\033[32mArchived %d files\033[0m into \033[3m\033[4m%s\033[0m, \033[33mskipped %d\033[0m, \033[31mfailed %d\033[0m\n", len(archivedFiles), archiveName,
		skipped, failed)
}

func writeZip(tmpArchPath string, toArchive []string, failed int, path string) ([]string, int, error) {
	archive, err := os.Create(tmpArchPath)
	var archivedFiles []string
	if err != nil {
		fmt.Printf("Error: couldn't create zip %v\n", err)
		return archivedFiles, failed, err
	}
	zipWriter := zip.NewWriter(archive)
	progressBar("Archiving", 0, len(toArchive))
	for i, file := range toArchive {
		filePath := filepath.Join(path, file)
		data, err := os.Open(filePath)
		if err != nil {
			fmt.Printf("\r\033[KError: couldn't read file %s\n", file)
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
			fmt.Printf("\r\033[KError: couldn't create header for %s: %v\n", file, err)
			failed++
			continue
		}
		header.Name = file
		header.Method = zip.Deflate
		slot, err := zipWriter.CreateHeader(header)
		if err != nil {
			data.Close()
			fmt.Printf("\r\033[KError: couldn't create slot for file %s\n", file)
			failed++
			continue
		}
		_, err = io.Copy(slot, data)
		if err != nil {
			data.Close()
			zipWriter.Close()
			archive.Close()
			os.Remove(tmpArchPath)
			fmt.Printf("\r\033[KError: couldn't copy file %s to it slot in zip %v\n", file, err)
			return archivedFiles, failed, err
		}
		data.Close()
		archivedFiles = append(archivedFiles, filePath)
		progressBar("Archiving", i+1, len(toArchive))
	}
	fmt.Print("\r\033[K")
	if len(archivedFiles) == 0 {
		zipWriter.Close()
		archive.Close()
		os.Remove(tmpArchPath)
		return archivedFiles, failed, nil
	}
	err = zipWriter.Close()
	if err != nil {
		fmt.Printf("Error: couldn't close zip %v\n", err)
		archive.Close()
		os.Remove(tmpArchPath)
		return archivedFiles, failed, err
	}
	err = archive.Close()
	if err != nil {
		fmt.Printf("Error: couldn't close archive %v\n", err)
		os.Remove(tmpArchPath)
		return archivedFiles, failed, err
	}
	return archivedFiles, failed, err
}

func writeTar(tmpArchPath string, toArchive []string, failed int, path string, runGzip bool) ([]string, int, error) {
	archive, err := os.Create(tmpArchPath)
	var archivedFiles []string
	if err != nil {
		fmt.Printf("Error: couldn't create tar %v\n", err)
		return archivedFiles, failed, err
	}
	var gzipWriter *gzip.Writer
	var tarWriter *tar.Writer
	if runGzip {
		gzipWriter = gzip.NewWriter(archive)
		tarWriter = tar.NewWriter(gzipWriter)
	} else {
		tarWriter = tar.NewWriter(archive)
	}
	progressBar("Archiving", 0, len(toArchive))
	for i, file := range toArchive {
		filePath := filepath.Join(path, file)
		data, err := os.Open(filePath)
		if err != nil {
			fmt.Printf("\r\033[KError: couldn't read file %s\n", file)
			failed++
			continue
		}
		fileMetadata, err := data.Stat()
		if err != nil {
			data.Close()
			failed++
			continue
		}
		header, err := tar.FileInfoHeader(fileMetadata, "")
		if err != nil {
			data.Close()
			fmt.Printf("\r\033[KError: couldn't create header for %s: %v\n", file, err)
			failed++
			continue
		}
		header.Name = file
		err = tarWriter.WriteHeader(header)
		if err != nil {
			data.Close()
			fmt.Printf("\r\033[KError: couldn't create slot for file %s\n", file)
			failed++
			continue
		}
		_, err = io.Copy(tarWriter, data)
		if err != nil {
			data.Close()
			tarWriter.Close()
			if gzipWriter != nil {
				gzipWriter.Close()
			}
			archive.Close()
			os.Remove(tmpArchPath)
			fmt.Printf("\r\033[KError: couldn't copy file %s to it slot in tar %v\n", file, err)
			return archivedFiles, failed, err
		}
		data.Close()
		archivedFiles = append(archivedFiles, filePath)
		progressBar("Archiving", i+1, len(toArchive))
	}
	fmt.Print("\r\033[K")
	if len(archivedFiles) == 0 {
		tarWriter.Close()
		if gzipWriter != nil {
			gzipWriter.Close()
		}
		archive.Close()
		os.Remove(tmpArchPath)
		return archivedFiles, failed, nil
	}
	err = tarWriter.Close()
	if err != nil {
		fmt.Printf("Error: couldn't close tar %v\n", err)
		if gzipWriter != nil {
			gzipWriter.Close()
		}
		archive.Close()
		os.Remove(tmpArchPath)
		return archivedFiles, failed, err
	}
	if gzipWriter != nil {
		err = gzipWriter.Close()
		if err != nil {
			fmt.Printf("Error: couldn't close gzip %v\n", err)
			archive.Close()
			os.Remove(tmpArchPath)
			return archivedFiles, failed, err
		}
	}
	err = archive.Close()
	if err != nil {
		fmt.Printf("Error: couldn't close archive %v\n", err)
		os.Remove(tmpArchPath)
		return archivedFiles, failed, err
	}
	return archivedFiles, failed, err
}

func getArchiveName(opts ArchiveOptions) (string, error) {
	if opts.Output == "" {
		return fmt.Sprintf("%s.%s", time.Now().Format("2006-01-02_150405"), opts.Format), nil
	}
	illegalChars := `/\:*?"<>|`
	if strings.TrimSpace(opts.Output) == "" || strings.HasPrefix(opts.Output, ".") ||
		strings.HasSuffix(opts.Output, ".") || strings.HasSuffix(opts.Output, " ") ||
		strings.ContainsAny(opts.Output, illegalChars) {
		return "", fmt.Errorf("Error: illegal archive name: %s", opts.Output)
	}
	ext := "." + opts.Format
	archiveName := opts.Output
	if !strings.HasSuffix(strings.ToLower(archiveName), ext) {
		archiveName += ext
	}
	newArchPath := filepath.Join(opts.Path, archiveName)
	if _, err := os.Stat(newArchPath); err == nil {
		return "", fmt.Errorf("Error: archive %v already exists", archiveName)
	}
	return archiveName, nil
}

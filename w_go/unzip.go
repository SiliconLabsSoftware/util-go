// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

func Unzip(src string, dest string) error {
	dest = filepath.Clean(dest) + string(os.PathSeparator)

	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	if err = os.MkdirAll(dest, 0755); err != nil {
		return err
	}

	// First pass: validate all paths and create directories without opening
	// zip entries, since directory metadata is available from the file header.
	for _, f := range r.File {
		if GetCancelToken() {
			return nil
		}
		destinationFile := filepath.Join(dest, f.Name)
		if !strings.HasPrefix(destinationFile, dest) {
			return fmt.Errorf("%s: illegal file path", destinationFile)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(destinationFile, f.Mode()); err != nil {
				return err
			}
		}
	}

	// Second pass: extract files and symlinks in parallel using a worker pool.
	// Parallel reads from the zip archive are safe because each zip.File.Open()
	// creates an independent SectionReader using ReadAt on the underlying file.
	numWorkers := runtime.NumCPU()
	sem := make(chan struct{}, numWorkers)
	errs := make(chan error, len(r.File))
	var wg sync.WaitGroup

	for _, f := range r.File {
		if GetCancelToken() {
			break
		}
		if f.FileInfo().IsDir() {
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(f *zip.File) {
			defer wg.Done()
			defer func() { <-sem }()
			if !GetCancelToken() {
				if err := extractZipEntry(f, dest); err != nil {
					errs <- err
				}
			}
		}(f)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		return err
	}
	return nil
}

func extractZipEntry(f *zip.File, dest string) error {
	destinationFile := filepath.Join(dest, f.Name)
	if !strings.HasPrefix(destinationFile, dest) {
		return fmt.Errorf("%s: illegal file path", destinationFile)
	}

	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	if f.Mode()&fs.ModeSymlink != 0 {
		linkContent, err := io.ReadAll(rc)
		if err != nil {
			return err
		}
		return os.Symlink(string(linkContent), destinationFile)
	}

	if err := os.MkdirAll(filepath.Dir(destinationFile), os.ModePerm); err != nil {
		return err
	}
	outFile, err := os.OpenFile(destinationFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
	if err != nil {
		return err
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, rc)
	return err
}

// GetFolderFromZip gets first folder from within zip archive
func GetFolderFromZip(src string) (string, error) {
	r, err := zip.OpenReader(src)
	if err != nil {
		return "", err
	}
	defer r.Close()

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			return f.FileInfo().Name(), nil
		}
		rootDir := filepath.Dir(f.Name)
		if rootDir != "." {
			prevDir := rootDir
			for {
				rootDir = filepath.Dir(prevDir)
				if rootDir == "." {
					return prevDir, nil
				}
				prevDir = rootDir
			}
		}
	}
	return "", nil
}

// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Zips the entire directory, recursively, into a destination file.
// All paths are relativized aginst the root of the directory.
func Zip(sourceDirectory string, destinationFile string) error {
	zipFile, err := os.Create(destinationFile)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	walkFunc := func(filePath string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Base(filePath) == filepath.Base(destinationFile) {
			return nil
		}

		f, err := os.Open(filePath)
		if err != nil {
			return err
		}
		defer f.Close()

		relPath, err := filepath.Rel(sourceDirectory, filePath)
		if err != nil {
			return err
		}

		fh := &zip.FileHeader{
			Name:     relPath,
			Modified: time.Now(),
			Method:   zip.Deflate,
		}
		fw, err := zipWriter.CreateHeader(fh)
		if err != nil {
			return err
		}

		_, err = io.Copy(fw, f)
		if err != nil {
			return err
		}

		return nil
	}

	return filepath.WalkDir(sourceDirectory, walkFunc)
}

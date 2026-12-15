// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_storage

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type DirectoryStorage struct {
	directory string
	lockFile  string
	touchFile string
	autoLock  bool
}

type JsonData []byte

// NewDirectoryStorage creates a new instance of DirectoryStorage
func NewDirectoryStorage(directory string, autoLock bool) *DirectoryStorage {
	return &DirectoryStorage{
		directory: directory,
		lockFile:  filepath.Join(directory, ".lock"),
		touchFile: filepath.Join(directory, ".touch"),
		autoLock:  autoLock,
	}
}

// waitForLockRelease waits for the lock to be released or clears it after a timeout.
func (ds *DirectoryStorage) waitForLockRelease() error {
	const maxWaitTime = 5 * time.Second
	const interval = 500 * time.Millisecond
	elapsedTime := time.Duration(0)

	for elapsedTime < maxWaitTime {
		locked, _, err := ds.CheckLock()
		if err != nil {
			return err
		}
		if !locked {
			return nil // Lock is released
		}
		time.Sleep(interval)
		elapsedTime += interval
	}

	// If lock is still not released, clear it
	return ds.DeleteLock()
}

// handleAutoLock manages the lock file for operations if autoLock is enabled.
func (ds *DirectoryStorage) handleAutoLock(operation func() error) error {
	if ds.autoLock {
		if err := ds.waitForLockRelease(); err != nil {
			return err
		}
		if err := ds.CreateLock(); err != nil {
			return err
		}
		defer ds.DeleteLock()
	}
	return operation()
}

// SinceLastTouch returns the duration since the last touch of the touch file
// Value of -1 means the file does not exist
func (ds *DirectoryStorage) SinceLastTouch() (time.Duration, error) {
	info, err := os.Stat(ds.touchFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return -1, nil
		}
		return -1, err
	}

	age := time.Since(info.ModTime())
	return age, nil
}

// List returns all the keys in the storage
func (ds *DirectoryStorage) List() ([]string, error) {
	var keys []string
	err := ds.handleAutoLock(func() error {
		if _, err := os.Stat(ds.directory); errors.Is(err, os.ErrNotExist) {
			return nil
		}

		files, err := os.ReadDir(ds.directory)
		if err != nil {
			return err
		}

		for _, file := range files {
			if filepath.Ext(file.Name()) == ".json" {
				filename := file.Name()[:len(file.Name())-5] // Remove .json extension
				// Try to decode - if it fails, return the original filename (legacy support)
				if decoded, err := decodeURIComponent(filename); err == nil {
					keys = append(keys, decoded)
				} else {
					keys = append(keys, filename)
				}
			}
		}
		return nil
	})
	return keys, err
}

// Save saves the data to a file with the given key
func (ds *DirectoryStorage) Save(key string, data JsonData) error {
	return ds.handleAutoLock(func() error {
		return ds.internalSave(key, data)
	})
}

// Load loads the file with the given key
func (ds *DirectoryStorage) Load(key string) (JsonData, error) {
	var result JsonData
	err := ds.handleAutoLock(func() error {
		var err error
		result, err = ds.internalLoad(key)
		return err
	})
	return result, err
}

// Delete deletes the file with the given key
func (ds *DirectoryStorage) Delete(key string) error {
	return ds.handleAutoLock(func() error {
		return ds.internalDelete(key)
	})
}

// DeleteAll wipes out the entire storage, including the directory
func (ds *DirectoryStorage) DeleteAll() error {
	return ds.handleAutoLock(func() error {
		return ds.internalDeleteAll()
	})
}

// CheckLock checks for a lock file and returns its status and age
func (ds *DirectoryStorage) CheckLock() (bool, time.Duration, error) {
	info, err := os.Stat(ds.lockFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, 0, nil
		}
		return false, 0, err
	}

	age := time.Since(info.ModTime())
	return true, age, nil
}

func (ds *DirectoryStorage) Exists(key string) bool {
	// Try encoded filename first
	fileName := ds.keyToFileName(key)
	if _, err := os.Stat(fileName); err == nil {
		return true
	}

	// Fall back to legacy unencoded filename for backward compatibility
	legacyFileName := ds.keyToFileNameLegacy(key)
	_, err := os.Stat(legacyFileName)
	return err == nil
}

func (ds *DirectoryStorage) Directory() string {
	return ds.directory
}

// CreateLock creates a lock file
func (ds *DirectoryStorage) CreateLock() error {
	if err := os.MkdirAll(ds.directory, os.ModePerm); err != nil {
		return err
	}
	return os.WriteFile(ds.lockFile, []byte("wing-go"), 0644)
}

// Delete Lock deletes the lock file
func (ds *DirectoryStorage) DeleteLock() error {
	const maxRetries = 3
	retryDelay := 100 * time.Millisecond

	for attempt := 1; attempt <= maxRetries; attempt++ {
		if _, err := os.Stat(ds.lockFile); errors.Is(err, os.ErrNotExist) {
			return nil // Success - file didn't exist
		}
		err := os.Remove(ds.lockFile)
		if err == nil {
			return nil // Success - file deleted
		}
		if attempt < maxRetries {
			time.Sleep(retryDelay)
		} else {
			return errors.New("Could not delete lock file: " + ds.lockFile + " - " + err.Error())
		}
	}
	return nil // Should not reach here
}

// Internal methods

func (ds *DirectoryStorage) keyToFileName(key string) string {
	return filepath.Join(ds.directory, encodeURIComponent(key)+".json")
}

// Legacy support - returns the unencoded filename for backward compatibility
func (ds *DirectoryStorage) keyToFileNameLegacy(key string) string {
	return filepath.Join(ds.directory, key+".json")
}

func (ds *DirectoryStorage) touch() error {
	// Check if touch file exists. if it does, then change the modification
	// times to current time, otherwise create it.
	if _, err := os.Stat(ds.touchFile); errors.Is(err, os.ErrNotExist) {
		return os.WriteFile(ds.touchFile, []byte("wing-go"), 0644)
	} else {
		now := time.Now()
		return os.Chtimes(ds.touchFile, now, now)
	}
}

func (ds *DirectoryStorage) internalSave(key string, data JsonData) error {
	fileName := ds.keyToFileName(key)

	if err := os.MkdirAll(ds.directory, os.ModePerm); err != nil {
		return err
	}

	if err := os.WriteFile(fileName, data, 0644); err != nil {
		return err
	}

	return ds.touch()
}

func (ds *DirectoryStorage) internalLoad(key string) (JsonData, error) {
	// Try encoded filename first
	fileName := ds.keyToFileName(key)
	if _, err := os.Stat(fileName); err == nil {
		data, err := os.ReadFile(fileName)
		if err != nil {
			return nil, err
		}
		return data, nil
	}

	// Fall back to legacy unencoded filename for backward compatibility
	legacyFileName := ds.keyToFileNameLegacy(key)
	if _, err := os.Stat(legacyFileName); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	data, err := os.ReadFile(legacyFileName)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (ds *DirectoryStorage) internalDelete(key string) (err error) {
	// Try encoded filename first
	fileName := ds.keyToFileName(key)
	if _, err = os.Stat(fileName); err == nil {
		err = os.Remove(fileName)
		if err != nil {
			return err
		}

		err = ds.touch()
		if err != nil {
			return err
		}
		return
	}

	// Fall back to legacy unencoded filename for backward compatibility
	legacyFileName := ds.keyToFileNameLegacy(key)
	if _, err = os.Stat(legacyFileName); errors.Is(err, os.ErrNotExist) {
		return
	}

	err = os.Remove(legacyFileName)
	if err != nil {
		return err
	}

	err = ds.touch()
	if err != nil {
		return err
	}

	return
}

func (ds *DirectoryStorage) internalDeleteAll() error {
	if _, err := os.Stat(ds.directory); errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return os.RemoveAll(ds.directory)
}

// Go version of JavaScript's encodeURIComponent
func encodeURIComponent(str string) string {
	escaped := url.QueryEscape(str)
	return strings.ReplaceAll(escaped, "+", "%20")
}

// Go version of JavaScript's decodeURIComponent
func decodeURIComponent(str string) (string, error) {
	// JS encodeURIComponent never produces '+', so we don't convert '+' to space
	return url.QueryUnescape(str)
}

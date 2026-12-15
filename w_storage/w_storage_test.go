// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func setupTestDirectory(t *testing.T) string {
	dir := filepath.Join(os.TempDir(), "test_directory_storage")
	err := os.RemoveAll(dir) // Clean up before starting
	assert.NoError(t, err)
	err = os.MkdirAll(dir, os.ModePerm)
	assert.NoError(t, err)
	return dir
}

func TestDirectoryStorageList(t *testing.T) {
	dir := setupTestDirectory(t)
	defer os.RemoveAll(dir)

	ds := NewDirectoryStorage(dir, true)

	// Create test files
	err := os.WriteFile(filepath.Join(dir, "file1.json"), []byte("{}"), 0644)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(dir, "file2.json"), []byte("{}"), 0644)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(dir, "file3.txt"), []byte("{}"), 0644) // Non-JSON file
	assert.NoError(t, err)

	keys, err := ds.List()
	assert.NoError(t, err)
	assert.ElementsMatch(t, []string{"file1", "file2"}, keys)
}

func TestDirectoryStorageSaveAndLoad(t *testing.T) {
	dir := setupTestDirectory(t)
	defer os.RemoveAll(dir)

	ds := NewDirectoryStorage(dir, true)

	// Save data
	data := JsonData("test data")
	err := ds.Save("test", data)
	assert.NoError(t, err)

	// Load data
	loadedData, err := ds.Load("test")
	assert.NoError(t, err)
	assert.Equal(t, data, loadedData)
}

func TestDirectoryStorageDelete(t *testing.T) {
	dir := setupTestDirectory(t)
	defer os.RemoveAll(dir)

	ds := NewDirectoryStorage(dir, true)

	// Save data
	err := ds.Save("test", JsonData("test data"))
	assert.NoError(t, err)

	// Delete data
	err = ds.Delete("test")
	assert.NoError(t, err)

	// Verify deletion
	loadedData, err := ds.Load("test")
	assert.NoError(t, err)
	assert.Nil(t, loadedData)
}

func TestDirectoryStorageDeleteAll(t *testing.T) {
	dir := setupTestDirectory(t)
	defer os.RemoveAll(dir)

	ds := NewDirectoryStorage(dir, true)

	// Save multiple files
	err := ds.Save("file1", JsonData("test data 1"))
	assert.NoError(t, err)
	err = ds.Save("file2", JsonData("test data 2"))
	assert.NoError(t, err)

	// Delete all
	err = ds.DeleteAll()
	assert.NoError(t, err)

	// Verify directory is empty
	keys, err := ds.List()
	assert.NoError(t, err)
	assert.Empty(t, keys)
}

func TestDirectoryStorageLockHandling(t *testing.T) {
	dir := setupTestDirectory(t)
	defer os.RemoveAll(dir)

	ds := NewDirectoryStorage(dir, true)

	// Create a lock file
	err := ds.CreateLock()
	assert.NoError(t, err)

	// Check lock status
	locked, age, err := ds.CheckLock()
	assert.NoError(t, err)
	assert.True(t, locked)
	assert.LessOrEqual(t, age, time.Second)

	// Delete the lock file
	err = ds.DeleteLock()
	assert.NoError(t, err)

	// Verify lock is deleted
	locked, _, err = ds.CheckLock()
	assert.NoError(t, err)
	assert.False(t, locked)
}

func TestDirectoryStorageFileNameEncoding(t *testing.T) {
	dir := setupTestDirectory(t)
	defer os.RemoveAll(dir)

	ds := NewDirectoryStorage(dir, true)

	// Test files: mix of normal and special character keys
	testFiles := map[string]string{
		// Normal keys (no encoding needed)
		"simple":    "simple data",
		"normal123": "numeric data",

		// Keys requiring encoding
		"key with spaces":       "spaces data",
		"key/with/slashes":      "slashes data",
		"key?with=query&params": "query data",
	}

	// Create TRUE legacy files manually - files with special chars that would be encoded
	// if saved through API, but exist unencoded on disk (simulating old system)
	trueLegacyKey := "old key with spaces"
	trueLegacyFile := filepath.Join(dir, "old key with spaces.json") // Unencoded filename!
	err := os.WriteFile(trueLegacyFile, JsonData("true legacy data"), 0644)
	assert.NoError(t, err)

	// Save test files through the API (will be encoded if needed)
	for key, data := range testFiles {
		err := ds.Save(key, JsonData(data))
		assert.NoError(t, err)
	}

	// Test that all files can be loaded
	for key, expectedData := range testFiles {
		loadedData, err := ds.Load(key)
		assert.NoError(t, err)
		assert.Equal(t, JsonData(expectedData), loadedData, "Failed to load key: %s", key)
	}

	// Test loading the true legacy file
	loadedData, err := ds.Load(trueLegacyKey)
	assert.NoError(t, err)
	assert.Equal(t, JsonData("true legacy data"), loadedData)

	// Test that List() returns all keys properly decoded
	keys, err := ds.List()
	assert.NoError(t, err)

	var expectedKeys []string
	for key := range testFiles {
		expectedKeys = append(expectedKeys, key)
	}
	expectedKeys = append(expectedKeys, trueLegacyKey)
	assert.ElementsMatch(t, expectedKeys, keys)

	// Test updating the legacy file (should still work)
	updatedData := JsonData("updated legacy data")
	err = ds.Save(trueLegacyKey, updatedData)
	assert.NoError(t, err)

	loadedData, err = ds.Load(trueLegacyKey)
	assert.NoError(t, err)
	assert.Equal(t, updatedData, loadedData)
}

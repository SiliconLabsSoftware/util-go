/*
Copyright © 2023 Silicon Labs
*/
package w_pkg

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"silabs/wing/w_api"
	"silabs/wing/w_go"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindLocalPackageInInfo(t *testing.T) {
	// name the standard packages we will be using in the array so it is easier to refer to them later on.
	everDreamOneOhOh := w_api.WingLocalPackage{
		Id:      "ever_dream",
		Name:    "Ever Dream",
		Version: "1.0.0",
		Tags:    []string{"century_child"},
	}

	everDreamOneFiveOh := w_api.WingLocalPackage{
		Id:      "ever_dream",
		Name:    "Ever Dream",
		Version: "1.5.0",
	}

	everDreamTwoThreeOh := w_api.WingLocalPackage{
		Id:      "ever_dream",
		Name:    "Ever Dream",
		Version: "2.3.0",
	}

	amaranthOneOhOh := w_api.WingLocalPackage{
		Id:      "amaranth",
		Name:    "Amaranth",
		Version: "1.0.0",
	}

	// all test cases will use the given local info as a baseline, changing really only what is requested.
	standardPackages := []*w_api.WingLocalPackage{
		&everDreamOneOhOh,
		&everDreamOneFiveOh,
		&everDreamTwoThreeOh,
		&amaranthOneOhOh,
	}

	standardLocalInfo := w_api.WingLocalInfo{
		Distro:       []string{"test_distro"},
		FeatureLevel: 1,
		MetaFile:     "none",
		Packages:     standardPackages,
	}

	type testCase struct {
		// metadata
		caseDescription string
		// inputs
		id      string
		version string
		tags    []string

		// expected output
		foundPackage *w_api.WingLocalPackage
	}

	cases := []testCase{
		{
			caseDescription: "find by name and version specifically",
			id:              "ever_dream",
			version:         "1.5.0",
			tags:            nil,
			foundPackage:    &everDreamOneFiveOh,
		},
		{
			caseDescription: "find by name returns the latest",
			id:              "ever_dream",
			version:         "",
			tags:            nil,
			foundPackage:    &everDreamTwoThreeOh,
		},
		{
			caseDescription: "find named package but filter by tag",
			id:              "ever_dream",
			version:         "",
			tags:            []string{"century_child"},
			foundPackage:    &everDreamOneOhOh,
		},
		{
			caseDescription: "find fails as package id does not exist",
			id:              "wishmaster",
			version:         "",
			tags:            nil,
			foundPackage:    nil,
		},
		{
			caseDescription: "find fails as tag does not exist",
			id:              "ever_dream",
			version:         "",
			tags:            []string{"once"},
			foundPackage:    nil,
		},
		{
			caseDescription: "id is not an optional filter. If it isn't specified, we find nothing even if tag and version would otherwise match one thing",
			id:              "",
			version:         "1.0.0",
			tags:            []string{"century_child"},
			foundPackage:    nil,
		},
	}

	// --- Actual Test Runner ---
	for _, testCase := range cases {
		found := findLocalPackageInInfo(testCase.id, testCase.version, &standardLocalInfo, testCase.tags)
		assert.Equal(t, testCase.foundPackage, found, "failure for case '"+testCase.caseDescription+"'")
	}
}

func TestRemovePackageWithLocalInfo(t *testing.T) {
	SetDownloadCacheDirectory(testDirname)

	downloadFileName := filepath.Join(testDirname, "data.zip")
	downloadfile, err := os.Create(downloadFileName)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	downloadfile.Close()
	installDir := filepath.Join(testDirname, "testPkg-v1.2.3", "testPkg")
	if err := os.MkdirAll(installDir, os.ModePerm); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	w_go.SetCancelToken(false)
	localInfo := &w_api.WingLocalInfo{
		Distro:       []string{"test_distro"},
		FeatureLevel: 1,
		MetaFile:     "none",
		Packages: []*w_api.WingLocalPackage{
			{
				Id:           "testPkg",
				Version:      "1.2.3",
				DownloadFile: downloadFileName,
				InstallPath:  installDir,
			},
		},
	}

	pkg, err := removePackageWithLocalInfo("testPkg", "1.2.3", localInfo, nil)
	assert.Nil(t, err)
	if pkg != nil {
		assert.Equal(t, "testPkg", pkg.Id)
		assert.Equal(t, "1.2.3", pkg.Version)
		_, err := os.Stat(downloadFileName)
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatal("download file shall be deleted")
		}
	} else {
		t.Fatal("package shall not be null on successful delete")
	}
}

func TestRemovePackageWithLocalInfoCase2(t *testing.T) {
	SetDownloadCacheDirectory(testDirname)

	installDir := filepath.Join(testDirname, "testPkg")
	if err := os.MkdirAll(installDir, os.ModePerm); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	w_go.SetCancelToken(false)
	localInfo := &w_api.WingLocalInfo{
		Distro:       []string{"test_distro"},
		FeatureLevel: 1,
		MetaFile:     "none",
		Packages: []*w_api.WingLocalPackage{
			{
				Id:          "testPkg",
				Version:     "1.2.3",
				InstallPath: installDir,
			},
		},
	}

	pkg, err := removePackageWithLocalInfo("testPkg", "1.2.3", localInfo, nil)
	assert.Nil(t, err)
	if pkg != nil {
		assert.Equal(t, "testPkg", pkg.Id)
		assert.Equal(t, "1.2.3", pkg.Version)
	} else {
		t.Fatal("package shall not be null on successful delete")
	}
}

// TestReadLocalInfo_NoFile tests ReadLocalInfo when local.json doesn't exist
func TestReadLocalInfo_NoFile(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Override the cache directory temporarily
	originalCacheDir := downloadCacheDirectory
	downloadCacheDirectory = tempDir
	defer func() {
		downloadCacheDirectory = originalCacheDir
	}()

	// Call ReadLocalInfo when no file exists
	localInfo, err := ReadLocalInfo()

	assert.NoError(t, err, "should not error when file doesn't exist")
	assert.NotNil(t, localInfo, "should return valid localInfo")
	assert.Equal(t, filepath.Join(tempDir, "local.json"), localInfo.MetaFile)
	assert.Equal(t, PackageLibraryFeatureLevel, localInfo.FeatureLevel)
	assert.Empty(t, localInfo.Packages, "packages should be empty")
}

// TestReadLocalInfo_ValidFile tests ReadLocalInfo with a valid JSON file
func TestReadLocalInfo_ValidFile(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Override the cache directory temporarily
	originalCacheDir := downloadCacheDirectory
	downloadCacheDirectory = tempDir
	defer func() {
		downloadCacheDirectory = originalCacheDir
	}()

	// Create a valid test package path
	testPackagePath := filepath.Join(tempDir, "test-pkg")
	err := os.MkdirAll(testPackagePath, 0755)
	assert.NoError(t, err)

	// Create a valid local.json file
	localJsonPath := filepath.Join(tempDir, "local.json")
	validJson := `{
		"distro": ["test_distro"],
		"featureLevel": 1,
		"packages": [
			{
				"id": "test-pkg",
				"name": "Test Package",
				"version": "1.0.0",
				"path": "` + testPackagePath + `",
				"installPath": "` + testPackagePath + `",
				"tags": ["test-tag"]
			}
		]
	}`
	validJson = strings.ReplaceAll(validJson, "\\", "\\\\")

	err = os.WriteFile(localJsonPath, []byte(validJson), 0644)
	assert.NoError(t, err)

	// Call ReadLocalInfo
	localInfo, err := ReadLocalInfo()

	assert.NoError(t, err, "should not error with valid file")
	assert.NotNil(t, localInfo, "should return valid localInfo")
	assert.Equal(t, localJsonPath, localInfo.MetaFile)
	assert.Equal(t, PackageLibraryFeatureLevel, localInfo.FeatureLevel)
	assert.Len(t, localInfo.Packages, 1, "should have one package")
	assert.Equal(t, "test-pkg", localInfo.Packages[0].Id)
	assert.Equal(t, "1.0.0", localInfo.Packages[0].Version)
}

// TestReadLocalInfo_InvalidJson tests ReadLocalInfo with invalid JSON
func TestReadLocalInfo_InvalidJson(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Override the cache directory temporarily
	originalCacheDir := downloadCacheDirectory
	downloadCacheDirectory = tempDir
	defer func() {
		downloadCacheDirectory = originalCacheDir
	}()

	// Create an invalid local.json file
	localJsonPath := filepath.Join(tempDir, "local.json")
	invalidJson := `{invalid json content`

	err := os.WriteFile(localJsonPath, []byte(invalidJson), 0644)
	assert.NoError(t, err)

	// Call ReadLocalInfo
	localInfo, err := ReadLocalInfo()

	assert.Error(t, err, "should error with invalid JSON")
	assert.Nil(t, localInfo, "should return nil on error")
	assert.Contains(t, err.Error(), "failed to parse local.json")
}

// TestReadLocalInfo_CleanupInvalidPaths tests that invalid package paths are removed
func TestReadLocalInfo_CleanupInvalidPaths(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Override the cache directory temporarily
	originalCacheDir := downloadCacheDirectory
	downloadCacheDirectory = tempDir
	defer func() {
		downloadCacheDirectory = originalCacheDir
	}()

	// Create only one valid test package path
	validPackagePath := filepath.Join(tempDir, "valid-pkg")
	err := os.MkdirAll(validPackagePath, 0755)
	assert.NoError(t, err)

	// Create a local.json with both valid and invalid package paths
	localJsonPath := filepath.Join(tempDir, "local.json")
	jsonWithInvalidPaths := `{
		"distro": ["test_distro"],
		"featureLevel": 1,
		"packages": [
			{
				"id": "valid-pkg",
				"version": "1.0.0",
				"installPath": "` + validPackagePath + `"
			},
			{
				"id": "invalid-pkg",
				"version": "1.0.0",
				"installPath": "/non/existent/path"
			}
		]
	}`
	jsonWithInvalidPaths = strings.ReplaceAll(jsonWithInvalidPaths, "\\", "\\\\")

	err = os.WriteFile(localJsonPath, []byte(jsonWithInvalidPaths), 0644)
	assert.NoError(t, err)

	// Call ReadLocalInfo
	localInfo, err := ReadLocalInfo()

	assert.NoError(t, err, "should not error")
	assert.NotNil(t, localInfo, "should return valid localInfo")
	assert.Len(t, localInfo.Packages, 1, "should have only one valid package")
	assert.Equal(t, "valid-pkg", localInfo.Packages[0].Id)

	// Verify the file was updated (invalid package removed)
	updatedData, err := os.ReadFile(localJsonPath)
	assert.NoError(t, err)
	assert.NotContains(t, string(updatedData), "invalid-pkg", "invalid package should be removed from file")
}

// TestReadLocalInfo_RemoveDuplicates tests that duplicate packages are removed
func TestReadLocalInfo_RemoveDuplicates(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Override the cache directory temporarily
	originalCacheDir := downloadCacheDirectory
	downloadCacheDirectory = tempDir
	defer func() {
		downloadCacheDirectory = originalCacheDir
	}()

	// Create a valid test package path
	testPackagePath := filepath.Join(tempDir, "test-pkg")
	err := os.MkdirAll(testPackagePath, 0755)
	assert.NoError(t, err)

	// Create a local.json with duplicate packages
	localJsonPath := filepath.Join(tempDir, "local.json")
	jsonWithDuplicates := `{
		"distro": ["test_distro"],
		"featureLevel": 1,
		"packages": [
			{
				"id": "test-pkg",
				"version": "1.0.0",
				"installPath": "` + testPackagePath + `"
			},
			{
				"id": "test-pkg",
				"version": "1.0.0",
				"installPath": "` + testPackagePath + `"
			},
			{
				"id": "different-pkg",
				"version": "2.0.0",
				"installPath": "` + testPackagePath + `"
			}
		]
	}`
	jsonWithDuplicates = strings.ReplaceAll(jsonWithDuplicates, "\\", "\\\\")

	err = os.WriteFile(localJsonPath, []byte(jsonWithDuplicates), 0644)
	assert.NoError(t, err)

	// Call ReadLocalInfo
	localInfo, err := ReadLocalInfo()

	assert.NoError(t, err, "should not error")
	assert.NotNil(t, localInfo, "should return valid localInfo")
	assert.Len(t, localInfo.Packages, 2, "should have only unique packages")

	// Verify we have both unique packages
	packageIds := make([]string, len(localInfo.Packages))
	for i, pkg := range localInfo.Packages {
		packageIds[i] = pkg.Id
	}
	assert.Contains(t, packageIds, "test-pkg")
	assert.Contains(t, packageIds, "different-pkg")
}

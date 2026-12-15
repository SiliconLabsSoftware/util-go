// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_pkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	testDirname   string
	testDataDir   string
	siteArrayTest [](*WingSite)
)

const localPkgs = `
{
  "distro": [ ],
  "featureLevel": 0,
  "metaFile": "",
  "packages": [ ]
}
`

func TestMain(m *testing.M) {
	testDirname = filepath.Join(os.TempDir(), "wing-test")
	os.RemoveAll(testDirname)

	err := os.MkdirAll(testDirname, os.ModePerm)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	testFilename := filepath.Join(testDirname, "local.json")
	if err := os.WriteFile(testFilename, []byte(localPkgs), os.ModePerm); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	testDataDir = filepath.Join(wd, "testdata", "install_testpackage")
	if _, err := os.Stat(testDataDir); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	siteArrayFilename := filepath.Join(wd, "testdata", "install_testpackage", "site_array.json")
	buf, err := os.ReadFile(siteArrayFilename)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err = json.Unmarshal(buf, &siteArrayTest); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	exitVal := m.Run()

	os.RemoveAll(testDirname)
	os.Exit(exitVal)
}

func setup() {
	SetDownloadCacheDirectory(testDirname)
	readRemoteInfoFn = readRemoteInfoTest
	downloadFileFromUrlFn = downloadFileFromUrlTest
	w_go.SetCancelToken(false)
}

func readRemoteInfoTest() ([](*WingSite), *url.URL, error) {
	return siteArrayTest, nil, nil
}

func CopyFileUtil(dst, src string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	os.Remove(dst)
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}
	return nil
}

func downloadFileFromUrlTest(urlAsString string, destinationPath string, sec *w_go.DownloadOptions, hash string) error {
	if sec == nil {
		return errors.New("sec options shall not be null")
	}
	fileNameSrc := filepath.Join(testDataDir, filepath.Base(destinationPath))
	return CopyFileUtil(destinationPath, fileNameSrc)
}

func downloadFileFromUrlCancelTest(urlAsString string, destinationPath string, sec *w_go.DownloadOptions, hash string) error {
	w_go.SetCancelToken(true)
	return nil
}

// single version package - only one version can be installed; the next installation overwrites previous one
func TestInstallPackageSingle(t *testing.T) {
	setup()
	//.zip files contains folder in root; all the content is inside of this folder
	const id = "test-single"
	expectedPath := filepath.Join(testDirname, id)
	expectedDownload := filepath.Join(testDirname, "test_single.zip")

	pkg, err := InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)

	idx := indexFunc(localInfo.Packages, id, "0.0.2")
	assert.True(t, idx == -1)
	idx = indexFunc(localInfo.Packages, id, "0.0.1")
	assert.True(t, idx != -1)
	assert.Equal(t, expectedPath, localInfo.Packages[idx].InstallPath)
	assert.Equal(t, filepath.Join(testDirname, "test_single.zip"), localInfo.Packages[idx].DownloadFile)

	downloadFileFromUrlFn = downloadFileFromUrlCancelTest
	pkg, err = InstallPackage(id, "0.0.2", true, nil, nil, nil, nil, nil)
	assert.Nil(t, pkg)
	assert.Nil(t, err)
}

// single version package - only one version can be installed; the next installation overwrites previous one
func TestInstallPackageSingleBomb(t *testing.T) {
	setup()
	//.zip file contains many files in the root folder
	const id = "test-single-bomb"
	expectedPath := filepath.Join(testDirname, id)
	expectedDownload := filepath.Join(testDirname, "test_single_bomb.zip")

	pkg, err := InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.2", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.NotNil(t, pkg)
	assert.Nil(t, err)
	assert.Equal(t, expectedPath, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownload, pkg.DownloadFile)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)

	idx := indexFunc(localInfo.Packages, id, "0.0.1")
	assert.True(t, idx == -1)
	idx = indexFunc(localInfo.Packages, id, "0.0.2")
	assert.True(t, idx != -1)
	assert.Equal(t, expectedPath, localInfo.Packages[idx].InstallPath)
	assert.Equal(t, filepath.Join(testDirname, "test_single_bomb.zip"), localInfo.Packages[idx].DownloadFile)

	downloadFileFromUrlFn = downloadFileFromUrlCancelTest
	pkg, err = InstallPackage(id, "0.0.1", true, nil, nil, nil, nil, nil)
	assert.Nil(t, pkg)
	assert.Nil(t, err)
}

// mulitple versions of packahe can be installed
func TestInstallPackageMulti(t *testing.T) {
	setup()
	//.zip files contains folder in root; all the content is inside of this folder
	const id = "test-multi"
	expectedPathv2 := filepath.Join(testDirname, "test-multi-v0.0.2", id)
	expectedPathv1 := filepath.Join(testDirname, "test-multi-v0.0.1", id)
	expectedDownloadV1 := filepath.Join(testDirname, "test-multi-v0.0.1.zip")
	expectedDownloadV2 := filepath.Join(testDirname, "test-multi-v0.0.2.zip")

	pkg, err := InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv2, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownloadV2, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv1, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownloadV1, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.2", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv2, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownloadV2, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv1, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownloadV1, pkg.DownloadFile)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)
	countV1 := 0
	countV2 := 0
	counttOther := 0

	for _, pkg := range localInfo.Packages {
		if pkg.Id == id {
			if pkg.Version == "0.0.1" {
				countV1++
			} else if pkg.Version == "0.0.2" {
				countV2++
			} else {
				counttOther++
			}
		}
	}
	assert.Equal(t, 1, countV1, "it musth be one test-multi/0.0.1 pkg")
	assert.Equal(t, 1, countV2, "it musth be one test-multi/0.0.2 pkg")
	assert.Equal(t, 0, counttOther, "it musth be no other versions for test-multi pkg")
}

func TestInstallPackageMultiBomb(t *testing.T) {
	setup()
	//.zip file contains many files in the root folder
	const id = "test-multi-bomb"
	expectedPathv2 := filepath.Join(testDirname, "test-multi-bomb-v0.0.2")
	expectedPathv1 := filepath.Join(testDirname, "test-multi-bomb-v0.0.1")
	expectedDownloadV1 := filepath.Join(testDirname, "test-multi-bomb-v0.0.1.zip")
	expectedDownloadV2 := filepath.Join(testDirname, "test-multi-bomb-v0.0.2.zip")

	pkg, err := InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv1, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownloadV1, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv2, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownloadV2, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.2", true, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv2, pkg.InstallPath)
	assert.Equal(t, "0.0.2", pkg.Version)
	assert.Equal(t, expectedDownloadV2, pkg.DownloadFile)

	pkg, err = InstallPackage(id, "0.0.1", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.NotNil(t, pkg)
	assert.Equal(t, expectedPathv1, pkg.InstallPath)
	assert.Equal(t, "0.0.1", pkg.Version)
	assert.Equal(t, expectedDownloadV1, pkg.DownloadFile)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)
	countV1 := 0
	countV2 := 0
	counttOther := 0

	for _, pkg := range localInfo.Packages {
		if pkg.Id == id {
			if pkg.Version == "0.0.1" {
				countV1++
			} else if pkg.Version == "0.0.2" {
				countV2++
			} else {
				counttOther++
			}
		}
	}
	assert.Equal(t, 1, countV1, "it musth be one test-multi/0.0.1 pkg")
	assert.Equal(t, 1, countV2, "it musth be one test-multi/0.0.2 pkg")
	assert.Equal(t, 0, counttOther, "it musth be no other versions for test-multi pkg")
}

func indexFunc(pkgs []*WingLocalPackage, id string, version string) int {
	for idx, p := range pkgs {
		if p.Id == id && p.Version == version {
			return idx
		}
	}
	return -1
}

func TestUrl(t *testing.T) {
	assert.Equal(t, "*", getExtension("*"))
	assert.Nil(t, doUnpack("", ""))
	ret, err := downloadArchive(&WingPackage{Url: "*"}, nil, "")
	assert.Equal(t, "", ret)
	assert.Nil(t, err)
}

func TestInstallAdapterFirmware(t *testing.T) {
	setup()

	const id = "adapter-firmware"
	pkg, err := InstallPackage(id, "", false, nil, nil, nil, nil, nil)
	assert.Nil(t, err)
	assert.Equal(t, "adapter-firmware", pkg.Id)
	assert.Equal(t, "0.15.11", pkg.Version)

	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)

	idx := indexFunc(localInfo.Packages, id, "0.15.11")
	assert.True(t, idx != -1)
}

func TestFindLocalPackageInInfo(t *testing.T) {
	// name the standard packages we will be using in the array so it is easier to refer to them later on.
	everDreamOneOhOh := WingLocalPackage{
		Id:      "ever_dream",
		Name:    "Ever Dream",
		Version: "1.0.0",
		Tags:    []string{"century_child"},
	}

	everDreamOneFiveOh := WingLocalPackage{
		Id:      "ever_dream",
		Name:    "Ever Dream",
		Version: "1.5.0",
	}

	everDreamTwoThreeOh := WingLocalPackage{
		Id:      "ever_dream",
		Name:    "Ever Dream",
		Version: "2.3.0",
	}

	amaranthOneOhOh := WingLocalPackage{
		Id:      "amaranth",
		Name:    "Amaranth",
		Version: "1.0.0",
	}

	// all test cases will use the given local info as a baseline, changing really only what is requested.
	standardPackages := []*WingLocalPackage{
		&everDreamOneOhOh,
		&everDreamOneFiveOh,
		&everDreamTwoThreeOh,
		&amaranthOneOhOh,
	}

	standardLocalInfo := WingLocalInfo{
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
		foundPackage *WingLocalPackage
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
	localInfo := &WingLocalInfo{
		Distro:       []string{"test_distro"},
		FeatureLevel: 1,
		MetaFile:     "none",
		Packages: []*WingLocalPackage{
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
	localInfo := &WingLocalInfo{
		Distro:       []string{"test_distro"},
		FeatureLevel: 1,
		MetaFile:     "none",
		Packages: []*WingLocalPackage{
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

func TestInitPaths(t *testing.T) {
	savedPaths := pathValues
	savedRoot := rootDistroUrl
	t.Cleanup(func() {
		pathValues = savedPaths
		rootDistroUrl = savedRoot
	})

	caller := map[string]string{
		"wingDistroUrl":  "http://example.test/wing/distro.json",
		"studioSiteRoot": "http://example.test/studio/",
	}
	InitPaths(caller)
	caller["wingDistroUrl"] = "http://example.test/mutated"

	if got := GetRootDistroUrl(); got != "http://example.test/wing/distro.json" {
		t.Fatalf("GetRootDistroUrl() = %q", got)
	}
	if got := pathValues["studioSiteRoot"]; got != "http://example.test/studio/" {
		t.Fatalf("studioSiteRoot = %q", got)
	}
	if got := pathValues["wingDistroUrl"]; got != "http://example.test/wing/distro.json" {
		t.Fatalf("wingDistroUrl = %q", got)
	}

	InitPaths(nil)
	if GetRootDistroUrl() != "" {
		t.Fatalf("GetRootDistroUrl() = %q, want empty", GetRootDistroUrl())
	}
	if got := pathValues["studioSiteRoot"]; got != "" {
		t.Fatalf("studioSiteRoot = %q, want empty", got)
	}
}

func TestBasicFunctionality(t *testing.T) {
	li, _ := ReadLocalInfo()
	if li == nil {
		t.Errorf("Local info should not be nil.")
	}
}

// Commented out because it requires a remote server to be available.
func _TestRemoteServer(t *testing.T) {
	site, url, err := ReadRemoteInfo()
	if site == nil {
		t.Errorf("Remote info should not be nil.")
	}
	if url == nil {
		t.Errorf("Remote info should not be nil.")
	}
	if err != nil {
		t.Error(err)
	}
}

// Commented out because it requires a remote server to be available.
func _TestLocalDistroFile(t *testing.T) {
	absPath, err := filepath.Abs("testdata/distro.json")
	if err != nil {
		t.Errorf("Error getting absolute path: %v", err)
	}
	fileURL := &url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(absPath),
	}
	SetRootDistroUrl(fileURL.String())
	site, url, err := ReadRemoteInfo()
	if url == nil || site == nil {
		t.Errorf("Remote info should not be nil: %v", fileURL.String())
	}
	if err != nil {
		t.Error(err)
	}
}

// NOTE: See install.go for TestMain setup!
// Things set from testMain
// testDirname : main testing directory
// We build off of that since that directory is cleaned on exit.

// Copies the test package installation example from testdata into the user local area where it would be
// recognised by installation code as 'being installed'.
// returns the working area for the test
func setupTestPackage(t *testing.T, testname string, versions ...string) string {
	uninstallWorkArea := filepath.Join(testDirname, "uninstall-test-"+testname)
	os.RemoveAll(uninstallWorkArea)
	SetDownloadCacheDirectory(uninstallWorkArea)

	// copy testdata contents.
	// the package is called test-single
	for _, vers := range versions {
		studioFolder := filepath.Join(uninstallWorkArea, "test-single-"+vers+"/studio")
		err := os.MkdirAll(studioFolder, os.ModeDir)
		if err != nil {
			t.Fatalf("Failed to create directories for test: %v", err)
		}
		copyFile(t, filepath.Join(studioFolder, "studio.txt"), "testdata/install_testpackage/test-single/studio/studio.txt")
		testSingleArchive := filepath.Join(uninstallWorkArea, "test_single-"+vers+".zip")
		copyFile(t, testSingleArchive, "testdata/install_testpackage/test_single.zip")
	}

	// Create a test-specific locals json
	localsJsonContent := `
{
  "distro": [],
  "featureLevel": 3,
  "metaFile": "",
  "packages": [
%s
  ]
}
`

	packageTemplate := `
  {
	"id": "test-single",
	"name": "always latest scenario",
	"os": "%s",
	"arch": "%s",
	"downloadFile": "%s",
	"installPath": "%s",
	"version": "%s",
	"forceClean": true
  }`

	// at the moment we only need to differ based on version, but the string substitution is still
	// available to switch os and architecture as needed.
	localsJson, err := os.Create(filepath.Join(uninstallWorkArea, "local.json"))
	if err != nil {
		t.Fatalf("Could not set up test data for uninstall test: %v", err)
	}

	defer localsJson.Close()

	// make the test packages based on the template
	var testPackages strings.Builder
	for i, ver := range versions {
		testPackages.WriteString(fmt.Sprintf(packageTemplate,
			"", // os
			"", // architecture
			doubleBackslash(absOrFail(t, filepath.Join(uninstallWorkArea, "test_single-"+ver+".zip"))), // downloadFile
			doubleBackslash(absOrFail(t, filepath.Join(uninstallWorkArea, "test-single-"+ver))),        // installPath
			ver, // version
		))
		if i != len(versions)-1 {
			testPackages.WriteString(",")
		}
	}

	localsJson.WriteString(fmt.Sprintf(localsJsonContent, testPackages.String()))

	return uninstallWorkArea
}

// Absolute path or fails the test
func absOrFail(t *testing.T, relPath string) string {
	abs, err := filepath.Abs(relPath)
	if err != nil {
		t.Fatalf("Could not set up test data -- failure to get absolute path from %s: %v", relPath, err)
	}
	return abs
}

// assumes no special \ characters. Doubles up every \ in a path if \ is used. As such
// is primarily relevant for Windows to prevent tests from failing due to incorrectly encoded
// JSON.
func doubleBackslash(path string) string {
	return strings.ReplaceAll(path, "\\", "\\\\")
}

// dumb file copy function for test. Replace with os.CopyFS in go 1.23+
// does not perform a lot of safety checks because its only intended to be used with
// tests where we expect, as part of the test, the source/dest are not stupid values.
func copyFile(t *testing.T, dest string, source string) {
	sourceFile, err := os.Open(source)
	if err != nil {
		t.Fatalf("Source file open failure: could not copy %s to %s: %v", source, dest, err)
	}
	defer sourceFile.Close()

	destination, err := os.Create(dest)
	if err != nil {
		t.Fatalf("Destination file creation failure: could not copy %s to %s: %v", source, dest, err)
	}
	defer destination.Close()

	// Actually perform the copy
	_, err = io.Copy(destination, sourceFile)
	if err != nil {
		t.Fatalf("Could not copy %s to %s: %v", source, dest, err)
	}
}

// confirms if the test package exists. Returns error if it doesnt -- if this is used to confirm test setup, calling test
// should fail-fast. For test setup purposes, returns the locations it knows the test folder and archive should be
func confirmTestPackageExists(workingDir string, version string) (testPackageData, error) {
	singleTestFolder := filepath.Join(workingDir, "test-single-"+version)
	singleTestArchive := filepath.Join(workingDir, "test_single-"+version+".zip")
	if _, err := os.Stat(singleTestFolder); os.IsNotExist(err) {
		return testPackageData{}, fmt.Errorf("test-package installation doesn't exist at %s", singleTestFolder)
	}

	if _, err := os.Stat(singleTestArchive); os.IsNotExist(err) {
		return testPackageData{}, fmt.Errorf("test-package archive doesn't exist at %s", singleTestArchive)
	}

	return testPackageData{
		folder:  singleTestFolder,
		archive: singleTestArchive,
		version: version,
	}, nil
}

type testPackageData struct {
	folder  string
	archive string
	version string
}

// -------------------------------------- Actual Tests ----------------------------------------

// a package exists on disk, we ask to uninstall it, and it isn't on disk any more.
// A nearby package of a different version must be untouched.
func TestUninstallPackageSimple(t *testing.T) {
	t.Skip("Blows up on Wing CI during temporary local file creation. Skipped until it can be investigated.")

	type testCase struct {
		caseDescription string
		// inputs
		uninstallId      string
		uninstallVersion string

		// expected outputs
		uninstalledPackage WingLocalPackage
	}

	testCases := []testCase{
		{
			caseDescription:  "uninstall based on a direct id/version ref",
			uninstallId:      "test-single",
			uninstallVersion: "0.0.1",
			uninstalledPackage: WingLocalPackage{
				Id:      "test-single",
				Version: "0.0.1",
			},
		},
		{
			caseDescription:  "uninstall just on id, and remove only the latest version",
			uninstallId:      "test-single",
			uninstallVersion: "",
			uninstalledPackage: WingLocalPackage{
				Id:      "test-single",
				Version: "0.0.2",
			},
		},
	}

	// hardcoded versions that are at least available to be uninstalled for each case
	availableVersions := []string{"0.0.1", "0.0.2"}

	for _, testCase := range testCases {
		workingDir := setupTestPackage(t, "simple", "0.0.1", "0.0.2")

		var testPackageLocations testPackageData
		var err error
		for index, availVersion := range availableVersions {
			loc, err := confirmTestPackageExists(workingDir, availVersion)
			require.Nil(t, err, "Test setup issue for "+availVersion+" on case "+testCase.caseDescription)
			// no version set for uninstall test -- uninstalling latest, which is going to be the last in this loop.
			// otherwise, if we have the right version, set the package location of what we are expecting to be removed.
			if (testCase.uninstallVersion == availVersion) || (testCase.uninstallVersion == "" && index == len(availableVersions)-1) {
				testPackageLocations = loc
			}
		}

		resultPkg, err := UninstallPackage(testCase.uninstallId, testCase.uninstallVersion, false, true)
		assert.Nil(t, err, "case: "+testCase.caseDescription)
		if assert.NotNil(t, resultPkg) {
			assert.Equal(t, testPackageLocations.version, resultPkg.Version)

			if _, err := os.Stat(testPackageLocations.folder); err == nil {
				t.Errorf("case '%s', expecting the package to have been removed, but folder remained: %s", testCase.caseDescription, testPackageLocations.folder)
			}

			if _, err := os.Stat(testPackageLocations.archive); err == nil {
				t.Errorf("case '%s', expecting the package archive to have been removed, but file remained: %s", testCase.caseDescription, testPackageLocations.archive)
			}
		}

		// locals.json better not reference this package any more. But, it must STILL reference all other versions -- after all, we
		// didn't ask to uninstall those.
		localInfo, err := ReadLocalInfo()
		assert.Nil(t, err, "case: "+testCase.caseDescription)

		if assert.Equal(t, len(availableVersions)-1, len(localInfo.Packages), "case: "+testCase.caseDescription) {
			// make sure every available version save for the one we uninstalled is part of the locals data.
			for _, nextVer := range availableVersions {
				if nextVer == testPackageLocations.version {
					continue
				}

				found := false
				for _, nextPkg := range localInfo.Packages {
					if nextVer == nextPkg.Version {
						found = true
						break
					}
				}

				assert.True(t, found, "case: "+testCase.caseDescription+": locals was missing the not-supposed-to-be-uninstalled version "+nextVer)
			}
		}

		// We already uninstalled it, so attempting to uninstall it again should uninstall nothing.
		// This only matters if version is specified. If not, we would just naturally install the next highest version, so this test is only run for
		// specific version cases
		if testCase.uninstallVersion != "" {
			_, err = UninstallPackage(testCase.uninstallId, testCase.uninstallVersion, false, true)
			if assert.NotNil(t, err) {
				if !strings.Contains(err.Error(), "package "+testCase.uninstallId+" could not be found") {
					t.Errorf("Unexpected error content: %v", err)
				}
			}
		}
	}
}

// When attempting to uninstall the test package, we fail because we keep asking for different things. The test package
// must NOT be uninstalled since we didn't ask for it specifically.
func TestUninstallTargetIncorrect(t *testing.T) {
	t.Skip("Blows up on Wing CI during temporary local file creation. Skipped until it can be investigated.")
	workingDir := setupTestPackage(t, "simple", "0.0.1")
	localInfo, err := ReadLocalInfo()
	assert.Nil(t, err)
	assert.NotNil(t, localInfo)

	if _, err = confirmTestPackageExists(workingDir, "0.0.1"); err != nil {
		t.Fatalf("Test setup issue: %v", err)
	}

	// Wrong version! The package should not be uninstalled. Since the package input comes from the locals,
	resultPkg, err := UninstallPackage("test-single", "0.0.7", false, true)
	assert.NotNil(t, err)
	assert.Nil(t, resultPkg)

	_, err = confirmTestPackageExists(workingDir, "0.0.1")
	assert.Nil(t, err)
}

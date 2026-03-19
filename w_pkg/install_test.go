/*
Copyright © 2024 Silicon Labs
*/
package w_pkg

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"silabs/wing/w_api"
	"silabs/wing/w_go"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	testDirname   string
	testDataDir   string
	siteArrayTest [](*w_api.WingSite)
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

func readRemoteInfoTest() ([](*w_api.WingSite), *url.URL, error) {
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

func indexFunc(pkgs []*w_api.WingLocalPackage, id string, version string) int {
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
	ret, err := downloadArchive(&w_api.WingPackage{Url: "*"}, nil, "")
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

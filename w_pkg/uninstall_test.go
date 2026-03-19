package w_pkg

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"silabs/wing/w_api"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
		uninstalledPackage w_api.WingLocalPackage
	}

	testCases := []testCase{
		{
			caseDescription:  "uninstall based on a direct id/version ref",
			uninstallId:      "test-single",
			uninstallVersion: "0.0.1",
			uninstalledPackage: w_api.WingLocalPackage{
				Id:      "test-single",
				Version: "0.0.1",
			},
		},
		{
			caseDescription:  "uninstall just on id, and remove only the latest version",
			uninstallId:      "test-single",
			uninstallVersion: "",
			uninstalledPackage: w_api.WingLocalPackage{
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

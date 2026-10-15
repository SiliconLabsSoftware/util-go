/*
Copyright © 2023 Silicon Labs
*/

package w_go

import (
	"strings"
	"testing"
)

func TestProgress(t *testing.T) {
	tot := 25
	for c := 0; c <= tot; c++ {
		t.Logf("\r%s", ProgressIndicator(c, tot))
	}
}

func TestActivity(t *testing.T) {
	tot := 25
	for c := 0; c < tot; c++ {
		t.Logf("\r%s", ActivityIndicator(c))
	}
}

func TestBackupFileName(t *testing.T) {
	path := "/tmp/test.txt"
	name := CreateBackupFileName(path, 0)
	t.Logf("Backup file name: %s", name)
	if name == path {
		t.Error("Backup file name should not be the same as the original file name")
	}
	if !strings.HasSuffix(name, ".txt") {
		t.Error("Backup file name should have the same extension as the original file")
	}

	name = CreateBackupFileName(path, 33)
	if !strings.Contains(name, "_33") {
		t.Error("Backup file name should have the 33 in it.")
	}

}

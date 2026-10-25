/*
Copyright © 2025 Silicon Labs
*/

package w_go

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHashFileMatchesHash(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}
	testDir := filepath.Join(filepath.Dir(wd), "w_pkg", "testdata", "install_testpackage")
	target1 := filepath.Join(testDir, "test_single.zip")
	hashRaw, err := hashFile(target1)
	hash := hex.EncodeToString(hashRaw)
	if err != nil {
		t.Fatalf("Failed to get hash file %s: %v", target1, err)
	}
	hashFinal := fmt.Sprintf("%s-%s", supportedHashType, string(hash))
	res, err := HashFileMatches(target1, hashFinal)
	assert.Nil(t, err)
	assert.True(t, res)

	target2 := filepath.Join(testDir, "test_single_bomb.zip")
	res, err = HashFileMatches(target2, hashFinal)
	assert.Nil(t, err)
	assert.False(t, res)
}

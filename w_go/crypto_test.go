/*
Copyright © 2025 Silicon Labs
*/

package w_go

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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

func TestHashFileMatchesSignature(t *testing.T) {
	publicKey = publicKeyTest
	defer func() {
		publicKey = publicKeyConst
	}()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}
	testDir := filepath.Join(filepath.Dir(wd), "w_pkg", "testdata", "install_testpackage")
	target1 := filepath.Join(testDir, "test_single.zip")
	signatureRaw, err := createSignatureForTest(target1)
	if err != nil {
		t.Fatalf("Failed to get signature for file %s: %v", target1, err)
	}
	signature := fmt.Sprintf("%s-%s", silabsSignature, signatureRaw)

	res, err := HashFileMatches(target1, signature)
	assert.Nil(t, err)
	assert.True(t, res)

	target2 := filepath.Join(testDir, "test_single_bomb.zip")
	res, err = HashFileMatches(target2, signature)
	assert.NotNil(t, err)
	assert.False(t, res)
}

const privateKeyTest = `-----BEGIN PRIVATE KEY-----
MIICdgIBADANBgkqhkiG9w0BAQEFAASCAmAwggJcAgEAAoGBAL4I4xhZh6rCvhjE
wsGmVLxRfhWgejGCcupt/jWrsKa+9O2eNGq9ZSo2mJMWvE8H7ZgFp//SQOgwuscp
a8SGlUjIk9BzmBz80ZpnTOvJNm8MAHxulz0U9ttECeL0TRc36TMxHiLspo3+tkvW
uoFzJMAN4FNDS9Sr3jenqV5GZGBlAgMBAAECgYAdLGYYnd369AyU5tfzPKKzilst
3MYFhb44iQxGlwX2g0g8llX7sPmv4lPH+OyNwWzTMsMYveFjA+AYpR47PGH8V6rq
aKEW9Ke8IjfHFM+4jCoQsgaPZTQd1kWLqHIcS5hVxoCTL8bHEwidW1031EZws1AH
zjUhnM9aP1cHUXjZnQJBAOcXQWT1jgjkJoQEApOL5zoEBNutO/n8jEM4W2MrNOhR
0MZMG9y5F1OUOr98sXwyOulDh1ewDjHzjB5clgzjAssCQQDShLmCuhR311i2yLzr
tAMncIy9276ZRc1gqMTQEC5Y8GGBYYtKMnK6tpP6tAYfwQFR4rdAzJvBhOo29B2h
SlOPAkA60MhsEbNcv/StlPey5eCr+2nhH24sagKo+ScJTm3g0zH3xlcxDkrJkuiA
5BOoMICd7fn8b2qte/cloxrtnLmRAkBCzRMAxINSM+dWuQQZ1xlZHoHKjTxB7sBo
96TcUQYj+sM2BvnoJXH6hY0XdKCs2tXMYiC8UzDpi3+2yGfOkoNJAkEA0CDykNvL
0UkkTNaiyJoTxrpenZqpmyKaqQ6fYl9THtnyEAAh9oSEa9ZWMB0ql+ecCQwuVUB/
nvjJoOqtxfHEpg==
-----END PRIVATE KEY-----`

const publicKeyTest = `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQC+COMYWYeqwr4YxMLBplS8UX4V
oHoxgnLqbf41q7CmvvTtnjRqvWUqNpiTFrxPB+2YBaf/0kDoMLrHKWvEhpVIyJPQ
c5gc/NGaZ0zryTZvDAB8bpc9FPbbRAni9E0XN+kzMR4i7KaN/rZL1rqBcyTADeBT
Q0vUq943p6leRmRgZQIDAQAB
-----END PUBLIC KEY-----`

func createSignatureForTest(targetFileName string) (string, error) {
	// Create your payload
	payload, err := os.ReadFile(targetFileName)
	if err != nil {
		return "", fmt.Errorf("read binary data: %w", err)
	}

	// Hash the payload (this returns a [32]byte which we'll convert to a []byte later)
	hash := sha256.Sum256(payload)

	// Read the private key file
	// privateKeyBytes, err := os.ReadFile("C:\\Egor\\temp\\crypto\\private_key.pem")
	// if err != nil {
	// 	return fmt.Errorf("failed to load private key: %s", err)
	// }
	privateKeyBytes := []byte(privateKeyTest)

	// Decode the key into a "block"
	privateBlock, _ := pem.Decode(privateKeyBytes)
	if privateBlock == nil || privateBlock.Type != "PRIVATE KEY" {
		return "", fmt.Errorf("failed to decode PEM block containing private key")
	}

	// Parse the private key from the block
	privateKey, err := x509.ParsePKCS8PrivateKey(privateBlock.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key type: %w", err)
	}

	// Check the type of the key
	if _, ok := privateKey.(*rsa.PrivateKey); !ok {
		return "", fmt.Errorf("invalid key type: %s", reflect.TypeOf(privateKey))
	}

	// Sign the hash with the client's private key using PSS
	signatureRaw, err := rsa.SignPSS(rand.Reader, privateKey.(*rsa.PrivateKey), crypto.SHA256, hash[:], nil)
	if err != nil {
		return "", fmt.Errorf("signing error: %w", err)
	}

	// Encode the signature to base64 for easy transport
	signature := base64.StdEncoding.EncodeToString(signatureRaw)

	// if err = os.WriteFile("C:\\Egor\\temp\\crypto\\test_single.sig", []byte(signature), 0644); err != nil {
	// 	return err
	// }
	//fmt.Println("Saved to C:\\Egor\\temp\\crypto\\test_single.sig")

	return signature, nil
}

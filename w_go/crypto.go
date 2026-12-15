// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"

	"golang.org/x/exp/slices"
)

const supportedHashType string = "sha256"
const silabsSignature string = "silabs"

// Returns true if hashes match, or false if they don't.
func HashFileMatches(path string, hash string) (bool, error) {
	tokens := strings.Split(hash, "-")
	if len(tokens) != 2 {
		return false, errors.New("hash format should be <hashType>-<hashContent>")
	}
	if tokens[0] == supportedHashType {
		return verifyHash(path, tokens[1])
	} else if tokens[0] == silabsSignature {
		return verifySignature(path, tokens[1])
	} else {
		return false, fmt.Errorf("unsupported hash type: '%s', supported type is '%s'", tokens[0], supportedHashType)
	}
}

// Returns true if bytes hash matches the given hash and false if they don't.
func HashBytesMatch(data []byte, hash string) (bool, error) {
	h, err := stringToHash(hash)
	if err != nil {
		return false, err
	}

	bytesHash := hashBytes(data)

	return slices.Equal(bytesHash, h), nil
}

// Reads in a file and calculates a hash.
func HashFile(path string) (string, error) {
	h, err := hashFile(path)
	if err != nil {
		return "", err
	}
	return hashToString(h), nil
}

// Underlying hashing function that returns a byte array.
func hashFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}

	return h.Sum(nil), nil
}

// Takes in a byte array and calculates its hash.
func HashBytes(data []byte) string {
	return hashToString(hashBytes(data))
}

// Takes in a byte array and calculates its hash.
func hashBytes(data []byte) []byte {
	hash := sha256.New()
	return hash.Sum(data)
}

// Converts the binary hash that is returned by the Hash function to a string
func hashToString(data []byte) string {
	hashContent := hex.EncodeToString(data)
	hashType := supportedHashType
	return hashType + "-" + hashContent
}

// Converts a string hash representation to a binary hash
func stringToHash(data string) ([]byte, error) {
	tokens := strings.Split(data, "-")
	if len(tokens) != 2 {
		return nil, errors.New("hash format should be <hashType>-<hashContent>")
	}

	if tokens[0] == supportedHashType {
		return hex.DecodeString(tokens[1])
	} else {
		return nil, fmt.Errorf("unsupported hash type: '%s', supported type is '%s'", tokens[0], supportedHashType)
	}

}

func verifyHash(path string, hash string) (bool, error) {
	h, err := hex.DecodeString(hash)
	if err != nil {
		return false, err
	}
	fileHash, err := hashFile(path)
	if err != nil {
		return false, err
	}
	return slices.Equal(fileHash, h), nil
}

func verifySignature(targetFileName string, signature string) (bool, error) {
	// Create the payload you want to verify (this should be constructed the same way as it is when signed)
	payload, err := os.ReadFile(targetFileName)
	if err != nil {
		return false, fmt.Errorf("verifySignature: error reading file: %s: %w", targetFileName, err)
	}

	// Hash the payload (this returns a [32]byte which we'll convert to a []byte later)
	hash := sha256.Sum256(payload)

	// Read the public key file
	// publicKeyBytes, err := os.ReadFile("C:\\Egor\\temp\\crypto\\public_key.pem")
	// if err != nil {
	// 	return fmt.Errorf("failed to load public key: %s", err)
	// }
	publicKeyBytes := []byte(publicKey)

	// Decode the public key into a "block"
	publicBlock, _ := pem.Decode(publicKeyBytes)
	if publicBlock == nil || publicBlock.Type != "PUBLIC KEY" {
		return false, fmt.Errorf("verifySignature: failed to decode PEM block containing public key")
	}

	// Parse the public key
	publicKey, err := x509.ParsePKIXPublicKey(publicBlock.Bytes)
	if err != nil {
		return false, fmt.Errorf("verifySignature: parse cert: %w", err)
	}

	// Check the type of the key
	if _, ok := publicKey.(*rsa.PublicKey); !ok {
		return false, fmt.Errorf("verifySignature: invalid key type: %s", reflect.TypeOf(publicKey))
	}

	// Decode the signature from base64
	signatureDecoded, err := base64.StdEncoding.DecodeString(string(signature))
	if err != nil {
		return false, fmt.Errorf("verifySignature: decode signature: %w", err)
	}

	// Verify the signature with the client's public key using PSS
	err = rsa.VerifyPSS(publicKey.(*rsa.PublicKey), crypto.SHA256, hash[:], signatureDecoded, nil)
	if err != nil {
		return false, fmt.Errorf("verifySignature: invalid signature: %w", err)
	}

	return true, nil
}

const publicKeyConst = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA41WMqWk+XWXe3/kwhGxL
QzIt7QDEdjemILavthAOUwDehBy8q1+CSbJ4mWQ5EZJTr6fKLO90SbfEisA0++d1
GIh0c8oUE0hgQVIsMgSM8TpxOWUcbN/ACi9P+U9XkdSp7bZNG9EN/SrdjstkhbvM
PAH2stm9FVmUxztaj6lG3WtYLZDVSZHMTsp0WlqENlgG3f27VvmyJnVp4wV6N8Tt
q4l2ZlK1FJlcv2jE+wQYr/n6eUFFDrf3jDqXCQ1KQqUaCTyQLtrIYnFnQ3Rockjn
g8nj/h40N86njItJzrVgmF8dSAFvZO8xuMTiibJo6GgnngXcqOdJZRJHzT0mRsNd
WQIDAQAB
-----END PUBLIC KEY-----`

var publicKey = publicKeyConst

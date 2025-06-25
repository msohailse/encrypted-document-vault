package tests

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"ev/services"

	"github.com/stretchr/testify/assert"
)

func TestEncryptStream(t *testing.T) {
	// Generate a random key
	key := make([]byte, aes.BlockSize)
	_, err := rand.Read(key)
	assert.NoError(t, err, "Should generate random key")

	// Test data
	originalData := []byte("Hello, World! This is a test message for encryption.")
	input := bytes.NewReader(originalData)
	var output bytes.Buffer

	// Test encryption
	err = services.EncryptStream(key, input, &output)
	assert.NoError(t, err, "Encryption should succeed")

	// Verify output is not empty and different from input
	encryptedData := output.Bytes()
	assert.NotEmpty(t, encryptedData, "Encrypted data should not be empty")
	assert.NotEqual(t, originalData, encryptedData, "Encrypted data should be different from original")

	// Verify output contains IV (first 16 bytes)
	assert.GreaterOrEqual(t, len(encryptedData), aes.BlockSize, "Encrypted data should contain IV")
}

func TestEncryptStreamWithEmptyData(t *testing.T) {
	// Generate a random key
	key := make([]byte, aes.BlockSize)
	_, err := rand.Read(key)
	assert.NoError(t, err, "Should generate random key")

	// Test with empty data
	input := bytes.NewReader([]byte{})
	var output bytes.Buffer

	// Test encryption
	err = services.EncryptStream(key, input, &output)
	assert.NoError(t, err, "Encryption should succeed with empty data")

	// Verify output contains only IV
	encryptedData := output.Bytes()
	assert.Equal(t, aes.BlockSize, len(encryptedData), "Should contain only IV for empty data")
}

func TestDecryptFile(t *testing.T) {
	// Create temporary directory for test files
	tempDir := t.TempDir()

	// Generate a random key
	key := make([]byte, aes.BlockSize)
	_, err := rand.Read(key)
	assert.NoError(t, err, "Should generate random key")

	// Create test file
	testData := []byte("This is test data for decryption")
	testFilePath := filepath.Join(tempDir, "test.txt")
	err = os.WriteFile(testFilePath, testData, 0644)
	assert.NoError(t, err, "Should create test file")

	// Encrypt the test file
	encryptedFilePath := filepath.Join(tempDir, "test.encrypted")
	encryptedFile, err := os.Create(encryptedFilePath)
	assert.NoError(t, err, "Should create encrypted file")

	inputFile, err := os.Open(testFilePath)
	assert.NoError(t, err, "Should open test file")

	err = services.EncryptStream(key, inputFile, encryptedFile)
	assert.NoError(t, err, "Should encrypt file")

	inputFile.Close()
	encryptedFile.Close()

	// Decrypt the file
	decryptedFilePath := filepath.Join(tempDir, "test.decrypted")
	err = services.DecryptFile(key, encryptedFilePath, decryptedFilePath)
	assert.NoError(t, err, "Should decrypt file")

	// Verify decrypted content
	decryptedData, err := os.ReadFile(decryptedFilePath)
	assert.NoError(t, err, "Should read decrypted file")
	assert.Equal(t, testData, decryptedData, "Decrypted data should match original")
}

func TestEnsureDir(t *testing.T) {
	tempDir := t.TempDir()

	// Test creating new directory
	newDir := filepath.Join(tempDir, "newdir")
	err := services.EnsureDir(newDir)
	assert.NoError(t, err, "Should create new directory")

	// Verify directory exists
	info, err := os.Stat(newDir)
	assert.NoError(t, err, "Directory should exist")
	assert.True(t, info.IsDir(), "Should be a directory")

	// Test creating nested directory
	nestedDir := filepath.Join(tempDir, "parent", "child", "grandchild")
	err = services.EnsureDir(nestedDir)
	assert.NoError(t, err, "Should create nested directory")

	// Verify nested directory exists
	info, err = os.Stat(nestedDir)
	assert.NoError(t, err, "Nested directory should exist")
	assert.True(t, info.IsDir(), "Should be a directory")

	// Test with existing directory (should not error)
	err = services.EnsureDir(newDir)
	assert.NoError(t, err, "Should not error for existing directory")
}

func TestEnsureDirWithFileConflict(t *testing.T) {
	tempDir := t.TempDir()

	// Create a file
	filePath := filepath.Join(tempDir, "testfile.txt")
	err := os.WriteFile(filePath, []byte("test"), 0644)
	assert.NoError(t, err, "Should create test file")

	// Try to create directory with same name (should fail)
	err = services.EnsureDir(filePath)
	assert.Error(t, err, "Should fail when trying to create directory with same name as file")
}

func TestEncryptStreamWithLargeData(t *testing.T) {
	// Generate a random key
	key := make([]byte, aes.BlockSize)
	_, err := rand.Read(key)
	assert.NoError(t, err, "Should generate random key")

	// Create large test data (1MB)
	largeData := make([]byte, 1024*1024)
	_, err = rand.Read(largeData)
	assert.NoError(t, err, "Should generate large random data")

	input := bytes.NewReader(largeData)
	var output bytes.Buffer

	// Test encryption
	err = services.EncryptStream(key, input, &output)
	assert.NoError(t, err, "Encryption should succeed with large data")

	// Verify output
	encryptedData := output.Bytes()
	assert.NotEmpty(t, encryptedData, "Encrypted data should not be empty")
	assert.NotEqual(t, largeData, encryptedData, "Encrypted data should be different from original")
	assert.GreaterOrEqual(t, len(encryptedData), len(largeData)+aes.BlockSize, "Encrypted data should be larger than original (due to IV)")
}

func TestDecryptFileWithLargeData(t *testing.T) {
	// Create temporary directory for test files
	tempDir := t.TempDir()

	// Generate a random key
	key := make([]byte, aes.BlockSize)
	_, err := rand.Read(key)
	assert.NoError(t, err, "Should generate random key")

	// Create large test file (100KB)
	largeData := make([]byte, 100*1024)
	_, err = rand.Read(largeData)
	assert.NoError(t, err, "Should generate large random data")

	testFilePath := filepath.Join(tempDir, "large_test.bin")
	err = os.WriteFile(testFilePath, largeData, 0644)
	assert.NoError(t, err, "Should create large test file")

	// Encrypt the test file
	encryptedFilePath := filepath.Join(tempDir, "large_test.encrypted")
	encryptedFile, err := os.Create(encryptedFilePath)
	assert.NoError(t, err, "Should create encrypted file")

	inputFile, err := os.Open(testFilePath)
	assert.NoError(t, err, "Should open test file")

	err = services.EncryptStream(key, inputFile, encryptedFile)
	assert.NoError(t, err, "Should encrypt large file")

	inputFile.Close()
	encryptedFile.Close()

	// Decrypt the file
	decryptedFilePath := filepath.Join(tempDir, "large_test.decrypted")
	err = services.DecryptFile(key, encryptedFilePath, decryptedFilePath)
	assert.NoError(t, err, "Should decrypt large file")

	// Verify decrypted content
	decryptedData, err := os.ReadFile(decryptedFilePath)
	assert.NoError(t, err, "Should read decrypted file")
	assert.Equal(t, largeData, decryptedData, "Decrypted data should match original")
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	// Test with different key sizes
	keySizes := []int{16, 24, 32} // AES-128, AES-192, AES-256

	for _, keySize := range keySizes {
		t.Run(fmt.Sprintf("KeySize_%d", keySize), func(t *testing.T) {
			// Generate key
			key := make([]byte, keySize)
			_, err := rand.Read(key)
			assert.NoError(t, err, "Should generate key successfully")

			// Test data
			testData := []byte(fmt.Sprintf("Test data for key size %d", keySize))

			// Encrypt
			var encrypted bytes.Buffer
			err = services.EncryptStream(key, bytes.NewReader(testData), &encrypted)
			assert.NoError(t, err, "Encryption should succeed")

			// Decrypt
			var decrypted bytes.Buffer
			// Use stream decryption for testing
			block, err := aes.NewCipher(key)
			assert.NoError(t, err, "Should create cipher")

			encryptedBytes := encrypted.Bytes()
			iv := encryptedBytes[:aes.BlockSize]
			ciphertext := encryptedBytes[aes.BlockSize:]

			stream := cipher.NewCFBDecrypter(block, iv)
			reader := &cipher.StreamReader{S: stream, R: bytes.NewReader(ciphertext)}

			_, err = io.Copy(&decrypted, reader)
			assert.NoError(t, err, "Decryption should succeed")

			// Verify
			assert.Equal(t, testData, decrypted.Bytes(), "Round trip should preserve data")
		})
	}
}

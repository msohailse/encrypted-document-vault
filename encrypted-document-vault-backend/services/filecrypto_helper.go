package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"ev/repositories"
	"fmt"
	"io"
	"os"
)

type EncryptedFileService struct {
	FileRepo      repositories.FileRepository
	EncryptionKey []byte
}

type DecryptedFile struct {
	Name string `json:"name"`
	Data string `json:"data"` // base64 encoded
}

func NewEncryptedFileService(fileRepo repositories.FileRepository, key []byte) *EncryptedFileService {
	return &EncryptedFileService{
		FileRepo:      fileRepo,
		EncryptionKey: key,
	}
}

func EncryptStream(key []byte, in io.Reader, out io.Writer) error {
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return err
	}
	if _, err := out.Write(iv); err != nil {
		return err
	}
	stream := cipher.NewCFBEncrypter(block, iv)
	writer := &cipher.StreamWriter{S: stream, W: out}
	_, err = io.Copy(writer, in)
	return err
}

func EnsureDir(dirName string) error {
	info, err := os.Stat(dirName)
	if os.IsNotExist(err) {
		return os.MkdirAll(dirName, os.ModePerm)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s exists but is not a directory", dirName)
	}
	return nil
}

func DecryptFile(key []byte, filePath string, decryptedPath string) error {
	in, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(decryptedPath)
	if err != nil {
		return err
	}
	defer out.Close()

	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}

	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(in, iv); err != nil {
		return err
	}

	stream := cipher.NewCFBDecrypter(block, iv)
	reader := &cipher.StreamReader{S: stream, R: in}
	_, err = io.Copy(out, reader)
	return err
}

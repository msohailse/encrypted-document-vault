package controllers

import (
	"encoding/hex"
	"ev/models"
	"ev/repositories"
	"ev/services"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type FileController struct {
	FileRepo repositories.FileRepository
	UserRepo repositories.UserRepository
}

func NewFileController(fileRepo repositories.FileRepository, userRepo repositories.UserRepository) *FileController {
	return &FileController{
		FileRepo: fileRepo,
		UserRepo: userRepo,
	}
}

// GetAllFiles retrieves all files
func (fc *FileController) GetAllFilesByUserId(c *gin.Context) {
	userIdStr := c.Param("userID")
	if userIdStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userID parameter is required"})
		return
	}
	userId, err := primitive.ObjectIDFromHex(userIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid userID"})
		return
	}
	ctx := c.Request.Context()
	files, err := fc.FileRepo.GetFileByUserId(ctx, userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
		return
	}
	c.JSON(http.StatusOK, files)
}

// GetFileById retrieves a file by ID
func (fc *FileController) GetFileById(c *gin.Context) {
	idStr := c.Param("fileID")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}
	file, err := fc.FileRepo.GetById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}
	user, err := fc.UserRepo.GetById(c.Request.Context(), file.UserId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found for this file"})
		return
	}
	keyBytes, err := hex.DecodeString(user.EncryptionKey)
	if err != nil {
		c.JSON(500, gin.H{"error": "Invalid encryption key"})
		return
	}
	decryptedPath := file.Path + ".decrypted.tmp"
	if err := services.DecryptFile(keyBytes, file.Path, decryptedPath); err != nil {
		c.JSON(500, gin.H{"error": "Decryption failed"})
		return
	}
	content, err := os.ReadFile(decryptedPath)
	if err != nil {
		os.Remove(decryptedPath)
		c.JSON(500, gin.H{"error": "Failed to read decrypted file"})
		return
	}
	os.Remove(decryptedPath)
	c.Header("Content-Disposition", "inline; filename="+file.Name)
	c.Data(http.StatusOK, "application/octet-stream", content)
}

// DeleteFileById deletes a file by ID
func (fc *FileController) DeleteFileById(c *gin.Context) {
	idStr := c.Param("fileID")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
		return
	}

	err = fc.FileRepo.DeleteById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
}

// UploadFile uploads a file by ID
func (fc *FileController) UploadFile(c *gin.Context) {
	userIdStr := c.PostForm("userID")
	if userIdStr == "" {
		c.JSON(400, gin.H{"error": "userID is required"})
		return
	}
	userId, err := primitive.ObjectIDFromHex(userIdStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid userID"})
		return
	}
	user, err := fc.UserRepo.GetById(c.Request.Context(), userId)
	if err != nil {
		c.JSON(500, gin.H{"error": "User not found"})
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "No file is received"})
		return
	}
	src, err := file.Open()
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not open uploaded file"})
		return
	}
	defer src.Close()
	vaultPath := "./public/vault"
	if err := services.EnsureDir(vaultPath); err != nil {
		c.JSON(500, gin.H{"error": "Could not create vault directory"})
		return
	}
	filePath := filepath.Join(vaultPath, file.Filename)
	dst, err := os.Create(filePath)
	if err != nil {
		c.JSON(500, gin.H{"error": "Could not create file on server"})
		return
	}
	defer dst.Close()
	keyBytes, err := hex.DecodeString(user.EncryptionKey)
	if err != nil {
		c.JSON(500, gin.H{"error": "Invalid encryption key"})
		return
	}
	if err := services.EncryptStream(keyBytes, src, dst); err != nil {
		c.JSON(500, gin.H{"error": "Encryption failed"})
		return
	}
	newFile := models.File{
		ID:        primitive.NewObjectID(),
		Name:      file.Filename,
		Path:      filePath,
		UserId:    userId,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_, err = fc.FileRepo.Insert(c.Request.Context(), newFile)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to insert file"})
		return
	}
	c.JSON(200, gin.H{"message": "File uploaded and encrypted successfully", "file": newFile})
}

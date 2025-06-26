package controllers

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"ev/models"
	"ev/repositories"
	"ev/services"
	"ev/socket"
	"ev/utils"

	"image/color"

	"github.com/gin-gonic/gin"
	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"github.com/unidoc/unipdf/v3/core"
	"github.com/unidoc/unipdf/v3/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/image/font/gofont/goregular"
)

type DecryptedFileResponse struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Content string `json:"content"` // base64 encoded file content
}

type ShareController struct {
	ShareRepo       repositories.ShareRepository
	FileRepo        repositories.FileRepository
	UserRepo        repositories.UserRepository
	RabbitMQService *services.RabbitMQService
	WSManager       *socket.WebSocketManager
}

func NewShareController(shareRepo repositories.ShareRepository, fileRepo repositories.FileRepository, userRepo repositories.UserRepository, rabbitMQService *services.RabbitMQService, wsManager *socket.WebSocketManager) *ShareController {
	return &ShareController{
		ShareRepo:       shareRepo,
		FileRepo:        fileRepo,
		UserRepo:        userRepo,
		RabbitMQService: rabbitMQService,
		WSManager:       wsManager,
	}
}

// GetAllShares retrieves all shares by userId
func (sc *ShareController) GetAllSharesByUserId(c *gin.Context) {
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

	// Get shares with populated files using aggregation
	sharesWithFiles, err := sc.ShareRepo.GetAllSharesByUserIdWithFiles(c.Request.Context(), userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch shares"})
		return
	}

	c.JSON(http.StatusOK, sharesWithFiles)
}

// CreateShare creates a new share
func (sc *ShareController) CreateShare(c *gin.Context) {
	var share models.Share
	if err := c.ShouldBindJSON(&share); err != nil {
		c.JSON(400, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}

	// Validate userId from request body
	if share.UserId.IsZero() {
		c.JSON(400, gin.H{"error": "userId is required in request body"})
		return
	}

	share.ID = primitive.NewObjectID()
	share.Link = share.Link + share.ID.Hex()
	share.CreatedAt = time.Now()
	share.UpdatedAt = time.Now()
	id, err := sc.ShareRepo.Insert(c.Request.Context(), share)
	if err != nil {
		c.JSON(500, gin.H{"error": "Insert failed"})
		return
	}
	c.JSON(200, gin.H{"insertedId": id})
}

// GetShareById retrieves a share by ID
func (sc *ShareController) GetShareFilesById(c *gin.Context) {
	idStr := c.Param("shareID")
	share, err := sc.ShareRepo.GetShareById(c.Request.Context(), idStr)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Share not found"})
		return
	}

	// Get optional query parameters for access validation
	fingerprint := c.Query("fingerprint")
	ip := c.Query("ip")

	// If fingerprint is provided, validate access
	if fingerprint != "" {
		clientIP := ip
		if clientIP == "" {
			clientIP = c.ClientIP()
		}

		hasVisited, err := sc.ShareRepo.HasVisited(c.Request.Context(), idStr, clientIP, fingerprint)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate access"})
			return
		}

		if hasVisited {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied - link already visited"})
			return
		}
		// Record the visit using the helper function with timer
		sc.handleShareLinkAccess(c.Request.Context(), idStr, clientIP, fingerprint, hasVisited, func() {
			log.Printf("Share access expired for shareId: %s", idStr)
		})
	}

	files, err := sc.FileRepo.GetFilesByIds(c.Request.Context(), share.FileIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch files for the share"})
		return
	}

	if len(files) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"share":           share,
			"decrypted_files": []DecryptedFileResponse{},
		})
		return
	}

	user, err := sc.UserRepo.GetById(c.Request.Context(), files[0].UserId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found for this file"})
		return
	}
	keyBytes, err := hex.DecodeString(user.EncryptionKey)
	if err != nil || (len(keyBytes) != 16 && len(keyBytes) != 24 && len(keyBytes) != 32) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid encryption key"})
		return
	}

	var decryptedFiles []DecryptedFileResponse
	var failedFiles []string

	for _, file := range files {
		decryptedPath := file.Path + ".decrypted.tmp"
		watermarkedPath := decryptedPath + ".watermarked"

		// Always clean up temp files
		defer os.Remove(decryptedPath)
		defer os.Remove(watermarkedPath)

		if err := decryptFile(keyBytes, file.Path, decryptedPath); err != nil {
			log.Printf("Decryption failed for file %s: %v", file.Name, err)
			failedFiles = append(failedFiles, file.Name)
			continue // Skip this file and continue with others
		}

		ext := strings.ToLower(filepath.Ext(file.Name))
		watermarkText := share.WaterMark
		if watermarkText == "" {
			watermarkText = "CONFIDENTIAL"
		}

		var content []byte
		var readErr error

		if err := applyWatermark(decryptedPath, watermarkedPath, watermarkText, ext); err != nil {
			log.Printf("Watermark failed for file %s: %v. Falling back to original.", file.Name, err)
			content, readErr = os.ReadFile(decryptedPath)
		} else {
			content, readErr = os.ReadFile(watermarkedPath)
		}

		if readErr != nil {
			log.Printf("Read failed for file %s: %v", file.Name, readErr)
			failedFiles = append(failedFiles, file.Name)
			continue // Skip this file and continue with others
		}

		decryptedFiles = append(decryptedFiles, DecryptedFileResponse{
			Name:    file.Name,
			Content: base64.StdEncoding.EncodeToString(content),
		})
	}

	response := gin.H{
		"share":           share,
		"decrypted_files": decryptedFiles,
	}

	if len(failedFiles) > 0 {
		response["failed_files"] = failedFiles
		response["message"] = fmt.Sprintf("Some files failed to decrypt: %v", failedFiles)
	}

	c.JSON(http.StatusOK, response)
}

// UpdateShare updates a share
func (sc *ShareController) UpdateShare(c *gin.Context) {
	shareID := c.Param("shareID")
	c.JSON(http.StatusOK, gin.H{
		"message": "Update share endpoint",
		"shareID": shareID,
		"status":  "success",
	})
}

// DeleteShare deletes a share
func (sc *ShareController) DeleteShare(c *gin.Context) {
	shareID := c.Param("shareID")
	c.JSON(http.StatusOK, gin.H{
		"message": "Delete share endpoint",
		"shareID": shareID,
		"status":  "success",
	})
}

func (sc *ShareController) UpdateShareById(c *gin.Context) {
	idStr := c.Param("shareID")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid share ID"})
		return
	}
	update, ok := utils.BindJSON[map[string]interface{}](c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}
	err = sc.ShareRepo.UpdateById(c.Request.Context(), id, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Share updated successfully"})
}

func (sc *ShareController) DeleteShareById(c *gin.Context) {
	idStr := c.Param("shareID")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid share ID"})
		return
	}

	// Get the share before deleting to get the userId
	share, err := sc.ShareRepo.GetById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Share not found"})
		return
	}

	// Delete the share
	err = sc.ShareRepo.DeleteById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		return
	}

	// Publish deletion event to RabbitMQ
	if sc.RabbitMQService != nil {
		err = sc.RabbitMQService.PublishShareDeletion(idStr, share.UserId.Hex())
		if err != nil {
			log.Printf("Failed to publish share deletion event: %v", err)
		} else {
			log.Printf("✅ Published share deletion event to RabbitMQ: shareId=%s, userId=%s", idStr, share.UserId.Hex())
		}
	} else {
		log.Printf("⚠️ RabbitMQ service not available, skipping event publication")
	}

	// Notify WebSocket connections about the deletion
	if sc.WSManager != nil {
		sc.WSManager.BroadcastToShare(idStr, map[string]interface{}{
			"event":   "share-deleted",
			"shareId": idStr,
			"message": "Share has been deleted",
		})
		log.Printf("📡 Broadcasted share deletion to WebSocket connections: shareId=%s", idStr)
	} else {
		log.Printf("⚠️ WebSocket manager not available, skipping broadcast")
	}

	c.JSON(http.StatusOK, gin.H{"message": "Share deleted successfully"})
}

func decryptFile(key []byte, filePath string, decryptedPath string) error {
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

	// Copy the decrypted content to the new file
	_, err = io.Copy(out, reader)
	return err
}

func applyWatermark(inputPath, outputPath, watermarkText, ext string) error {
	// Normalize extension
	ext = strings.ToLower(ext)

	// Check if watermark text is empty
	if watermarkText == "" {
		watermarkText = "CONFIDENTIAL"
	}

	switch ext {
	case ".pdf":
		return applyPDFWatermark(inputPath, outputPath, watermarkText)
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".webp":
		return applyImageWatermark(inputPath, outputPath, watermarkText, ext)
	default:
		// For unsupported formats, just copy the file
		return copyFile(inputPath, outputPath)
	}
}

func applyImageWatermark(inputPath, outputPath, watermarkText, ext string) error {
	// Open the image file
	file, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Decode the image
	img, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	// Create a new RGBA image
	bounds := img.Bounds()
	watermarked := image.NewRGBA(bounds)
	draw.Draw(watermarked, bounds, img, image.Point{}, draw.Src)

	// Load font
	font, err := truetype.Parse(goregular.TTF)
	if err != nil {
		return err
	}

	// Create font context
	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(font)
	c.SetFontSize(24)
	c.SetClip(bounds)
	c.SetDst(watermarked)
	c.SetSrc(image.NewUniform(color.RGBA{255, 0, 0, 255})) // Opaque red

	// Calculate position (bottom right corner)
	textBounds, _ := c.DrawString(watermarkText, freetype.Pt(0, 0))
	textWidth := textBounds.X.Round()

	x := bounds.Dx() - textWidth - 20
	y := bounds.Dy() - 20

	// Draw watermark
	_, err = c.DrawString(watermarkText, freetype.Pt(x, y))
	if err != nil {
		return err
	}

	// Save the watermarked image
	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	// Determine format and encode based on original format
	switch ext {
	case ".jpg", ".jpeg":
		return jpeg.Encode(outFile, watermarked, &jpeg.Options{Quality: 90})
	case ".png":
		return png.Encode(outFile, watermarked)
	case ".gif":
		// For GIF, we'll convert to PNG since GIF encoding is complex
		return png.Encode(outFile, watermarked)
	case ".bmp":
		// Convert BMP to PNG for better compatibility
		return png.Encode(outFile, watermarked)
	case ".tiff":
		// Convert TIFF to PNG for better compatibility
		return png.Encode(outFile, watermarked)
	case ".webp":
		// Convert WebP to PNG for better compatibility
		return png.Encode(outFile, watermarked)
	default:
		// Default to JPEG
		return jpeg.Encode(outFile, watermarked, &jpeg.Options{Quality: 90})
	}
}

func applyPDFWatermark(inputPath, outputPath, watermarkText string) error {
	// Use unipdf to add watermark text to each page
	// Requires: go get github.com/unidoc/unipdf/v3
	// "github.com/unidoc/unipdf/v3/model"
	// "github.com/unidoc/unipdf/v3/creator"
	// "github.com/unidoc/unipdf/v3/common/license"

	// If you have a license key, set it here (for open source, you can use the community key)
	// license.SetMeteredKey("YOUR-UNIDOC-LICENSE-KEY")

	pdfReader, _, err := model.NewPdfReaderFromFile(inputPath, nil)
	if err != nil {
		return err
	}
	pdfWriter := model.NewPdfWriter()
	numPages, err := pdfReader.GetNumPages()
	if err != nil {
		return err
	}

	for i := 1; i <= numPages; i++ {
		page, err := pdfReader.GetPage(i)
		if err != nil {
			return err
		}

		// Add watermark text to the page
		// We'll use a simple annotation for demonstration
		annot := model.NewPdfAnnotationText()
		annot.Contents = core.MakeString(watermarkText)
		annot.Rect = core.MakeArrayFromFloats([]float64{50, 50, 300, 100})
		page.AddAnnotation(annot.PdfAnnotation)

		if err := pdfWriter.AddPage(page); err != nil {
			return err
		}
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return pdfWriter.Write(outFile)
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// handleShareLinkAccess handles share link access with timer and visitor tracking
func (sc *ShareController) handleShareLinkAccess(ctx context.Context, shareId, clientIP, fingerprint string, hasVisited bool, onExpire func()) {
	minutes := 1
	idOfShareFile, err := primitive.ObjectIDFromHex(shareId)
	if err != nil {
		log.Printf("Invalid shareId: %s", shareId)
		return
	}

	record, err := sc.ShareRepo.GetById(ctx, idOfShareFile)
	if err == nil {
		if len(record.ExpiryTimeInMin) > 0 {
			if m, err := strconv.Atoi(record.ExpiryTimeInMin); err == nil {
				minutes = m
			}
		}
		// Also broadcast to the userId if present
		if record.UserId != primitive.NilObjectID && sc.WSManager != nil {
			ownerUserId := record.UserId.Hex()
			sc.WSManager.BroadcastToUser(ownerUserId, socket.Message{
				Name: "add-eye",
				Data: map[string]interface{}{
					"allowed":     true,
					"fingerprint": fingerprint,
					"shareId":     shareId,
					"ip":          clientIP,
					"hasVisited":  hasVisited,
				},
			})
		}
	}
	startTimer(
		record.Link+fmt.Sprint(minutes),
		fingerprint,
		shareId,
		minutes,
		func(socketID, fingerprint, shareId string) {
			log.Printf("Timer expired for socketID: %s, fingerprint: %s, shareId: %s\n", socketID, fingerprint, shareId)
			if sc.WSManager != nil {
				sc.WSManager.BroadcastToShare(shareId, socket.Message{
					Name: "share-link-expired",
					Data: map[string]interface{}{
						"fingerprint": fingerprint,
						"shareId":     shareId,
					},
				})
			}
			err := sc.ShareRepo.AddVisit(ctx, shareId, clientIP, fingerprint)
			if err != nil {
				log.Printf("Failed to update visited array: %v", err)
			}
		},
	)

	log.Printf("minutes to expire: %d", minutes)

	// Start timer in a goroutine
	go func() {
		time.Sleep(time.Duration(minutes) * time.Minute)
		log.Printf("Timer expired for shareId: %s, fingerprint: %s\n", shareId, fingerprint)
		onExpire()
	}()
}

// startTimer starts a timer with the given parameters
func startTimer(socketID string, fingerprint string, shareId string, minutes int, onDone func(string, string, string)) {
	go func() {
		time.Sleep(time.Duration(minutes) * time.Minute)
		onDone(socketID, fingerprint, shareId)
	}()
}

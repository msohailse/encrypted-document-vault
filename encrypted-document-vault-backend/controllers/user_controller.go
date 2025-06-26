// controllers/user_controller.go
package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"ev/models"
	"ev/repositories"
	"ev/utils"
	"fmt"
	"net/http"
	"os"

	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserController struct {
	Repo repositories.UserRepository
}

func NewUserController(repo repositories.UserRepository) *UserController {
	return &UserController{
		Repo: repo,
	}
}

func GenerateRandomKey(length int) string {
	key := make([]byte, length)
	if _, err := rand.Read(key); err != nil {
		panic("failed to generate random key: " + err.Error())
	}
	return hex.EncodeToString(key)
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func checkPasswordHash(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func generateJWT(userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func (uc *UserController) AddUserData(c *gin.Context) {
	userPtr, ok := utils.BindJSON[models.User](c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	user := *userPtr

	// Normalize email
	user.Normalize()

	// Hash password
	hashed, err := hashPassword(user.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}
	user.Password = hashed

	// Generate encryption key if not present
	if user.EncryptionKey == "" {
		user.EncryptionKey = GenerateRandomKey(32)
	}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	id, err := uc.Repo.Insert(c.Request.Context(), user)
	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Insert failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"insertedId": id})
}

func (uc *UserController) Login(c *gin.Context) {
	req, ok := utils.BindJSON[loginRequest](c)
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid input"})
		return
	}
	user, err := uc.Repo.FindByEmail(c.Request.Context(), req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Login failed"})
		return
	}
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	if !checkPasswordHash(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	token, err := generateJWT(user.ID.Hex())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Set cookie for development (HTTP)
	c.SetCookie(
		"token",
		token,
		7*24*60*60, // 7 days
		"/",
		"",    // Empty domain for localhost
		false, // secure: false for HTTP
		true,  // httpOnly
	)
	c.JSON(http.StatusOK, *user)
}

func (uc *UserController) GetUserById(c *gin.Context) {
	idStr := c.Param("userID")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	user, err := uc.Repo.GetById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (uc *UserController) UpdateUserById(c *gin.Context) {
	idStr := c.Param("userID")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	update, ok := utils.BindJSON[map[string]interface{}](c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}
	err = uc.Repo.UpdateById(c.Request.Context(), id, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
}

func (uc *UserController) DeleteUserById(c *gin.Context) {
	idStr := c.Param("userID")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	err = uc.Repo.DeleteById(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

func (uc *UserController) Logout(c *gin.Context) {
	// Clear the token cookie
	c.SetCookie(
		"token",
		"",
		-1, // negative MaxAge = expire immediately
		"/",
		"",    // Empty domain for localhost
		false, // secure: false for HTTP
		true,  // httpOnly
	)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

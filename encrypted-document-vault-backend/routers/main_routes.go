package router

import (
	"ev/middleware"
	"ev/services"
	"ev/socket"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func Init(db *mongo.Database, rabbitMQService *services.RabbitMQService, wsManager *socket.WebSocketManager) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Set maximum multipart memory limit to 10GB just for testing
	router.MaxMultipartMemory = 10 << 30

	// Disable automatic trailing slash redirects
	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false

	// Add CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200", "http://54.165.13.217:4200", "http://54.165.13.217:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Setup routes

	// router for canactive
	router.GET("/api/auth/check", func(c *gin.Context) {
		token, err := c.Cookie("token")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing or malformed token"})
			return
		}

		userID, err := middleware.ValidateJWT(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		c.JSON(200, gin.H{"authenticated": true, "userId": userID})
	})

	api := router.Group("/api")
	{
		// User routes
		InitUserRoutes(api, db)

		// File routes
		InitFileRoutes(api, db)

		// Share routes
		InitShareRoutes(api, db, rabbitMQService, wsManager)
	}

	return router
}

package router

import (
	"ev/controllers"
	"ev/middleware"
	"ev/models"
	"ev/repositories"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func InitFileRoutes(api *gin.RouterGroup, db *mongo.Database) {
	fileCollection := db.Collection(models.File{}.CollectionName())
	userCollection := db.Collection(models.User{}.CollectionName())
	fileRepo := repositories.NewMongoFileRepository(fileCollection)
	userRepo := repositories.NewMongoUserRepository(userCollection)
	fileController := controllers.NewFileController(fileRepo, userRepo)
	file := api.Group("/file")
	file.GET("/:fileID", fileController.GetFileById)

	file.Use(middleware.JWTAuthMiddleware())
	file.POST("/upload", fileController.UploadFile)
	file.DELETE("/:fileID", fileController.DeleteFileById)
	file.GET("/by-user/:userID", fileController.GetAllFilesByUserId)
}

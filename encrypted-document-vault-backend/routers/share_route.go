package router

import (
	"ev/controllers"
	"ev/middleware"
	"ev/models"
	"ev/repositories"
	"ev/services"
	"ev/socket"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func InitShareRoutes(api *gin.RouterGroup, db *mongo.Database, rabbitMQService *services.RabbitMQService, wsManager *socket.WebSocketManager) {
	shareCollection := db.Collection(models.Share{}.CollectionName())
	fileCollection := db.Collection(models.File{}.CollectionName())
	userCollection := db.Collection(models.User{}.CollectionName())

	shareRepo := repositories.NewMongoShareRepository(shareCollection)
	fileRepo := repositories.NewMongoFileRepository(fileCollection)
	userRepo := repositories.NewMongoUserRepository(userCollection)

	shareController := controllers.NewShareController(shareRepo, fileRepo, userRepo, rabbitMQService, wsManager)

	share := api.Group("/share")
	// on getting access to share link is public since it can be share in public
	share.GET("/:shareID", shareController.GetShareFilesById)
	share.Use(middleware.JWTAuthMiddleware())
	share.POST("", shareController.CreateShare)
	// use to fetch all files decrypted for link
	share.GET("/by-user/:userID", shareController.GetAllSharesByUserId) // use to fetch all share links by userId
	share.PUT("/:shareID", shareController.UpdateShare)
	share.DELETE("/:shareID", shareController.DeleteShareById)
}

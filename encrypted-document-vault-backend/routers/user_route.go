package router

import (
	"ev/controllers"
	"ev/middleware"
	"ev/models"
	"ev/repositories"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func InitUserRoutes(api *gin.RouterGroup, db *mongo.Database) {
	userCollection := db.Collection(models.User{}.CollectionName())
	repo := repositories.NewMongoUserRepository(userCollection)
	userController := controllers.NewUserController(repo)

	user := api.Group("/user")
	user.POST("", userController.AddUserData)
	user.POST("/login", userController.Login)
	user.POST("/logout", userController.Logout)

	// Protected routes
	userAuth := user.Group("")
	userAuth.Use(middleware.JWTAuthMiddleware())
	userAuth.GET("/:userID", userController.GetUserById)
	userAuth.PUT("/:userID", userController.UpdateUserById)
	userAuth.DELETE("/:userID", userController.DeleteUserById)
}

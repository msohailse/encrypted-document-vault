package main

import (
	"fmt"
	"log"
	"os"

	"ev/config"
	"ev/models"
	router "ev/routers"
	"ev/services"
	"ev/socket"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()  // Add this line at the top of main()
	config.Connect() // This sets config.Database

	// Initialize RabbitMQ service
	rabbitMQURL := os.Getenv("RABBITMQ_URL")
	if rabbitMQURL == "" {
		rabbitMQURL = "amqp://guest:guest@localhost:5672/"
	}
	fmt.Println("rabbitMQURL", rabbitMQURL)

	rabbitMQService, err := services.NewRabbitMQService(rabbitMQURL)
	if err != nil {
		log.Printf("Failed to connect to RabbitMQ: %v", err)
		rabbitMQService = nil
	} else {
		log.Println("Connected to RabbitMQ")
		defer rabbitMQService.Close()
	}

	// Initialize WebSocket manager from socket package
	wsManager := socket.NewWebSocketManager()

	// share collection name
	shareCollection := config.Database.Collection(models.Share{}.CollectionName())

	// Create router with RabbitMQ and WebSocket manager
	r := router.Init(config.Database, rabbitMQService, wsManager) // Use this as your main router

	// Get port from environment variable, default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server started at http://localhost:%s", port)

	// Add websocket route to your main router
	socket.InitSharedFileService(shareCollection, wsManager, rabbitMQService)
	r.GET("/ws", socket.SocketHandler)

	err = r.Run(":" + port)
	if err != nil {
		log.Fatal("Server failed:", err)
	}
}

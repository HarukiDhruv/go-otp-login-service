package main

import (
	"log"

	"go-user-auth-api/internal/config"
	"go-user-auth-api/internal/routes"
	redisdb "go-user-auth-api/pkg/redis"

	"github.com/gin-gonic/gin"
)

func main() {

	// Load environment configuration
	config.LoadConfig()

	// Initialize Redis connection
	redisdb.InitRedis()

	// Create Gin router
	r := gin.Default()

	// Register API routes
	routes.RegisterRoutes(r)

	log.Println("Server running on port 8080")

	// Start server
	r.Run(":8080")
}

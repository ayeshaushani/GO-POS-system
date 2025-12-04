package main

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"pos-backend/config"
	"pos-backend/routes"
)

func main() {
	// Connect and migrate DB
	config.ConnectDatabase()

	// Initialize Gin router
	router := gin.Default()

	// ===== Full CORS Config =====
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"}, // frontend
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// ===== Routes =====
	// Register routes **after** CORS middleware
	routes.RegisterCustomerRoutes(router)
	routes.RegisterItemRoutes(router)
	routes.RegisterOrderRoutes(router)

	// ===== Test Route (optional) =====
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Start server
	router.Run(":8080")
}

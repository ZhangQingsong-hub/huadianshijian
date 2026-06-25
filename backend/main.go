package main

import (
	"log"

	"huadianshijian/config"
	"huadianshijian/middleware"
	"huadianshijian/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	// Initialize database
	config.InitDB(cfg)

	// Auto migrate and seed data
	config.AutoMigrateAndSeed()

	// Setup Gin router
	r := gin.Default()

	// CORS
	r.Use(middleware.CORSMiddleware())

	// Setup routes
	routes.SetupRoutes(r)

	log.Printf("Server starting on port %s...\n", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

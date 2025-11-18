package main

import (
	"net/http"
	"os"
	"time"

	authHandler "github.com/Aesir-Development/ManwhaAPI/internal/auth"
	dbHandler "github.com/Aesir-Development/ManwhaAPI/internal/database"
	"github.com/Aesir-Development/ManwhaAPI/internal/extension"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	dbHandler.InitDB()

	extension.GetExtensions()

	// Initialize Gin
	r := gin.Default()

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health check
	r.GET("/hey", hey)

	// Auth routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	// Protected API routes
	api := r.Group("/api")
	api.Use(authHandler.AuthMiddleware())
	{
		api.GET("/stats", dbHandler.GetUserStats)

		sync := api.Group("/sync")
		{
			sync.GET("/pull", dbHandler.PullSync)
			sync.POST("/progress", dbHandler.PushProgress)
			sync.POST("/library", dbHandler.SyncLibrary)
		}
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}

func hey(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "a man has fallen into the river in lego city",
		"timestamp": time.Now(),
		"version":   "1.0.0",
	})
}

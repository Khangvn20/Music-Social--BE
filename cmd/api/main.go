package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Khangvn20/music_social_be/internal/infrastructure/config"
	"github.com/Khangvn20/music_social_be/internal/infrastructure/database/mongodb"
	"github.com/Khangvn20/music_social_be/internal/interface/http/middleware"
	"github.com/Khangvn20/music_social_be/internal/interface/http/router"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode
	gin.SetMode(cfg.Server.GinMode)

	// Connect to MongoDB
	mongoDB, err := mongodb.NewMongoClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer func() {
		if err := mongoDB.Disconnect(); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	// Verify MongoDB connection
	if err := mongoDB.Ping(); err != nil {
		log.Fatalf("MongoDB ping failed: %v", err)
	}

	// Initialize router
	r := router.SetupRouter()

	// Apply global middlewares
	r.Use(middleware.Logger())
	r.Use(middleware.CORS(cfg))
	r.Use(gin.Recovery())

	// Create HTTP server
	serverAddress := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:           serverAddress,
		Handler:        r,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on http://%s", serverAddress)
		log.Printf("Environment: %s", cfg.Environment)
		log.Printf("MongoDB: %s", cfg.MongoDB.Database)
		log.Printf("Gin Mode: %s", cfg.Server.GinMode)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server exited")
}

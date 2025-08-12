package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"instacric-backend/internal/cache"
	"instacric-backend/internal/external"
	"instacric-backend/internal/handlers"
	"instacric-backend/internal/services"
	"instacric-backend/internal/storage"
	"instacric-backend/internal/websocket"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

func main() {
	// Initialize in-memory cache
	dataCache := cache.NewDataCache()

	// Initialize external API client
	externalClient := external.NewAPIClient()

	// Initialize WebSocket hub
	wsHub := websocket.NewHub()
	go wsHub.Run()

	// Initialize Google Cloud Storage for static data
	// Environment variables for GCS configuration
	gcsBucket := os.Getenv("GCS_BUCKET_NAME")
	if gcsBucket == "" {
		gcsBucket = "instacric-static-data" // Default bucket name
	}
	
	gcsCredentials := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	log.Printf("Initializing static data store with bucket: %s", gcsBucket)
	
	staticStore, err := storage.NewStaticDataStore(gcsBucket, gcsCredentials)
	if err != nil {
		log.Printf("Warning: Failed to initialize static data store: %v", err)
		log.Println("Continuing without static data store - using cache only")
		staticStore = nil
	} else {
		// Load static data on startup
		if err := staticStore.LoadStaticDataOnStartup(); err != nil {
			log.Printf("Warning: Failed to load static data on startup: %v", err)
		}
	}

	// Initialize data service with static store
	dataService := services.NewDataService(dataCache, externalClient, wsHub, staticStore)

	// Set data service in WebSocket hub
	wsHub.SetDataService(dataService)

	// Initialize cron scheduler for periodic data updates
	c := cron.New()
	
	// Schedule data fetching every 30 seconds for live matches
	c.AddFunc("@every 30s", func() {
		dataService.UpdateLiveMatches()
	})
	
	// Schedule data fetching every 5 minutes for match schedules
	c.AddFunc("@every 5m", func() {
		dataService.UpdateMatchSchedules()
	})
	
	c.Start()
	defer c.Stop()

	// Initialize handlers (only for WebSocket)
	handler := handlers.NewHandler(dataService, wsHub)

	// Setup Gin router
	router := gin.Default()

	// CORS middleware for WebSocket
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// WebSocket endpoint - primary communication channel
	router.GET("/ws", handler.HandleWebSocket)

	// Health check endpoint - only REST endpoint remaining
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"timestamp": time.Now().Unix(),
			"mode": "websocket-only",
			"message": "All data operations via WebSocket at /ws",
		})
	})

	// Server configuration
	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	log.Println("🚀 InstaCric Backend Server started on :8080 - WebSocket-Only Mode")
	log.Println("🔌 WebSocket endpoint: ws://localhost:8080/ws")
	log.Println("❤️  Health check: http://localhost:8080/health")
	log.Println("📡 All data operations via WebSocket for maximum efficiency!")
	if staticStore != nil {
		log.Println("☁️  Static data storage: Google Cloud Storage enabled")
	} else {
		log.Println("⚠️  Static data storage: Cache-only mode (GCS disabled)")
	}

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Stop cron scheduler
	c.Stop()

	// Shutdown static data store (final flush to GCS)
	if staticStore != nil {
		log.Println("Flushing static data to GCS...")
		if err := staticStore.Shutdown(); err != nil {
			log.Printf("Error shutting down static data store: %v", err)
		}
	}

	// Shutdown HTTP server
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited gracefully")
}

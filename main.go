package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/newapi-key-dashboard/dashboard/backend/cache"
	"github.com/newapi-key-dashboard/dashboard/backend/client"
	"github.com/newapi-key-dashboard/dashboard/backend/config"
	"github.com/newapi-key-dashboard/dashboard/backend/handler"
	"github.com/newapi-key-dashboard/dashboard/backend/storage"
)

//go:embed frontend/dist
var frontendFS embed.FS

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[FATAL] Failed to load configuration: %v", err)
	}

	// Validate required configuration
	if cfg.AdminUsername == "" || cfg.AdminPassword == "" {
		log.Fatal("[FATAL] NEW_API_ADMIN_USERNAME and NEW_API_ADMIN_PASSWORD must be set")
	}

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	log.Println("[INFO] Starting New-API Key Dashboard...")
	log.Printf("[INFO] Target groups: %v", cfg.TargetGroups)
	log.Printf("[INFO] Refresh interval: %v", cfg.CacheRefreshInterval)
	log.Printf("[INFO] Stats time range: %d hours", cfg.StatsTimeRange)

	// Initialize New-API client
	apiClient := client.NewClient(cfg.NewAPIURL, cfg.AdminUsername, cfg.AdminPassword)
	log.Printf("[INFO] Initialized New-API client for: %s", cfg.NewAPIURL)

	// Test authentication
	if err := apiClient.EnsureAuth(); err != nil {
		log.Fatalf("[FATAL] Failed to authenticate with New-API: %v", err)
	}
	log.Println("[INFO] Successfully authenticated with New-API")

	// Initialize history storage
	historyStorage, err := storage.NewHistoryStorage(cfg.HistoryDBPath)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize history storage: %v", err)
	}
	defer historyStorage.Close()
	log.Printf("[INFO] Initialized history storage at: %s", cfg.HistoryDBPath)

	// Start auto cleanup
	historyStorage.StartAutoCleanup(cfg.HistoryRetention)
	log.Printf("[INFO] Started auto cleanup (retention: %d days)", cfg.HistoryRetention)

	// Initialize cache manager
	cacheManager := cache.NewCacheManager(
		apiClient,
		historyStorage,
		cfg.CacheRefreshInterval,
		cfg.StatsTimeRange,
		cfg.TargetGroups,
	)

	// Start auto refresh
	cacheManager.StartAutoRefresh()

	// Initialize HTTP handler
	h := handler.NewHandler(cacheManager, historyStorage)

	// Setup router with embedded frontend
	router := handler.SetupRouter(h, frontendFS)

	// Start server in a goroutine
	serverAddr := fmt.Sprintf(":%d", cfg.ServerPort)
	go func() {
		log.Printf("[INFO] Server starting on %s", serverAddr)
		if err := router.Run(serverAddr); err != nil {
			log.Fatalf("[FATAL] Server failed to start: %v", err)
		}
	}()

	log.Println("[INFO] Dashboard is ready!")
	log.Printf("[INFO] Access the dashboard at http://localhost:%d", cfg.ServerPort)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[INFO] Shutting down gracefully...")
}

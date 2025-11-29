package handler

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/newapi-key-dashboard/dashboard/backend/cache"
	"github.com/newapi-key-dashboard/dashboard/backend/model"
	"github.com/newapi-key-dashboard/dashboard/backend/storage"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	cache   *cache.CacheManager
	storage *storage.HistoryStorage
}

// NewHandler creates a new handler instance
func NewHandler(cacheManager *cache.CacheManager, historyStorage *storage.HistoryStorage) *Handler {
	return &Handler{
		cache:   cacheManager,
		storage: historyStorage,
	}
}

// SetupRouter sets up the Gin router with all routes
func SetupRouter(h *Handler, frontendFS embed.FS) *gin.Engine {
	router := gin.Default()

	// Add CORS middleware
	router.Use(corsMiddleware())

	// API routes
	api := router.Group("/api")
	{
		api.GET("/health", h.healthCheck)
		api.GET("/stats/groups", h.getAllGroupsStats)
		api.GET("/stats/group/:name", h.getGroupStats)
		api.GET("/trend/:group/:model", h.getModelTrend)
		api.GET("/timeseries/:group", h.getTimeSeries)
	}

	// Serve frontend static files
	router.NoRoute(func(c *gin.Context) {
		serveFrontend(c, frontendFS)
	})

	return router
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// healthCheck handles health check requests
func (h *Handler) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Data: gin.H{
			"status":      "ok",
			"last_update": h.cache.GetLastUpdateTime(),
		},
	})
}

// getAllGroupsStats handles GET /api/stats/groups
func (h *Handler) getAllGroupsStats(c *gin.Context) {
	allStats := h.cache.GetAllGroupsStats()

	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Data:    allStats,
	})
}

// getGroupStats handles GET /api/stats/group/:name
func (h *Handler) getGroupStats(c *gin.Context) {
	groupName := c.Param("name")
	if groupName == "" {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Success: false,
			Message: "group name is required",
		})
		return
	}

	stats, err := h.cache.GetGroupStats(groupName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	if stats == nil {
		c.JSON(http.StatusOK, model.APIResponse{
			Success: true,
			Data: model.GroupStats{
				GroupName: groupName,
				Models:    []model.ModelStats{},
			},
		})
		return
	}

	// 添加秒单位字段（用于前端显示）
	for i := range stats.Models {
		stats.Models[i].AvgLatencySec = stats.Models[i].AvgLatencyMs / 1000.0
		stats.Models[i].MinLatencySec = stats.Models[i].MinLatencyMs / 1000.0
		stats.Models[i].MaxLatencySec = stats.Models[i].MaxLatencyMs / 1000.0
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// getModelTrend handles GET /api/trend/:group/:model?hours=24
func (h *Handler) getModelTrend(c *gin.Context) {
	groupName := c.Param("group")
	modelName := c.Param("model")

	// URL decode model name (it might contain special characters)
	modelName, err := url.QueryUnescape(modelName)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Success: false,
			Message: "invalid model name",
		})
		return
	}

	hours := 24
	if hoursStr := c.Query("hours"); hoursStr != "" {
		if h, err := strconv.Atoi(hoursStr); err == nil && h > 0 && h <= 168 {
			hours = h
		}
	}

	if h.storage == nil {
		c.JSON(http.StatusServiceUnavailable, model.APIResponse{
			Success: false,
			Message: "history storage not available",
		})
		return
	}

	points, err := h.storage.GetTrend(groupName, modelName, hours)
	if err != nil {
		log.Printf("[ERROR] Failed to get trend: %v", err)
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Data:    points,
	})
}

// getTimeSeries handles GET /api/timeseries/:group?minutes=1
func (h *Handler) getTimeSeries(c *gin.Context) {
	groupName := c.Param("group")
	if groupName == "" {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Success: false,
			Message: "group name is required",
		})
		return
	}

	// 获取minutes参数，默认1分钟，最多10分钟
	minutes := 1
	if minutesStr := c.Query("minutes"); minutesStr != "" {
		if m, err := strconv.Atoi(minutesStr); err == nil && m > 0 && m <= 10 {
			minutes = m
		}
	}

	points := h.cache.GetRecentTimeSeries(groupName, minutes)

	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Data: model.TimeSeriesResponse{
			GroupName: groupName,
			Points:    points,
		},
	})
}

// serveFrontend serves embedded frontend files
func serveFrontend(c *gin.Context, frontendFS embed.FS) {
	staticFS, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to load frontend")
		return
	}

	// Try to serve the requested file
	path := c.Request.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	file, err := staticFS.Open(path[1:]) // Remove leading slash
	if err != nil {
		// If file not found, serve index.html for SPA routing
		file, err = staticFS.Open("index.html")
		if err != nil {
			c.String(http.StatusNotFound, "Page not found")
			return
		}
	}
	defer file.Close()

	http.FileServer(http.FS(staticFS)).ServeHTTP(c.Writer, c.Request)
}

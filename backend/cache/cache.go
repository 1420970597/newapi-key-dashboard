package cache

import (
	"log"
	"sync"
	"time"

	"github.com/newapi-key-dashboard/dashboard/backend/client"
	"github.com/newapi-key-dashboard/dashboard/backend/model"
	"github.com/newapi-key-dashboard/dashboard/backend/service"
	"github.com/newapi-key-dashboard/dashboard/backend/storage"
)

// CacheManager manages the in-memory cache and periodic refresh
type CacheManager struct {
	mu              sync.RWMutex
	currentStats    map[string]*model.GroupStats
	recentSeries    map[string][]model.TimeSeriesPoint // 时序数据缓存
	lastUpdate      time.Time
	refreshInterval time.Duration
	statsTimeRange  int // hours
	client          *client.NewAPIClient
	storage         *storage.HistoryStorage
	targetGroups    []string
}

// NewCacheManager creates a new cache manager
func NewCacheManager(
	apiClient *client.NewAPIClient,
	historyStorage *storage.HistoryStorage,
	refreshInterval time.Duration,
	statsTimeRange int,
	targetGroups []string,
) *CacheManager {
	return &CacheManager{
		currentStats:    make(map[string]*model.GroupStats),
		recentSeries:    make(map[string][]model.TimeSeriesPoint),
		refreshInterval: refreshInterval,
		statsTimeRange:  statsTimeRange,
		client:          apiClient,
		storage:         historyStorage,
		targetGroups:    targetGroups,
	}
}

// StartAutoRefresh starts the automatic refresh goroutine
func (c *CacheManager) StartAutoRefresh() {
	// Initial refresh
	if err := c.RefreshAll(); err != nil {
		log.Printf("[ERROR] Initial cache refresh failed: %v", err)
	}

	// Periodic refresh
	ticker := time.NewTicker(c.refreshInterval)
	go func() {
		for range ticker.C {
			if err := c.RefreshAll(); err != nil {
				log.Printf("[ERROR] Cache refresh failed: %v", err)
			}
		}
	}()

	log.Printf("[INFO] Auto-refresh started with interval: %v", c.refreshInterval)
}

// RefreshAll refreshes statistics for all target groups
func (c *CacheManager) RefreshAll() error {
	endTime := time.Now().Unix()
	startTime := time.Now().Add(-time.Duration(c.statsTimeRange) * time.Hour).Unix()

	for _, groupName := range c.targetGroups {
		if err := c.refreshGroup(groupName, startTime, endTime); err != nil {
			log.Printf("[ERROR] Failed to refresh group %s: %v", groupName, err)
			continue
		}
	}

	c.mu.Lock()
	c.lastUpdate = time.Now()
	c.mu.Unlock()

	log.Printf("[INFO] Cache refresh completed at %v", time.Now().Format(time.RFC3339))
	return nil
}

func (c *CacheManager) refreshGroup(groupName string, startTime, endTime int64) error {
	// Fetch logs from New-API
	logs, err := c.client.GetLogs(groupName, startTime, endTime)
	if err != nil {
		return err
	}

	// Calculate statistics
	stats, err := service.CalculateGroupStats(logs, groupName)
	if err != nil {
		return err
	}

	// Update cache
	c.mu.Lock()
	c.currentStats[groupName] = stats
	c.mu.Unlock()

	// 添加到时序数据缓存
	c.addTimeSeriesPoint(groupName, stats)

	// Save to history
	if c.storage != nil {
		if err := c.storage.SaveSnapshot(stats); err != nil {
			log.Printf("[WARN] Failed to save history for group %s: %v", groupName, err)
		}
	}

	log.Printf("[INFO] Refreshed stats for group '%s': %d models, %d total logs",
		groupName, len(stats.Models), len(logs))

	return nil
}

// GetGroupStats retrieves cached statistics for a specific group
func (c *CacheManager) GetGroupStats(groupName string) (*model.GroupStats, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats, ok := c.currentStats[groupName]
	if !ok {
		return nil, nil // Return nil if not found (not an error)
	}

	return stats, nil
}

// GetAllGroupsStats retrieves cached statistics for all groups
func (c *CacheManager) GetAllGroupsStats() map[string]*model.GroupStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Return a copy of the map
	result := make(map[string]*model.GroupStats, len(c.currentStats))
	for k, v := range c.currentStats {
		result[k] = v
	}

	return result
}

// GetLastUpdateTime returns the time of the last cache update
func (c *CacheManager) GetLastUpdateTime() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastUpdate
}

// addTimeSeriesPoint adds a time series point to the cache
func (c *CacheManager) addTimeSeriesPoint(groupName string, stats *model.GroupStats) {
	point := model.TimeSeriesPoint{
		Timestamp: time.Now(),
		Models:    make(map[string]float64),
	}

	// 转换为秒并添加到point
	for _, m := range stats.Models {
		point.Models[m.ModelName] = m.AvgLatencyMs / 1000.0
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	series := c.recentSeries[groupName]
	series = append(series, point)

	// 只保留最近10个点（约10分钟的数据）
	if len(series) > 10 {
		series = series[len(series)-10:]
	}

	c.recentSeries[groupName] = series
}

// GetRecentTimeSeries retrieves recent time series data for a group
func (c *CacheManager) GetRecentTimeSeries(groupName string, minutes int) []model.TimeSeriesPoint {
	c.mu.RLock()
	defer c.mu.RUnlock()

	series := c.recentSeries[groupName]
	if len(series) == 0 {
		return []model.TimeSeriesPoint{}
	}

	// 过滤出最近N分钟的数据
	cutoff := time.Now().Add(-time.Duration(minutes) * time.Minute)
	var result []model.TimeSeriesPoint

	for _, point := range series {
		if point.Timestamp.After(cutoff) {
			result = append(result, point)
		}
	}

	return result
}

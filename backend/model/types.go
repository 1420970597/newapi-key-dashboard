package model

import "time"

// NewAPILog represents a log entry from New-API
type NewAPILog struct {
	Id        int    `json:"id"`
	CreatedAt int64  `json:"created_at"`
	Type      int    `json:"type"`
	ModelName string `json:"model_name"`
	Group     string `json:"group"`
	Other     string `json:"other"` // JSON字符串，包含frt等数据
}

// LogOther represents the "other" field in log
type LogOther struct {
	FRT float64 `json:"frt"` // 首字延迟（毫秒）
}

// ModelStats represents statistics for a single model
type ModelStats struct {
	ModelName    string    `json:"model_name"`
	AvgLatencyMs float64   `json:"avg_latency_ms"`
	MinLatencyMs float64   `json:"min_latency_ms"`
	MaxLatencyMs float64   `json:"max_latency_ms"`
	TotalCalls   int       `json:"total_calls"`
	LastUpdated  time.Time `json:"last_updated"`
	// 秒单位字段（前端显示用）
	AvgLatencySec float64 `json:"avg_latency_sec"`
	MinLatencySec float64 `json:"min_latency_sec"`
	MaxLatencySec float64 `json:"max_latency_sec"`
}

// GroupStats represents statistics for a token group
type GroupStats struct {
	GroupName      string        `json:"group_name"`
	Models         []ModelStats  `json:"models"`
	StatsTimeRange string        `json:"stats_time_range"` // "24h"
	LastUpdated    time.Time     `json:"last_updated"`
}

// HistoryPoint represents a single data point in history
type HistoryPoint struct {
	ID           int64     `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	GroupName    string    `json:"group_name"`
	ModelName    string    `json:"model_name"`
	AvgLatencyMs float64   `json:"avg_latency_ms"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// NewAPILoginRequest represents login request to New-API
type NewAPILoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// NewAPILoginResponse represents login response from New-API
type NewAPILoginResponse struct {
	Success bool `json:"success"`
	Message string `json:"message"`
	Data    struct {
		ID          int    `json:"id"`
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Role        int    `json:"role"`
	} `json:"data"`
}

// NewAPITokenResponse represents token response from New-API
type NewAPITokenResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    string `json:"data"` // Access token
}

// NewAPILogsResponse represents logs response from New-API
type NewAPILogsResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Items []NewAPILog `json:"items"`
		Total int         `json:"total"`
	} `json:"data"`
}

// TimeSeriesPoint represents a single time point with all models' latencies
type TimeSeriesPoint struct {
	Timestamp time.Time          `json:"timestamp"`
	Models    map[string]float64 `json:"models"` // model_name -> latency_sec
}

// TimeSeriesResponse represents time series data for a group
type TimeSeriesResponse struct {
	GroupName string            `json:"group_name"`
	Points    []TimeSeriesPoint `json:"points"`
}

package service

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/newapi-key-dashboard/dashboard/backend/model"
)

// CalculateGroupStats calculates statistics for a specific group
func CalculateGroupStats(logs []model.NewAPILog, groupName string) (*model.GroupStats, error) {
	// Group logs by model name
	modelData := make(map[string][]float64)

	for _, log := range logs {
		// Only process consumption logs (type=2)
		if log.Type != 2 {
			continue
		}

		// Parse the "other" field to get FRT
		var other model.LogOther
		if err := json.Unmarshal([]byte(log.Other), &other); err != nil {
			// Skip logs with invalid "other" field
			continue
		}

		// Skip invalid FRT values
		if other.FRT <= 0 {
			continue
		}

		modelData[log.ModelName] = append(modelData[log.ModelName], other.FRT)
	}

	// Calculate statistics for each model
	var models []model.ModelStats
	for modelName, latencies := range modelData {
		if len(latencies) == 0 {
			continue
		}

		sum := 0.0
		min := latencies[0]
		max := latencies[0]

		for _, lat := range latencies {
			sum += lat
			if lat < min {
				min = lat
			}
			if lat > max {
				max = lat
			}
		}

		models = append(models, model.ModelStats{
			ModelName:    modelName,
			AvgLatencyMs: sum / float64(len(latencies)),
			MinLatencyMs: min,
			MaxLatencyMs: max,
			TotalCalls:   len(latencies),
			LastUpdated:  time.Now(),
		})
	}

	// Sort models by average latency (ascending)
	sort.Slice(models, func(i, j int) bool {
		return models[i].AvgLatencyMs < models[j].AvgLatencyMs
	})

	return &model.GroupStats{
		GroupName:      groupName,
		Models:         models,
		StatsTimeRange: "24h",
		LastUpdated:    time.Now(),
	}, nil
}

// FormatLatency formats latency value for display
func FormatLatency(ms float64) string {
	if ms < 1000 {
		return fmt.Sprintf("%.0f ms", ms)
	}
	return fmt.Sprintf("%.2f s", ms/1000.0)
}

// GetLatencyLevel returns a descriptive level for latency
func GetLatencyLevel(ms float64) string {
	if ms < 500 {
		return "极快"
	} else if ms < 1000 {
		return "较快"
	} else if ms < 2000 {
		return "一般"
	}
	return "较慢"
}

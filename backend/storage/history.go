package storage

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/newapi-key-dashboard/dashboard/backend/model"
)

// HistoryStorage handles SQLite database operations for history data
type HistoryStorage struct {
	db *sql.DB
}

// NewHistoryStorage creates a new history storage instance
func NewHistoryStorage(dbPath string) (*HistoryStorage, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Open database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create table if not exists
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS history_points (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME NOT NULL,
		group_name TEXT NOT NULL,
		model_name TEXT NOT NULL,
		avg_latency_ms REAL NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_group_model_time
	ON history_points(group_name, model_name, timestamp);
	`

	if _, err := db.Exec(createTableSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &HistoryStorage{db: db}, nil
}

// SaveSnapshot saves the current statistics as history points
func (h *HistoryStorage) SaveSnapshot(stats *model.GroupStats) error {
	if stats == nil || len(stats.Models) == 0 {
		return nil
	}

	tx, err := h.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO history_points (timestamp, group_name, model_name, avg_latency_ms)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	timestamp := stats.LastUpdated

	for _, model := range stats.Models {
		if _, err := stmt.Exec(timestamp, stats.GroupName, model.ModelName, model.AvgLatencyMs); err != nil {
			return fmt.Errorf("failed to insert history point: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetTrend retrieves historical trend data for a specific model
func (h *HistoryStorage) GetTrend(groupName, modelName string, hours int) ([]model.HistoryPoint, error) {
	since := time.Now().Add(-time.Duration(hours) * time.Hour)

	query := `
		SELECT id, timestamp, group_name, model_name, avg_latency_ms
		FROM history_points
		WHERE group_name = ? AND model_name = ? AND timestamp >= ?
		ORDER BY timestamp ASC
	`

	rows, err := h.db.Query(query, groupName, modelName, since)
	if err != nil {
		return nil, fmt.Errorf("failed to query trend data: %w", err)
	}
	defer rows.Close()

	var points []model.HistoryPoint
	for rows.Next() {
		var point model.HistoryPoint
		if err := rows.Scan(&point.ID, &point.Timestamp, &point.GroupName, &point.ModelName, &point.AvgLatencyMs); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		points = append(points, point)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return points, nil
}

// CleanupOldData removes history data older than retention days
func (h *HistoryStorage) CleanupOldData(retentionDays int) error {
	cutoff := time.Now().AddDate(0, 0, -retentionDays)

	result, err := h.db.Exec(`
		DELETE FROM history_points WHERE timestamp < ?
	`, cutoff)
	if err != nil {
		return fmt.Errorf("failed to cleanup old data: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		log.Printf("[INFO] Cleaned up %d old history records", rowsAffected)
	}

	return nil
}

// StartAutoCleanup starts a daily cleanup goroutine
func (h *HistoryStorage) StartAutoCleanup(retentionDays int) {
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()

		// Run cleanup immediately
		if err := h.CleanupOldData(retentionDays); err != nil {
			log.Printf("[ERROR] Failed to cleanup old data: %v", err)
		}

		// Then run daily
		for range ticker.C {
			if err := h.CleanupOldData(retentionDays); err != nil {
				log.Printf("[ERROR] Failed to cleanup old data: %v", err)
			}
		}
	}()
}

// Close closes the database connection
func (h *HistoryStorage) Close() error {
	return h.db.Close()
}

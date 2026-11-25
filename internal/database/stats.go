package database

import (
	"context"
	"database/sql"
	"log"
	"time"
)

func LogConnectionStats(sqlDB *sql.DB) {
	stats := sqlDB.Stats()

	log.Printf(
		"DB Connections | Open: %d | InUse: %d | Idle: %d | WaitCount: %d | WaitDuration: %s",
		stats.OpenConnections,
		stats.InUse,
		stats.Idle,
		stats.WaitCount,
		stats.WaitDuration,
	)
}

func StartConnectionStats(ctx context.Context, sqlDB *sql.DB) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			LogConnectionStats(sqlDB)
		}
	}
}

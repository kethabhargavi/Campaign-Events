package main

import (
	"database/sql"
	"encoding/json"
	"fmt"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	store := &Store{db: db}

	if err := store.createSchema(); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

func (s *Store) createSchema() error {
	const schema = `
	CREATE TABLE IF NOT EXISTS events (
		event_id TEXT PRIMARY KEY,
		campaign_id TEXT NOT NULL,
		contact_id TEXT NOT NULL,
		type TEXT NOT NULL,
		timestamp TEXT NOT NULL,
		metadata TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_events_campaign_id
	ON events(campaign_id);

	CREATE INDEX IF NOT EXISTS idx_events_campaign_type
	ON events(campaign_id, type);
	`

	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}

	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) InsertEvent(event Event) (bool, error) {
	metadata, err := json.Marshal(event.Metadata)
	if err != nil {
		return false, fmt.Errorf("marshal metadata: %w", err)
	}

	result, err := s.db.Exec(`
		INSERT OR IGNORE INTO events (
			event_id,
			campaign_id,
			contact_id,
			type,
			timestamp,
			metadata
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		event.EventID,
		event.CampaignID,
		event.ContactID,
		event.Type,
		event.Timestamp.UTC().Format("2006-01-02T15:04:05Z07:00"),
		string(metadata),
	)

	if err != nil {
		return false, fmt.Errorf("insert event: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check inserted event: %w", err)
	}

	return rowsAffected == 1, nil
}
func (s *Store) InsertEvents(events []Event) (int, int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	accepted := 0
	duplicates := 0

	for _, event := range events {
		metadata, err := json.Marshal(event.Metadata)
		if err != nil {
			return 0, 0, fmt.Errorf("marshal metadata: %w", err)
		}

		result, err := tx.Exec(`
			INSERT OR IGNORE INTO events (
				event_id,
				campaign_id,
				contact_id,
				type,
				timestamp,
				metadata
			)
			VALUES (?, ?, ?, ?, ?, ?)
		`,
			event.EventID,
			event.CampaignID,
			event.ContactID,
			event.Type,
			event.Timestamp.UTC().Format("2006-01-02T15:04:05Z07:00"),
			string(metadata),
		)

		if err != nil {
			return 0, 0, fmt.Errorf("insert event: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return 0, 0, fmt.Errorf("check inserted event: %w", err)
		}

		if rowsAffected == 1 {
			accepted++
		} else {
			duplicates++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("commit events: %w", err)
	}

	return accepted, duplicates, nil
}

type CampaignStats struct {
	CampaignID string `json:"campaign_id"`
	Sent       int    `json:"sent"`
	Delivered  int    `json:"delivered"`
	Opened     int    `json:"opened"`
	Clicked    int    `json:"clicked"`
}

func (s *Store) GetCampaignStats(campaignID string) (CampaignStats, error) {
	var stats CampaignStats
	stats.CampaignID = campaignID

	rows, err := s.db.Query(`
		SELECT type, COUNT(*)
		FROM events
		WHERE campaign_id = ?
		GROUP BY type
	`, campaignID)
	if err != nil {
		return stats, fmt.Errorf("query campaign stats: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var eventType string
		var count int

		if err := rows.Scan(&eventType, &count); err != nil {
			return stats, fmt.Errorf("scan campaign stats: %w", err)
		}

		switch eventType {
		case "sent":
			stats.Sent = count
		case "delivered":
			stats.Delivered = count
		case "opened":
			stats.Opened = count
		case "clicked":
			stats.Clicked = count
		}
	}

	if err := rows.Err(); err != nil {
		return stats, fmt.Errorf("iterate campaign stats: %w", err)
	}

	return stats, nil
}

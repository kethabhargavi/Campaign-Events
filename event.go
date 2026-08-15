package main

import "time"

type Event struct {
	EventID    string                 `json:"event_id"`
	CampaignID string                 `json:"campaign_id"`
	ContactID  string                 `json:"contact_id"`
	Type       string                 `json:"type"`
	Timestamp  time.Time              `json:"timestamp"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

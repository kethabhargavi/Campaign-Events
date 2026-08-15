package main

import (
	"fmt"
	"strings"
)

var validEventTypes = map[string]bool{
	"sent":      true,
	"delivered": true,
	"opened":    true,
	"clicked":   true,
}

func (e Event) Validate() error {
	if strings.TrimSpace(e.EventID) == "" {
		return fmt.Errorf("event_id is required")
	}

	if strings.TrimSpace(e.CampaignID) == "" {
		return fmt.Errorf("campaign_id is required")
	}

	if strings.TrimSpace(e.ContactID) == "" {
		return fmt.Errorf("contact_id is required")
	}

	if !validEventTypes[e.Type] {
		return fmt.Errorf("invalid event type: %q", e.Type)
	}

	if e.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}

	return nil
}

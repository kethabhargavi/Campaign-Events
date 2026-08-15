package main

import (
	"encoding/json"
	"net/http"
)

type eventsResponse struct {
	Accepted   int `json:"accepted"`
	Duplicates int `json:"duplicates"`
}

func handleEvents(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var events []Event

		decoder := json.NewDecoder(r.Body)

		if err := decoder.Decode(&events); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if len(events) == 0 {
			http.Error(w, "event batch cannot be empty", http.StatusBadRequest)
			return
		}

		// Validate the complete batch before writing anything.
		for i, event := range events {
			if err := event.Validate(); err != nil {
				http.Error(
					w,
					"invalid event at index "+string(rune('0'+i))+": "+err.Error(),
					http.StatusBadRequest,
				)
				return
			}
		}

		accepted, duplicates, err := store.InsertEvents(events)
		if err != nil {
			http.Error(w, "failed to store events", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(eventsResponse{
			Accepted:   accepted,
			Duplicates: duplicates,
		})
	}
}
func handleCampaignStats(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		const prefix = "/campaigns/"
		const suffix = "/stats"

		path := r.URL.Path

		if len(path) <= len(prefix)+len(suffix) ||
			path[:len(prefix)] != prefix ||
			path[len(path)-len(suffix):] != suffix {
			http.NotFound(w, r)
			return
		}

		campaignID := path[len(prefix) : len(path)-len(suffix)]

		if campaignID == "" {
			http.NotFound(w, r)
			return
		}

		stats, err := store.GetCampaignStats(campaignID)
		if err != nil {
			http.Error(w, "failed to get campaign stats", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(stats); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
			return
		}
	}
}

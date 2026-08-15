package main

import (
	"log"
	"net/http"
)

func main() {
	store, err := NewStore("events.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Campaign Events API is running"))
	})

	mux.HandleFunc("/events", handleEvents(store))
	mux.HandleFunc("/campaigns/", handleCampaignStats(store))

	log.Println("Campaign Events API listening on http://localhost:8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

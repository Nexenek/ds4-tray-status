package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ServerStatus represents the JSON response from ds4-server's /status endpoint.
type ServerStatus struct {
	State      string  `json:"state"`
	Detail     string  `json:"detail"`
	Model      string  `json:"model"`
	Uptime     float64 `json:"uptime"`
	StatusSince float64 `json:"status_since"`
}

// pollServerStatus fetches the status from the ds4-server at the given URL.
// Returns the parsed status, or nil with an error message on failure.
func pollServerStatus(url string) (*ServerStatus, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var status ServerStatus
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&status); err != nil {
		return nil, fmt.Errorf("parse error: %v", err)
	}
	return &status, nil
}

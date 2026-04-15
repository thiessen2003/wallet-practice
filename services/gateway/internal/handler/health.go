package handler

import (
	"encoding/json"
	"net/http"
)

type statusResponse struct {
	Status string `json:"status"`
}

// Healthz is a liveness probe — always 200 if the process is running.
func Healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(statusResponse{Status: "ok"}) //nolint:errcheck
}

// Readyz is a readiness probe — Phase 1 returns 200 immediately.
// Phase 3 will check downstream gRPC connectivity.
func Readyz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(statusResponse{Status: "ready"}) //nolint:errcheck
}

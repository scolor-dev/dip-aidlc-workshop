// Package health provides the GET /health endpoint used by the deployment
// environment's load balancer / orchestrator for liveness checks, per
// nfr-design/logical-components.md §1.
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Pinger is satisfied by the database connection pool. It is defined here
// (rather than imported from a specific driver) so this package stays
// decoupled from the storage implementation.
type Pinger interface {
	Ping(ctx context.Context) error
}

type response struct {
	Status string `json:"status"`
}

// Handler returns an http.HandlerFunc that reports "ok" when the database
// is reachable and "unavailable" (with HTTP 503) otherwise.
func Handler(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		body := response{Status: "ok"}
		status := http.StatusOK
		if err := db.Ping(ctx); err != nil {
			body.Status = "unavailable"
			status = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}
}

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type DependencyCheck struct {
	Name string
	Ping func(context.Context) error
}

type HealthHandler struct {
	dependencies []DependencyCheck
}

func NewHealthHandler(dependencies ...DependencyCheck) *HealthHandler {
	return &HealthHandler{
		dependencies: dependencies,
	}
}

func (h *HealthHandler) Live(
	w http.ResponseWriter,
	r *http.Request,
) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "alive",
	})
}

func (h *HealthHandler) Ready(
	w http.ResponseWriter,
	r *http.Request,
) {
	for _, dependency := range h.dependencies {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		err := dependency.Ping(ctx)
		cancel()

		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":     "not_ready",
				"dependency": dependency.Name,
			})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ready",
	})
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}

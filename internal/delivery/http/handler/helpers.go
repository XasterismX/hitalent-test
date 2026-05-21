package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/rodionkiselev/org-api/internal/domain"
)

func respondJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

func respondError(w http.ResponseWriter, err error) {
	type errResp struct {
		Error string `json:"error"`
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		respondJSON(w, http.StatusNotFound, errResp{Error: err.Error()})
	case errors.Is(err, domain.ErrDuplicateName),
		errors.Is(err, domain.ErrCyclicTree),
		errors.Is(err, domain.ErrSelfParent):
		respondJSON(w, http.StatusConflict, errResp{Error: err.Error()})
	case errors.Is(err, domain.ErrBadRequest),
		errors.Is(err, domain.ErrMissingReassign):
		respondJSON(w, http.StatusBadRequest, errResp{Error: err.Error()})
	default:
		slog.Error("internal error", "error", err)
		respondJSON(w, http.StatusInternalServerError, errResp{Error: "internal server error"})
	}
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

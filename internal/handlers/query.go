package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/maestroh1git/e2e-analytics/internal/storage"
	"github.com/rs/zerolog"
)

// QueryHandler handles analytics query endpoints
type QueryHandler struct {
	storage *storage.MongoDB
	logger  zerolog.Logger
}

// NewQueryHandler creates a new query handler
func NewQueryHandler(storage *storage.MongoDB, logger zerolog.Logger) *QueryHandler {
	return &QueryHandler{
		storage: storage,
		logger:  logger,
	}
}

// GetEvents handles GET /v1/query/events
func (h *QueryHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	filter := storage.EventFilter{
		EventName: r.URL.Query().Get("event_name"),
		UserID:    r.URL.Query().Get("user_id"),
		SessionID: r.URL.Query().Get("session_id"),
		Limit:     100,
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 1000 {
			filter.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	if startStr := r.URL.Query().Get("start_time"); startStr != "" {
		if t, err := time.Parse(time.RFC3339, startStr); err == nil {
			filter.StartTime = t
		}
	}

	if endStr := r.URL.Query().Get("end_time"); endStr != "" {
		if t, err := time.Parse(time.RFC3339, endStr); err == nil {
			filter.EndTime = t
		}
	}

	events, err := h.storage.GetEvents(r.Context(), projectID, filter)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get events")
		h.respondError(w, http.StatusInternalServerError, "Failed to get events")
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"events": events,
		"count":  len(events),
	})
}

// GetSessions handles GET /v1/query/sessions
func (h *QueryHandler) GetSessions(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	filter := storage.SessionFilter{
		UserID: r.URL.Query().Get("user_id"),
		Limit:  100,
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 1000 {
			filter.Limit = limit
		}
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	if startStr := r.URL.Query().Get("start_time"); startStr != "" {
		if t, err := time.Parse(time.RFC3339, startStr); err == nil {
			filter.StartTime = t
		}
	}

	if endStr := r.URL.Query().Get("end_time"); endStr != "" {
		if t, err := time.Parse(time.RFC3339, endStr); err == nil {
			filter.EndTime = t
		}
	}

	sessions, err := h.storage.GetSessions(r.Context(), projectID, filter)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get sessions")
		h.respondError(w, http.StatusInternalServerError, "Failed to get sessions")
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"sessions": sessions,
		"count":    len(sessions),
	})
}

// GetSession handles GET /v1/query/sessions/{session_id}
func (h *QueryHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sessionID := vars["session_id"]

	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	session, err := h.storage.GetSession(r.Context(), projectID, sessionID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get session")
		h.respondError(w, http.StatusNotFound, "Session not found")
		return
	}

	h.respondJSON(w, http.StatusOK, session)
}

// GetUser handles GET /v1/query/users/{user_id}
func (h *QueryHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	user, err := h.storage.GetUser(r.Context(), projectID, userID)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user")
		h.respondError(w, http.StatusNotFound, "User not found")
		return
	}

	h.respondJSON(w, http.StatusOK, user)
}

// GetEventCounts handles GET /v1/query/metrics/events
func (h *QueryHandler) GetEventCounts(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	startTime, endTime := h.parseTimeRange(r)

	counts, err := h.storage.GetEventCounts(r.Context(), projectID, startTime, endTime)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get event counts")
		h.respondError(w, http.StatusInternalServerError, "Failed to get event counts")
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"event_counts": counts,
		"start_time":   startTime,
		"end_time":     endTime,
	})
}

// GetDailyStats handles GET /v1/query/metrics/daily
func (h *QueryHandler) GetDailyStats(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	startTime, endTime := h.parseTimeRange(r)

	stats, err := h.storage.GetDailyStats(r.Context(), projectID, startTime, endTime)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get daily stats")
		h.respondError(w, http.StatusInternalServerError, "Failed to get daily stats")
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"daily_stats": stats,
		"start_time":  startTime,
		"end_time":    endTime,
	})
}

// GetReferrerStats handles GET /v1/query/metrics/referrers
func (h *QueryHandler) GetReferrerStats(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	startTime, endTime := h.parseTimeRange(r)

	stats, err := h.storage.GetReferrerStats(r.Context(), projectID, startTime, endTime)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get referrer stats")
		h.respondError(w, http.StatusInternalServerError, "Failed to get referrer stats")
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"referrer_stats": stats,
		"start_time":     startTime,
		"end_time":       endTime,
	})
}

// GetUTMStats handles GET /v1/query/metrics/utm
func (h *QueryHandler) GetUTMStats(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	startTime, endTime := h.parseTimeRange(r)

	stats, err := h.storage.GetUTMStats(r.Context(), projectID, startTime, endTime)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get UTM stats")
		h.respondError(w, http.StatusInternalServerError, "Failed to get UTM stats")
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"utm_stats":  stats,
		"start_time": startTime,
		"end_time":   endTime,
	})
}

// parseTimeRange extracts start and end times from query params, defaulting to last 7 days
func (h *QueryHandler) parseTimeRange(r *http.Request) (time.Time, time.Time) {
	endTime := time.Now()
	startTime := endTime.AddDate(0, 0, -7) // Default to last 7 days

	if startStr := r.URL.Query().Get("start_time"); startStr != "" {
		if t, err := time.Parse(time.RFC3339, startStr); err == nil {
			startTime = t
		}
	}

	if endStr := r.URL.Query().Get("end_time"); endStr != "" {
		if t, err := time.Parse(time.RFC3339, endStr); err == nil {
			endTime = t
		}
	}

	return startTime, endTime
}

func (h *QueryHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *QueryHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, map[string]interface{}{
		"error":   true,
		"message": message,
	})
}

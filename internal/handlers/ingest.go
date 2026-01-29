package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/maestroh1git/e2e-analytics/internal/models"
	"github.com/maestroh1git/e2e-analytics/internal/storage"
	"github.com/rs/zerolog"
)

// IngestHandler handles event ingestion endpoints
type IngestHandler struct {
	storage *storage.MongoDB
	logger  zerolog.Logger
}

// NewIngestHandler creates a new ingest handler
func NewIngestHandler(storage *storage.MongoDB, logger zerolog.Logger) *IngestHandler {
	return &IngestHandler{
		storage: storage,
		logger:  logger,
	}
}

// Track handles POST /v1/track - single event tracking
func (h *IngestHandler) Track(w http.ResponseWriter, r *http.Request) {
	var req models.TrackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if req.ProjectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}
	if req.EventName == "" {
		h.respondError(w, http.StatusBadRequest, "event_name is required")
		return
	}
	if req.AnonymousID == "" && req.UserID == "" {
		h.respondError(w, http.StatusBadRequest, "anonymous_id or user_id is required")
		return
	}

	// Set timestamp if not provided
	timestamp := time.Now()
	if req.Timestamp != nil {
		timestamp = *req.Timestamp
	}

	// Extract IP from request if not in context
	if req.Context.IP == "" {
		req.Context.IP = getClientIP(r)
	}

	event := &models.Event{
		ProjectID:   req.ProjectID,
		SessionID:   req.SessionID,
		UserID:      req.UserID,
		AnonymousID: req.AnonymousID,
		EventName:   req.EventName,
		Properties:  req.Properties,
		Context:     req.Context,
		Timestamp:   timestamp,
		ReceivedAt:  time.Now(),
	}

	if err := h.storage.InsertEvent(r.Context(), event); err != nil {
		h.logger.Error().Err(err).Msg("Failed to insert event")
		h.respondError(w, http.StatusInternalServerError, "Failed to track event")
		return
	}

	// Update session if session_id provided
	if req.SessionID != "" {
		session := &models.Session{
			ProjectID:   req.ProjectID,
			SessionID:   req.SessionID,
			UserID:      req.UserID,
			AnonymousID: req.AnonymousID,
			StartedAt:   timestamp,
			UpdatedAt:   time.Now(),
			Platform:    req.Context.Platform,
			OS:          req.Context.OS,
			Browser:     req.Context.Browser,
			DeviceModel: req.Context.DeviceModel,
			AppVersion:  req.Context.AppVersion,
			Country:     req.Context.Country,
			City:        req.Context.City,
		}
		if err := h.storage.UpsertSession(r.Context(), session); err != nil {
			h.logger.Error().Err(err).Msg("Failed to update session")
		}
	}

	h.logger.Debug().
		Str("project_id", req.ProjectID).
		Str("event_name", req.EventName).
		Msg("Event tracked")

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

// BatchTrack handles POST /v1/track/batch - multiple event tracking
func (h *IngestHandler) BatchTrack(w http.ResponseWriter, r *http.Request) {
	var req models.BatchTrackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ProjectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}
	if len(req.Events) == 0 {
		h.respondError(w, http.StatusBadRequest, "events array is required")
		return
	}

	clientIP := getClientIP(r)
	now := time.Now()

	events := make([]*models.Event, len(req.Events))
	for i, e := range req.Events {
		timestamp := now
		if e.Timestamp != nil {
			timestamp = *e.Timestamp
		}

		if e.Context.IP == "" {
			e.Context.IP = clientIP
		}

		events[i] = &models.Event{
			ProjectID:   req.ProjectID,
			SessionID:   e.SessionID,
			UserID:      e.UserID,
			AnonymousID: e.AnonymousID,
			EventName:   e.EventName,
			Properties:  e.Properties,
			Context:     e.Context,
			Timestamp:   timestamp,
			ReceivedAt:  now,
		}
	}

	if err := h.storage.InsertEvents(r.Context(), events); err != nil {
		h.logger.Error().Err(err).Msg("Failed to insert batch events")
		h.respondError(w, http.StatusInternalServerError, "Failed to track events")
		return
	}

	h.logger.Debug().
		Str("project_id", req.ProjectID).
		Int("count", len(events)).
		Msg("Batch events tracked")

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"count":   len(events),
	})
}

// Identify handles POST /v1/identify - link anonymous to user
func (h *IngestHandler) Identify(w http.ResponseWriter, r *http.Request) {
	var req models.IdentifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ProjectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}
	if req.UserID == "" {
		h.respondError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	now := time.Now()

	// Create/update user
	user := &models.User{
		ProjectID:   req.ProjectID,
		UserID:      req.UserID,
		AnonymousID: req.AnonymousID,
		Traits:      req.Traits,
		FirstSeen:   now,
		LastSeen:    now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := h.storage.UpsertUser(r.Context(), user); err != nil {
		h.logger.Error().Err(err).Msg("Failed to upsert user")
		h.respondError(w, http.StatusInternalServerError, "Failed to identify user")
		return
	}

	// Link anonymous events/sessions to user if anonymous_id provided
	if req.AnonymousID != "" {
		if err := h.storage.LinkAnonymousToUser(r.Context(), req.ProjectID, req.UserID, req.AnonymousID); err != nil {
			h.logger.Error().Err(err).Msg("Failed to link anonymous to user")
		}
	}

	h.logger.Debug().
		Str("project_id", req.ProjectID).
		Str("user_id", req.UserID).
		Msg("User identified")

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

// SessionStart handles POST /v1/session/start
func (h *IngestHandler) SessionStart(w http.ResponseWriter, r *http.Request) {
	var req models.SessionStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ProjectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}
	if req.SessionID == "" {
		h.respondError(w, http.StatusBadRequest, "session_id is required")
		return
	}
	if req.AnonymousID == "" {
		h.respondError(w, http.StatusBadRequest, "anonymous_id is required")
		return
	}

	if req.Context.IP == "" {
		req.Context.IP = getClientIP(r)
	}

	now := time.Now()
	session := &models.Session{
		ProjectID:        req.ProjectID,
		SessionID:        req.SessionID,
		UserID:           req.UserID,
		AnonymousID:      req.AnonymousID,
		StartedAt:        now,
		UpdatedAt:        now,
		FirstReferrer:    req.Context.Referrer,
		FirstUTMSource:   req.Context.UTMSource,
		FirstUTMMedium:   req.Context.UTMMedium,
		FirstUTMCampaign: req.Context.UTMCampaign,
		LandingPage:      req.Context.PageURL,
		LandingScreen:    req.Context.ScreenName,
		Platform:         req.Context.Platform,
		OS:               req.Context.OS,
		Browser:          req.Context.Browser,
		DeviceModel:      req.Context.DeviceModel,
		AppVersion:       req.Context.AppVersion,
		Country:          req.Context.Country,
		City:             req.Context.City,
	}

	if err := h.storage.UpsertSession(r.Context(), session); err != nil {
		h.logger.Error().Err(err).Msg("Failed to start session")
		h.respondError(w, http.StatusInternalServerError, "Failed to start session")
		return
	}

	h.logger.Debug().
		Str("project_id", req.ProjectID).
		Str("session_id", req.SessionID).
		Msg("Session started")

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

// SessionEnd handles POST /v1/session/end
func (h *IngestHandler) SessionEnd(w http.ResponseWriter, r *http.Request) {
	var req models.SessionEndRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ProjectID == "" || req.SessionID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id and session_id are required")
		return
	}

	if err := h.storage.EndSession(r.Context(), req.ProjectID, req.SessionID); err != nil {
		h.logger.Error().Err(err).Msg("Failed to end session")
		h.respondError(w, http.StatusInternalServerError, "Failed to end session")
		return
	}

	h.logger.Debug().
		Str("project_id", req.ProjectID).
		Str("session_id", req.SessionID).
		Msg("Session ended")

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

// SessionHeartbeat handles POST /v1/session/heartbeat
func (h *IngestHandler) SessionHeartbeat(w http.ResponseWriter, r *http.Request) {
	var req models.SessionHeartbeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ProjectID == "" || req.SessionID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id and session_id are required")
		return
	}

	// Just update the session's updated_at timestamp
	session := &models.Session{
		ProjectID: req.ProjectID,
		SessionID: req.SessionID,
		UpdatedAt: time.Now(),
	}

	if err := h.storage.UpsertSession(r.Context(), session); err != nil {
		h.logger.Error().Err(err).Msg("Failed to update session heartbeat")
		h.respondError(w, http.StatusInternalServerError, "Failed to update session")
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

func (h *IngestHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *IngestHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, map[string]interface{}{
		"error":   true,
		"message": message,
	})
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// Fall back to RemoteAddr
	return r.RemoteAddr
}

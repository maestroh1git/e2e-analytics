package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/maestroh1git/e2e-analytics/internal/models"
	"github.com/maestroh1git/e2e-analytics/internal/storage"
	"github.com/rs/zerolog"
)

// AdminHandler handles admin endpoints for project management
type AdminHandler struct {
	storage     *storage.MongoDB
	logger      zerolog.Logger
	adminAPIKey string
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(storage *storage.MongoDB, logger zerolog.Logger, adminAPIKey string) *AdminHandler {
	return &AdminHandler{
		storage:     storage,
		logger:      logger,
		adminAPIKey: adminAPIKey,
	}
}

// CreateProject handles POST /v1/admin/projects
func (h *AdminHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	// Verify admin API key
	if !h.verifyAdminKey(r) {
		h.respondError(w, http.StatusUnauthorized, "Invalid admin API key")
		return
	}

	var req models.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ProjectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}
	if req.Name == "" {
		h.respondError(w, http.StatusBadRequest, "name is required")
		return
	}

	project, err := h.storage.CreateProject(r.Context(), &req)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to create project")
		h.respondError(w, http.StatusInternalServerError, "Failed to create project")
		return
	}

	h.logger.Info().
		Str("project_id", project.ProjectID).
		Str("name", project.Name).
		Msg("Project created")

	h.respondJSON(w, http.StatusCreated, models.ProjectResponse{
		ProjectID: project.ProjectID,
		Name:      project.Name,
		APIKey:    project.APIKey,
		Active:    project.Active,
	})
}

// GetProject handles GET /v1/admin/projects/{project_id}
func (h *AdminHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	if !h.verifyAdminKey(r) {
		h.respondError(w, http.StatusUnauthorized, "Invalid admin API key")
		return
	}

	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		h.respondError(w, http.StatusBadRequest, "project_id is required")
		return
	}

	project, err := h.storage.GetProjectByID(r.Context(), projectID)
	if err != nil {
		h.respondError(w, http.StatusNotFound, "Project not found")
		return
	}

	h.respondJSON(w, http.StatusOK, models.ProjectResponse{
		ProjectID: project.ProjectID,
		Name:      project.Name,
		APIKey:    project.APIKey,
		Active:    project.Active,
	})
}

func (h *AdminHandler) verifyAdminKey(r *http.Request) bool {
	if h.adminAPIKey == "" {
		return true // No admin key configured, allow all (dev mode)
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return false
	}

	// Expected format: "Bearer <api_key>"
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		return authHeader[7:] == h.adminAPIKey
	}

	return false
}

func (h *AdminHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *AdminHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, map[string]interface{}{
		"error":   true,
		"message": message,
	})
}

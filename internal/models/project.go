package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Project represents a registered project/app using the analytics service
type Project struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	ProjectID string             `bson:"project_id" json:"project_id"` // Human-readable project identifier
	Name      string             `bson:"name" json:"name"`
	APIKey    string             `bson:"api_key" json:"api_key"` // For authenticating requests

	// Settings
	AllowedOrigins []string `bson:"allowed_origins,omitempty" json:"allowed_origins,omitempty"`
	Active         bool     `bson:"active" json:"active"`

	// Timestamps
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// CreateProjectRequest is the API request for creating a project
type CreateProjectRequest struct {
	ProjectID      string   `json:"project_id"`
	Name           string   `json:"name"`
	AllowedOrigins []string `json:"allowed_origins,omitempty"`
}

// ProjectResponse is the API response for project operations
type ProjectResponse struct {
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
	APIKey    string `json:"api_key"`
	Active    bool   `json:"active"`
}

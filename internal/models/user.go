package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents an identified user across sessions
type User struct {
	ID          primitive.ObjectID     `bson:"_id,omitempty" json:"id,omitempty"`
	ProjectID   string                 `bson:"project_id" json:"project_id"`
	UserID      string                 `bson:"user_id" json:"user_id"`
	AnonymousID string                 `bson:"anonymous_id,omitempty" json:"anonymous_id,omitempty"`

	// User traits/properties
	Traits map[string]interface{} `bson:"traits,omitempty" json:"traits,omitempty"`

	// Timestamps
	FirstSeen time.Time `bson:"first_seen" json:"first_seen"`
	LastSeen  time.Time `bson:"last_seen" json:"last_seen"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`

	// Aggregated metrics
	TotalSessions int `bson:"total_sessions" json:"total_sessions"`
	TotalEvents   int `bson:"total_events" json:"total_events"`

	// First touch attribution (from first session)
	FirstReferrer    string `bson:"first_referrer,omitempty" json:"first_referrer,omitempty"`
	FirstUTMSource   string `bson:"first_utm_source,omitempty" json:"first_utm_source,omitempty"`
	FirstUTMMedium   string `bson:"first_utm_medium,omitempty" json:"first_utm_medium,omitempty"`
	FirstUTMCampaign string `bson:"first_utm_campaign,omitempty" json:"first_utm_campaign,omitempty"`
}

// IdentifyRequest links an anonymous ID to a user ID
type IdentifyRequest struct {
	ProjectID   string                 `json:"project_id"`
	UserID      string                 `json:"user_id"`
	AnonymousID string                 `json:"anonymous_id,omitempty"`
	Traits      map[string]interface{} `json:"traits,omitempty"`
}

// AliasRequest links two user IDs together
type AliasRequest struct {
	ProjectID  string `json:"project_id"`
	UserID     string `json:"user_id"`
	PreviousID string `json:"previous_id"`
}

package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Session represents a user session
type Session struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	SessionID   string             `bson:"session_id" json:"session_id"`
	ProjectID   string             `bson:"project_id" json:"project_id"`
	UserID      string             `bson:"user_id,omitempty" json:"user_id,omitempty"`
	AnonymousID string             `bson:"anonymous_id" json:"anonymous_id"`

	// Session timing
	StartedAt time.Time  `bson:"started_at" json:"started_at"`
	EndedAt   *time.Time `bson:"ended_at,omitempty" json:"ended_at,omitempty"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`

	// Session metrics
	EventCount int   `bson:"event_count" json:"event_count"`
	Duration   int64 `bson:"duration" json:"duration"` // Duration in seconds

	// First touch attribution
	FirstReferrer    string `bson:"first_referrer,omitempty" json:"first_referrer,omitempty"`
	FirstUTMSource   string `bson:"first_utm_source,omitempty" json:"first_utm_source,omitempty"`
	FirstUTMMedium   string `bson:"first_utm_medium,omitempty" json:"first_utm_medium,omitempty"`
	FirstUTMCampaign string `bson:"first_utm_campaign,omitempty" json:"first_utm_campaign,omitempty"`

	// Entry point
	LandingPage   string `bson:"landing_page,omitempty" json:"landing_page,omitempty"`
	LandingScreen string `bson:"landing_screen,omitempty" json:"landing_screen,omitempty"`

	// Device context (captured at session start)
	Platform    string `bson:"platform,omitempty" json:"platform,omitempty"`
	OS          string `bson:"os,omitempty" json:"os,omitempty"`
	Browser     string `bson:"browser,omitempty" json:"browser,omitempty"`
	DeviceModel string `bson:"device_model,omitempty" json:"device_model,omitempty"`
	AppVersion  string `bson:"app_version,omitempty" json:"app_version,omitempty"`

	// Location
	Country string `bson:"country,omitempty" json:"country,omitempty"`
	City    string `bson:"city,omitempty" json:"city,omitempty"`
}

// SessionStartRequest is the API request for starting a session
type SessionStartRequest struct {
	ProjectID   string       `json:"project_id"`
	SessionID   string       `json:"session_id"`
	AnonymousID string       `json:"anonymous_id"`
	UserID      string       `json:"user_id,omitempty"`
	Context     EventContext `json:"context,omitempty"`
}

// SessionEndRequest is the API request for ending a session
type SessionEndRequest struct {
	ProjectID string `json:"project_id"`
	SessionID string `json:"session_id"`
}

// SessionHeartbeatRequest keeps the session alive
type SessionHeartbeatRequest struct {
	ProjectID string `json:"project_id"`
	SessionID string `json:"session_id"`
}

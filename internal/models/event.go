package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Event represents a tracked analytics event
type Event struct {
	ID          primitive.ObjectID     `bson:"_id,omitempty" json:"id,omitempty"`
	ProjectID   string                 `bson:"project_id" json:"project_id"`
	SessionID   string                 `bson:"session_id" json:"session_id"`
	UserID      string                 `bson:"user_id,omitempty" json:"user_id,omitempty"`
	AnonymousID string                 `bson:"anonymous_id" json:"anonymous_id"`
	EventName   string                 `bson:"event_name" json:"event_name"`
	Properties  map[string]interface{} `bson:"properties,omitempty" json:"properties,omitempty"`
	Context     EventContext           `bson:"context" json:"context"`
	Timestamp   time.Time              `bson:"timestamp" json:"timestamp"`
	ReceivedAt  time.Time              `bson:"received_at" json:"received_at"`
}

// EventContext contains contextual information about the event
type EventContext struct {
	// Device info
	Platform    string `bson:"platform,omitempty" json:"platform,omitempty"`       // web, ios, android, flutter
	OS          string `bson:"os,omitempty" json:"os,omitempty"`                   // iOS 17, Android 14, Windows 11
	OSVersion   string `bson:"os_version,omitempty" json:"os_version,omitempty"`
	DeviceModel string `bson:"device_model,omitempty" json:"device_model,omitempty"`
	AppVersion  string `bson:"app_version,omitempty" json:"app_version,omitempty"`

	// Browser info (web)
	Browser        string `bson:"browser,omitempty" json:"browser,omitempty"`
	BrowserVersion string `bson:"browser_version,omitempty" json:"browser_version,omitempty"`

	// Location
	IP      string `bson:"ip,omitempty" json:"ip,omitempty"`
	Country string `bson:"country,omitempty" json:"country,omitempty"`
	City    string `bson:"city,omitempty" json:"city,omitempty"`

	// Attribution
	Referrer    string `bson:"referrer,omitempty" json:"referrer,omitempty"`
	UTMSource   string `bson:"utm_source,omitempty" json:"utm_source,omitempty"`
	UTMMedium   string `bson:"utm_medium,omitempty" json:"utm_medium,omitempty"`
	UTMCampaign string `bson:"utm_campaign,omitempty" json:"utm_campaign,omitempty"`
	UTMContent  string `bson:"utm_content,omitempty" json:"utm_content,omitempty"`
	UTMTerm     string `bson:"utm_term,omitempty" json:"utm_term,omitempty"`

	// Page info (web)
	PageURL   string `bson:"page_url,omitempty" json:"page_url,omitempty"`
	PageTitle string `bson:"page_title,omitempty" json:"page_title,omitempty"`
	PagePath  string `bson:"page_path,omitempty" json:"page_path,omitempty"`

	// Screen info (mobile)
	ScreenName string `bson:"screen_name,omitempty" json:"screen_name,omitempty"`

	// Locale
	Locale   string `bson:"locale,omitempty" json:"locale,omitempty"`
	Timezone string `bson:"timezone,omitempty" json:"timezone,omitempty"`
}

// TrackRequest is the API request for tracking events
type TrackRequest struct {
	ProjectID   string                 `json:"project_id"`
	SessionID   string                 `json:"session_id"`
	UserID      string                 `json:"user_id,omitempty"`
	AnonymousID string                 `json:"anonymous_id"`
	EventName   string                 `json:"event_name"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
	Context     EventContext           `json:"context,omitempty"`
	Timestamp   *time.Time             `json:"timestamp,omitempty"`
}

// BatchTrackRequest is the API request for tracking multiple events
type BatchTrackRequest struct {
	ProjectID string         `json:"project_id"`
	Events    []TrackRequest `json:"events"`
}

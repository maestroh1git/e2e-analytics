package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/maestroh1git/e2e-analytics/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB wraps mongo client with analytics operations
type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
}

// NewMongoDB creates a new MongoDB connection
func NewMongoDB(ctx context.Context, uri, dbName string) (*MongoDB, error) {
	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db := client.Database(dbName)

	storage := &MongoDB{
		client:   client,
		database: db,
	}

	// Create indexes
	if err := storage.createIndexes(ctx); err != nil {
		return nil, fmt.Errorf("failed to create indexes: %w", err)
	}

	return storage, nil
}

func (m *MongoDB) createIndexes(ctx context.Context) error {
	// Events indexes
	eventsIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "timestamp", Value: -1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "event_name", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "session_id", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "user_id", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "anonymous_id", Value: 1}}},
	}
	if _, err := m.database.Collection("events").Indexes().CreateMany(ctx, eventsIndexes); err != nil {
		return err
	}

	// Sessions indexes
	sessionsIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "session_id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "started_at", Value: -1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "user_id", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "anonymous_id", Value: 1}}},
	}
	if _, err := m.database.Collection("sessions").Indexes().CreateMany(ctx, sessionsIndexes); err != nil {
		return err
	}

	// Users indexes
	usersIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "user_id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "anonymous_id", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "last_seen", Value: -1}}},
	}
	if _, err := m.database.Collection("users").Indexes().CreateMany(ctx, usersIndexes); err != nil {
		return err
	}

	// Projects indexes
	projectsIndexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "project_id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "api_key", Value: 1}}, Options: options.Index().SetUnique(true)},
	}
	if _, err := m.database.Collection("projects").Indexes().CreateMany(ctx, projectsIndexes); err != nil {
		return err
	}

	return nil
}

// Close closes the MongoDB connection
func (m *MongoDB) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

// Ping checks if MongoDB is reachable
func (m *MongoDB) Ping(ctx context.Context) error {
	return m.client.Ping(ctx, nil)
}

// ==================== Projects ====================

// CreateProject creates a new project
func (m *MongoDB) CreateProject(ctx context.Context, req *models.CreateProjectRequest) (*models.Project, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return nil, err
	}

	project := &models.Project{
		ProjectID:      req.ProjectID,
		Name:           req.Name,
		APIKey:         apiKey,
		AllowedOrigins: req.AllowedOrigins,
		Active:         true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	result, err := m.database.Collection("projects").InsertOne(ctx, project)
	if err != nil {
		return nil, err
	}

	project.ID = result.InsertedID.(primitive.ObjectID)
	return project, nil
}

// GetProjectByAPIKey retrieves a project by API key
func (m *MongoDB) GetProjectByAPIKey(ctx context.Context, apiKey string) (*models.Project, error) {
	var project models.Project
	err := m.database.Collection("projects").FindOne(ctx, bson.M{"api_key": apiKey}).Decode(&project)
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// GetProjectByID retrieves a project by project ID
func (m *MongoDB) GetProjectByID(ctx context.Context, projectID string) (*models.Project, error) {
	var project models.Project
	err := m.database.Collection("projects").FindOne(ctx, bson.M{"project_id": projectID}).Decode(&project)
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// ==================== Events ====================

// InsertEvent inserts a single event
func (m *MongoDB) InsertEvent(ctx context.Context, event *models.Event) error {
	_, err := m.database.Collection("events").InsertOne(ctx, event)
	return err
}

// InsertEvents inserts multiple events
func (m *MongoDB) InsertEvents(ctx context.Context, events []*models.Event) error {
	docs := make([]interface{}, len(events))
	for i, event := range events {
		docs[i] = event
	}
	_, err := m.database.Collection("events").InsertMany(ctx, docs)
	return err
}

// GetEvents retrieves events with filters
func (m *MongoDB) GetEvents(ctx context.Context, projectID string, filter EventFilter) ([]*models.Event, error) {
	query := bson.M{"project_id": projectID}

	if filter.EventName != "" {
		query["event_name"] = filter.EventName
	}
	if filter.UserID != "" {
		query["user_id"] = filter.UserID
	}
	if filter.SessionID != "" {
		query["session_id"] = filter.SessionID
	}
	if !filter.StartTime.IsZero() {
		if query["timestamp"] == nil {
			query["timestamp"] = bson.M{}
		}
		query["timestamp"].(bson.M)["$gte"] = filter.StartTime
	}
	if !filter.EndTime.IsZero() {
		if query["timestamp"] == nil {
			query["timestamp"] = bson.M{}
		}
		query["timestamp"].(bson.M)["$lte"] = filter.EndTime
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(int64(filter.Limit))
	if filter.Offset > 0 {
		opts.SetSkip(int64(filter.Offset))
	}

	cursor, err := m.database.Collection("events").Find(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var events []*models.Event
	if err := cursor.All(ctx, &events); err != nil {
		return nil, err
	}
	return events, nil
}

// EventFilter contains filters for event queries
type EventFilter struct {
	EventName string
	UserID    string
	SessionID string
	StartTime time.Time
	EndTime   time.Time
	Limit     int
	Offset    int
}

// ==================== Sessions ====================

// UpsertSession creates or updates a session
func (m *MongoDB) UpsertSession(ctx context.Context, session *models.Session) error {
	filter := bson.M{
		"project_id": session.ProjectID,
		"session_id": session.SessionID,
	}

	update := bson.M{
		"$set": bson.M{
			"user_id":      session.UserID,
			"anonymous_id": session.AnonymousID,
			"updated_at":   time.Now(),
			"platform":     session.Platform,
			"os":           session.OS,
			"browser":      session.Browser,
			"device_model": session.DeviceModel,
			"app_version":  session.AppVersion,
			"country":      session.Country,
			"city":         session.City,
		},
		"$setOnInsert": bson.M{
			"started_at":         session.StartedAt,
			"first_referrer":     session.FirstReferrer,
			"first_utm_source":   session.FirstUTMSource,
			"first_utm_medium":   session.FirstUTMMedium,
			"first_utm_campaign": session.FirstUTMCampaign,
			"landing_page":       session.LandingPage,
			"landing_screen":     session.LandingScreen,
		},
		"$inc": bson.M{
			"event_count": 1,
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := m.database.Collection("sessions").UpdateOne(ctx, filter, update, opts)
	return err
}

// EndSession marks a session as ended
func (m *MongoDB) EndSession(ctx context.Context, projectID, sessionID string) error {
	now := time.Now()
	filter := bson.M{
		"project_id": projectID,
		"session_id": sessionID,
	}

	// First, get the session to calculate duration
	var session models.Session
	if err := m.database.Collection("sessions").FindOne(ctx, filter).Decode(&session); err != nil {
		return err
	}

	duration := int64(now.Sub(session.StartedAt).Seconds())

	update := bson.M{
		"$set": bson.M{
			"ended_at":   now,
			"updated_at": now,
			"duration":   duration,
		},
	}

	_, err := m.database.Collection("sessions").UpdateOne(ctx, filter, update)
	return err
}

// GetSession retrieves a session
func (m *MongoDB) GetSession(ctx context.Context, projectID, sessionID string) (*models.Session, error) {
	var session models.Session
	filter := bson.M{
		"project_id": projectID,
		"session_id": sessionID,
	}
	err := m.database.Collection("sessions").FindOne(ctx, filter).Decode(&session)
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// GetSessions retrieves sessions with filters
func (m *MongoDB) GetSessions(ctx context.Context, projectID string, filter SessionFilter) ([]*models.Session, error) {
	query := bson.M{"project_id": projectID}

	if filter.UserID != "" {
		query["user_id"] = filter.UserID
	}
	if !filter.StartTime.IsZero() {
		if query["started_at"] == nil {
			query["started_at"] = bson.M{}
		}
		query["started_at"].(bson.M)["$gte"] = filter.StartTime
	}
	if !filter.EndTime.IsZero() {
		if query["started_at"] == nil {
			query["started_at"] = bson.M{}
		}
		query["started_at"].(bson.M)["$lte"] = filter.EndTime
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "started_at", Value: -1}}).
		SetLimit(int64(filter.Limit))
	if filter.Offset > 0 {
		opts.SetSkip(int64(filter.Offset))
	}

	cursor, err := m.database.Collection("sessions").Find(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var sessions []*models.Session
	if err := cursor.All(ctx, &sessions); err != nil {
		return nil, err
	}
	return sessions, nil
}

// SessionFilter contains filters for session queries
type SessionFilter struct {
	UserID    string
	StartTime time.Time
	EndTime   time.Time
	Limit     int
	Offset    int
}

// ==================== Users ====================

// UpsertUser creates or updates a user
func (m *MongoDB) UpsertUser(ctx context.Context, user *models.User) error {
	filter := bson.M{
		"project_id": user.ProjectID,
		"user_id":    user.UserID,
	}

	update := bson.M{
		"$set": bson.M{
			"traits":     user.Traits,
			"last_seen":  time.Now(),
			"updated_at": time.Now(),
		},
		"$setOnInsert": bson.M{
			"anonymous_id":       user.AnonymousID,
			"first_seen":         user.FirstSeen,
			"created_at":         user.CreatedAt,
			"first_referrer":     user.FirstReferrer,
			"first_utm_source":   user.FirstUTMSource,
			"first_utm_medium":   user.FirstUTMMedium,
			"first_utm_campaign": user.FirstUTMCampaign,
		},
		"$inc": bson.M{
			"total_events": 1,
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := m.database.Collection("users").UpdateOne(ctx, filter, update, opts)
	return err
}

// GetUser retrieves a user by user ID
func (m *MongoDB) GetUser(ctx context.Context, projectID, userID string) (*models.User, error) {
	var user models.User
	filter := bson.M{
		"project_id": projectID,
		"user_id":    userID,
	}
	err := m.database.Collection("users").FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// LinkAnonymousToUser links anonymous events/sessions to a user
func (m *MongoDB) LinkAnonymousToUser(ctx context.Context, projectID, userID, anonymousID string) error {
	// Update sessions
	sessionFilter := bson.M{
		"project_id":  projectID,
		"anonymous_id": anonymousID,
		"user_id":     bson.M{"$in": []interface{}{nil, ""}},
	}
	sessionUpdate := bson.M{
		"$set": bson.M{"user_id": userID},
	}
	if _, err := m.database.Collection("sessions").UpdateMany(ctx, sessionFilter, sessionUpdate); err != nil {
		return err
	}

	// Update events
	eventFilter := bson.M{
		"project_id":  projectID,
		"anonymous_id": anonymousID,
		"user_id":     bson.M{"$in": []interface{}{nil, ""}},
	}
	eventUpdate := bson.M{
		"$set": bson.M{"user_id": userID},
	}
	if _, err := m.database.Collection("events").UpdateMany(ctx, eventFilter, eventUpdate); err != nil {
		return err
	}

	return nil
}

// ==================== Analytics Queries ====================

// EventCount represents an event count result
type EventCount struct {
	EventName string `bson:"_id" json:"event_name"`
	Count     int64  `bson:"count" json:"count"`
}

// GetEventCounts returns event counts grouped by event name
func (m *MongoDB) GetEventCounts(ctx context.Context, projectID string, startTime, endTime time.Time) ([]EventCount, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"project_id": projectID,
			"timestamp": bson.M{
				"$gte": startTime,
				"$lte": endTime,
			},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$event_name",
			"count": bson.M{"$sum": 1},
		}}},
		{{Key: "$sort", Value: bson.M{"count": -1}}},
	}

	cursor, err := m.database.Collection("events").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []EventCount
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

// DailyStats represents daily statistics
type DailyStats struct {
	Date     string `bson:"_id" json:"date"`
	Events   int64  `bson:"events" json:"events"`
	Sessions int64  `bson:"sessions" json:"sessions"`
	Users    int64  `bson:"users" json:"users"`
}

// GetDailyStats returns daily event/session/user counts
func (m *MongoDB) GetDailyStats(ctx context.Context, projectID string, startTime, endTime time.Time) ([]DailyStats, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"project_id": projectID,
			"timestamp": bson.M{
				"$gte": startTime,
				"$lte": endTime,
			},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id": bson.M{
				"$dateToString": bson.M{"format": "%Y-%m-%d", "date": "$timestamp"},
			},
			"events":   bson.M{"$sum": 1},
			"sessions": bson.M{"$addToSet": "$session_id"},
			"users":    bson.M{"$addToSet": "$user_id"},
		}}},
		{{Key: "$project", Value: bson.M{
			"_id":      1,
			"events":   1,
			"sessions": bson.M{"$size": "$sessions"},
			"users":    bson.M{"$size": "$users"},
		}}},
		{{Key: "$sort", Value: bson.M{"_id": 1}}},
	}

	cursor, err := m.database.Collection("events").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []DailyStats
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

// ReferrerStats represents referrer statistics
type ReferrerStats struct {
	Referrer string `bson:"_id" json:"referrer"`
	Count    int64  `bson:"count" json:"count"`
}

// GetReferrerStats returns session counts grouped by referrer
func (m *MongoDB) GetReferrerStats(ctx context.Context, projectID string, startTime, endTime time.Time) ([]ReferrerStats, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"project_id": projectID,
			"started_at": bson.M{
				"$gte": startTime,
				"$lte": endTime,
			},
			"first_referrer": bson.M{"$ne": ""},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$first_referrer",
			"count": bson.M{"$sum": 1},
		}}},
		{{Key: "$sort", Value: bson.M{"count": -1}}},
		{{Key: "$limit", Value: 20}},
	}

	cursor, err := m.database.Collection("sessions").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []ReferrerStats
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

// UTMStats represents UTM campaign statistics
type UTMStats struct {
	Source   string `bson:"source" json:"source"`
	Medium   string `bson:"medium" json:"medium"`
	Campaign string `bson:"campaign" json:"campaign"`
	Count    int64  `bson:"count" json:"count"`
}

// GetUTMStats returns session counts grouped by UTM parameters
func (m *MongoDB) GetUTMStats(ctx context.Context, projectID string, startTime, endTime time.Time) ([]UTMStats, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"project_id": projectID,
			"started_at": bson.M{
				"$gte": startTime,
				"$lte": endTime,
			},
			"$or": []bson.M{
				{"first_utm_source": bson.M{"$ne": ""}},
				{"first_utm_medium": bson.M{"$ne": ""}},
				{"first_utm_campaign": bson.M{"$ne": ""}},
			},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id": bson.M{
				"source":   "$first_utm_source",
				"medium":   "$first_utm_medium",
				"campaign": "$first_utm_campaign",
			},
			"count": bson.M{"$sum": 1},
		}}},
		{{Key: "$project", Value: bson.M{
			"source":   "$_id.source",
			"medium":   "$_id.medium",
			"campaign": "$_id.campaign",
			"count":    1,
		}}},
		{{Key: "$sort", Value: bson.M{"count": -1}}},
		{{Key: "$limit", Value: 50}},
	}

	cursor, err := m.database.Collection("sessions").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []UTMStats
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

// generateAPIKey generates a random API key
func generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "ak_" + hex.EncodeToString(bytes), nil
}

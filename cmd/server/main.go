package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/maestroh1git/e2e-analytics/internal/config"
	"github.com/maestroh1git/e2e-analytics/internal/handlers"
	"github.com/maestroh1git/e2e-analytics/internal/storage"
	"github.com/rs/cors"
	"github.com/rs/zerolog"
)

func main() {
	// Initialize logger
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()
	if os.Getenv("ENV") == "development" {
		logger = logger.Output(zerolog.ConsoleWriter{Out: os.Stdout})
	}

	// Load configuration
	cfg := config.Load()
	logger.Info().
		Str("port", cfg.Port).
		Str("env", cfg.Environment).
		Msg("Starting analytics server")

	// Connect to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := storage.NewMongoDB(ctx, cfg.MongoURI, cfg.Database)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to MongoDB")
	}
	defer db.Close(context.Background())

	logger.Info().Msg("Connected to MongoDB")

	// Initialize handlers
	ingestHandler := handlers.NewIngestHandler(db, logger)
	queryHandler := handlers.NewQueryHandler(db, logger)
	adminHandler := handlers.NewAdminHandler(db, logger, cfg.AdminAPIKey)

	// Setup router
	router := mux.NewRouter()

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"unhealthy","mongo":"error"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","mongo":"ok"}`))
	}).Methods("GET")

	// API v1 routes
	v1 := router.PathPrefix("/v1").Subrouter()

	// Ingest endpoints
	v1.HandleFunc("/track", ingestHandler.Track).Methods("POST")
	v1.HandleFunc("/track/batch", ingestHandler.BatchTrack).Methods("POST")
	v1.HandleFunc("/identify", ingestHandler.Identify).Methods("POST")
	v1.HandleFunc("/session/start", ingestHandler.SessionStart).Methods("POST")
	v1.HandleFunc("/session/end", ingestHandler.SessionEnd).Methods("POST")
	v1.HandleFunc("/session/heartbeat", ingestHandler.SessionHeartbeat).Methods("POST")

	// Query endpoints
	v1.HandleFunc("/query/events", queryHandler.GetEvents).Methods("GET")
	v1.HandleFunc("/query/sessions", queryHandler.GetSessions).Methods("GET")
	v1.HandleFunc("/query/sessions/{session_id}", queryHandler.GetSession).Methods("GET")
	v1.HandleFunc("/query/users/{user_id}", queryHandler.GetUser).Methods("GET")
	v1.HandleFunc("/query/metrics/events", queryHandler.GetEventCounts).Methods("GET")
	v1.HandleFunc("/query/metrics/daily", queryHandler.GetDailyStats).Methods("GET")
	v1.HandleFunc("/query/metrics/referrers", queryHandler.GetReferrerStats).Methods("GET")
	v1.HandleFunc("/query/metrics/utm", queryHandler.GetUTMStats).Methods("GET")

	// Admin endpoints
	v1.HandleFunc("/admin/projects", adminHandler.CreateProject).Methods("POST")
	v1.HandleFunc("/admin/projects", adminHandler.GetProject).Methods("GET")

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           86400,
	})

	// Create server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      c.Handler(router),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info().Str("addr", server.Addr).Msg("Server listening")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Server failed")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("Shutting down server...")

	// Graceful shutdown
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	logger.Info().Msg("Server exited")
}

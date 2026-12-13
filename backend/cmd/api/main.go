package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/pitercoding/mindk-ai/backend/internal/app"
	"github.com/pitercoding/mindk-ai/backend/internal/config"
	"github.com/pitercoding/mindk-ai/backend/internal/database"
	"github.com/pitercoding/mindk-ai/backend/internal/llm"
	"github.com/pitercoding/mindk-ai/backend/internal/middleware"
	"github.com/pitercoding/mindk-ai/backend/internal/migrations"
	"github.com/pitercoding/mindk-ai/backend/internal/routes"
	"github.com/rs/cors"
)

const (
	// Chat requests wait on a full LLM completion and document uploads can
	// carry up to 10 MiB, so timeouts are generous compared to a typical
	// JSON API, while still bounding how long a stalled connection can hold
	// a server resource open.
	readTimeout       = 30 * time.Second
	readHeaderTimeout = 10 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 120 * time.Second
)

// @title MindK AI API
// @version 1.0
// @description MindK AI API: notes, documents with text search, and AI chat that answers from that content (RAG).
// @description All endpoints require authentication except /health.
// @description Authenticated requests are rate limited per user: 10 per minute for POST /chat and 60 per minute for everything else.
//
// @BasePath /
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Clerk session token. Format: "Bearer <token>".
func main() {

	// slog.Default is set up first so every subsequent step - including
	// config loading - logs through the same structured JSON handler.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	// 1. Load environment configuration
	cfg := config.Load()

	// 2. Connect to the database
	err := database.Connect(cfg)
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		os.Exit(1)
	}
	slog.Info("database connected", "dialect", database.Dialect)

	// 3. Run database migrations
	err = migrations.Run(database.DB, database.Dialect)
	if err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")

	// 4. Build application dependencies
	llmClient := llm.NewOpenAIClient(cfg.OpenAIAPIKey)
	application := app.New(database.DB, cfg, llmClient)

	// 5. Register HTTP routes
	mux := http.NewServeMux()
	routes.RegisterRoutes(mux, application)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: []string{
			cfg.FrontendOrigin,
		},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
		},
		AllowedHeaders: []string{
			"Content-Type",
			"Authorization",
		},
	}).Handler(mux)

	handler := middleware.RequestLogger(middleware.SecurityHeaders(corsHandler))

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadTimeout:       readTimeout,
		ReadHeaderTimeout: readHeaderTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	slog.Info("server starting", "environment", cfg.Environment, "addr", server.Addr)

	// 6. Start HTTP server
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

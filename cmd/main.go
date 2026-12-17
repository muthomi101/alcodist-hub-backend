// @title RazorBlog API
// @version 1.0
// @description Production-grade blog backend API.
// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"razorblog-backend/api"
	"razorblog-backend/configs"
	"razorblog-backend/internal/database"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/swaggo/swag"
	scalar "github.com/watchakorn-18k/scalar-go"
	scalargin "github.com/watchakorn-18k/scalar-go/middleware/gin"
	_ "razorblog-backend/swagger"
)

func main() {
	// Load and validate configuration (fails fast if required env is missing).
	cfg := configs.LoadConfig()
	slog.Info("configuration loaded", "config", cfg.String())

	// Connect to MongoDB with production-grade connection pooling.
	client, err := database.Connect(cfg.MongoURI)
	if err != nil {
		slog.Error("failed to connect to MongoDB", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to MongoDB", "database", cfg.DBName)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			slog.Warn("error disconnecting MongoDB", "error", err)
		} else {
			slog.Info("MongoDB connection closed")
		}
	}()

	// Gin in release mode for production (less verbose error output).
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())

	// CORS: only allow explicitly configured origins. Never allow all origins
	// in production. ALLOWED_ORIGINS is a comma-separated list of origins.
	// gin-contrib/cors panics when no origins are configured
	// (Validate: "conflict settings: all origins disabled"), so only register
	// the middleware when origins are present. When empty, cross-origin
	// requests are denied by the browser (secure default) and same-origin
	// requests (e.g. /health from localhost) still work.
	if len(cfg.AllowedOrigins) > 0 {
		r.Use(cors.New(cors.Config{
			AllowOrigins:     cfg.AllowedOrigins,
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
			ExposeHeaders:    []string{"Content-Length"},
			AllowCredentials: true,
			MaxAge:           12 * time.Hour,
		}))
	}

	// Register API routes.
	api.RegisterRoutes(r, client, cfg)

	// OpenAPI spec (machine-readable) — served as raw JSON for clients/tooling.
	r.GET("/openapi.json", func(c *gin.Context) {
		doc, err := swag.ReadDoc()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "documentation unavailable"})
			return
		}

		// Inject security definitions for authenticated endpoints.
		var spec map[string]interface{}
		if err := json.Unmarshal([]byte(doc), &spec); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "documentation unavailable"})
			return
		}
		spec["securityDefinitions"] = map[string]interface{}{
			"ApiKeyAuth": map[string]interface{}{
				"type":        "apiKey",
				"name":        "Authorization",
				"in":          "header",
				"description": "Bearer JWT token. Format: Authorization: Bearer <token>",
			},
		}
		protected := []string{
			"/authors/{id}",
			"/blogs",
			"/blogs/{id}",
			"/blogs/{id}/like",
			"/blogs/{id}/unlike",
		}
		for _, p := range protected {
			if pathItem, ok := spec["paths"].(map[string]interface{})[p].(map[string]interface{}); ok {
				for method, op := range pathItem {
					if method == "parameters" {
						continue
					}
					if opMap, ok := op.(map[string]interface{}); ok {
						opMap["security"] = []map[string]interface{}{
							{"ApiKeyAuth": []interface{}{}},
						}
					}
				}
			}
		}
		out, err := json.Marshal(spec)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "documentation unavailable"})
			return
		}
		c.Data(http.StatusOK, "application/json", out)
	})

	// Scalar UI (human-facing interactive docs) — points at /openapi.json.
	r.GET("/docs", scalargin.Handler(&scalar.Options{
		SpecURL: "/openapi.json",
		CustomOptions: scalar.CustomOptions{
			PageTitle: "RazorBlog API Documentation",
		},
	}))

	// HTTP server with production timeouts.
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		ReadHeaderTimeout: cfg.HeaderTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	// Start server in a goroutine so we can wait for shutdown signals.
	go func() {
		slog.Info("starting HTTP server", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt or termination signal, then shut down gracefully.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutdown signal received, stopping HTTP server")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("HTTP server shutdown failed", "error", err)
		os.Exit(1)
	}
	slog.Info("HTTP server stopped gracefully")
}

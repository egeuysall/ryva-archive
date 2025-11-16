// Package main is the entry point for the API server.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/egeuysall/ryva/internal/modules/waitlist"
	"github.com/egeuysall/ryva/internal/router"
	"github.com/egeuysall/ryva/internal/shared/database"
	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/egeuysall/ryva/internal/shared/middleware"
	"github.com/getsentry/sentry-go"
	"github.com/joho/godotenv"
)

const (
	envDevelopment = "development"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	ctx := context.Background()

	// Initialize Sentry
	sentryDSN := os.Getenv("SENTRY_DSN")
	sentryInitialized := false
	if sentryDSN != "" {
		err := sentry.Init(sentry.ClientOptions{
			Dsn:              sentryDSN,
			Environment:      getEnvironment(),
			TracesSampleRate: 1.0,
		})
		if err != nil {
			log.Printf("Sentry initialization failed: %v\n", err)
		} else {
			log.Println("Sentry initialized successfully")
			sentryInitialized = true
			defer sentry.Flush(2 * time.Second)
		}
	}

	// Initialize database connection pool
	dbPool, err := database.NewPool(ctx, database.Config{})
	if err != nil {
		// Flush Sentry before exiting
		if sentryInitialized {
			sentry.Flush(2 * time.Second)
		}
		log.Fatalf("Failed to connect to database: %v", err) //nolint:gocritic
	}
	defer dbPool.Close()
	log.Println("Database connection pool established")

	// Initialize email client
	emailClient := email.NewClient(email.Config{
		APIKey:     os.Getenv("RESEND_API_KEY"),
		AudienceID: os.Getenv("RESEND_AUDIENCE_ID"),
	})
	log.Println("Email client initialized")

	// Initialize waitlist module
	waitlistRepo := waitlist.NewRepository(dbPool)
	waitlistService := waitlist.NewService(waitlistRepo, emailClient)
	waitlistHandler := waitlist.NewHandler(waitlistService)
	log.Println("Waitlist module initialized")

	// Create router with all handlers
	r := router.New(
		middleware.Config{
			AllowedOrigins: getAllowedOrigins(),
			IsDevelopment:  getEnvironment() == envDevelopment,
		},
		router.Handlers{
			Waitlist: waitlistHandler,
		},
	)

	// Create server
	port := getPort()
	server := &http.Server{
		Addr:           port,
		Handler:        r,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with 5 second timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}

func getEnvironment() string {
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = envDevelopment
	}
	return env
}

func getAllowedOrigins() []string {
	origins := os.Getenv("ALLOWED_ORIGINS")

	// If no origins specified, use defaults based on environment
	if origins == "" {
		env := getEnvironment()
		if env == envDevelopment {
			return []string{
				"http://localhost:3000",
				"http://localhost:3001",
			}
		}
		// Production defaults - should be overridden via env var
		return []string{}
	}

	// Split by comma and trim whitespace for multiple origins
	originList := strings.Split(origins, ",")
	for i, origin := range originList {
		originList[i] = strings.TrimSpace(origin)
	}

	return originList
}

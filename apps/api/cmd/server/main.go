// Package main is the entry point for the API server.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	dbauth "github.com/egeuysall/ryva/internal/db/auth"
	dbbilling "github.com/egeuysall/ryva/internal/db/billing"
	"github.com/egeuysall/ryva/internal/db/organizations"
	"github.com/egeuysall/ryva/internal/modules/auth"
	"github.com/egeuysall/ryva/internal/modules/billing"
	organizationsModule "github.com/egeuysall/ryva/internal/modules/organizations"
	"github.com/egeuysall/ryva/internal/modules/waitlist"
	"github.com/egeuysall/ryva/internal/router"
	"github.com/egeuysall/ryva/internal/shared/database"
	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/egeuysall/ryva/internal/shared/middleware"
	sharedstripe "github.com/egeuysall/ryva/internal/shared/stripe"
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
	dbPool, err := database.NewPool(ctx, database.Config{
		IsDevelopment: getEnvironment() == envDevelopment,
	})
	if err != nil {
		// Flush Sentry before exiting
		if sentryInitialized {
			sentry.Flush(2 * time.Second)
		}
		log.Fatalf("Failed to connect to database: %v", err) //nolint:gocritic
	}
	defer dbPool.Close()
	if getEnvironment() == envDevelopment {
		log.Println("Database connection pool established (prepared statements disabled for development)")
	} else {
		log.Println("Database connection pool established")
	}

	// Initialize email client
	emailClient := email.NewClient(email.Config{
		APIKey:     os.Getenv("RESEND_API_KEY"),
		AudienceID: os.Getenv("RESEND_AUDIENCE_ID"),
		FromEmail:  os.Getenv("RESEND_FROM_EMAIL"),
		FromName:   os.Getenv("RESEND_FROM_NAME"),
	})
	notificationService := email.NewNotificationService(emailClient)

	// Initialize template renderer
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "https://ryva.dev"
	}
	templateRenderer, err := email.NewTemplateRenderer(baseURL)
	if err != nil {
		log.Fatalf("Failed to initialize template renderer: %v", err)
	}
	log.Println("Email client, notification service, and template renderer initialized")

	// Initialize waitlist module
	waitlistRepo := waitlist.NewRepository(dbPool)
	waitlistService := waitlist.NewService(waitlistRepo, emailClient)
	waitlistHandler := waitlist.NewHandler(waitlistService)
	log.Println("Waitlist module initialized")

	// Initialize auth module
	authRepo := auth.NewRepository(dbPool)
	authService := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authService)
	log.Println("Auth module initialized")

	// Initialize organizations module
	orgQueries := organizations.New(dbPool)
	orgRepo := organizationsModule.NewRepository(orgQueries)
	authQueries := dbauth.New(dbPool)
	orgService := organizationsModule.NewService(orgRepo, authQueries, notificationService, templateRenderer)
	orgHandler := organizationsModule.NewHandler(orgService)
	log.Println("Organizations module initialized")

	// Initialize billing module
	billingQueries := dbbilling.New(dbPool)
	billingRepo := billing.NewRepository(billingQueries)

	stripeClient := sharedstripe.NewClient(&sharedstripe.Config{
		SecretKey:       os.Getenv("STRIPE_SECRET_KEY"),
		WebhookSecret:   os.Getenv("STRIPE_WEBHOOK_SECRET"),
		PersonalPriceID: os.Getenv("STRIPE_PERSONAL_PRICE_ID"),
		TeamPriceID:     os.Getenv("STRIPE_TEAM_PRICE_ID"),
	})

	billingService := billing.NewService(billingRepo, orgRepo, orgQueries, stripeClient, dbPool, notificationService, authQueries, templateRenderer)
	billingHandler := billing.NewHandler(billingService, os.Getenv("STRIPE_WEBHOOK_SECRET"))
	log.Println("Billing module initialized")

	// Validate auth configuration
	authConfig := middleware.AuthConfig{
		JWTSecret:   os.Getenv("JWT_SECRET"),
		SupabaseURL: os.Getenv("SUPABASE_URL"),
		RequireAuth: true,
	}
	if err := authConfig.Validate(); err != nil {
		log.Fatalf("Invalid auth configuration: %v", err)
	}
	log.Println("Auth configuration validated")

	// Create router with all handlers
	r := router.New(
		middleware.Config{
			IsDevelopment: getEnvironment() == envDevelopment,
		},
		router.AuthMiddleware{
			JWTSecret:   authConfig.JWTSecret,
			SupabaseURL: authConfig.SupabaseURL,
		},
		router.Handlers{
			Waitlist:      waitlistHandler,
			Auth:          authHandler,
			Organizations: orgHandler,
			Billing:       billingHandler,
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
		logger.Info(ctx, "Server starting", map[string]any{
			"port":        port,
			"environment": getEnvironment(),
		})
		log.Printf("Server starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info(ctx, "Shutdown signal received", nil)
	log.Println("Shutting down server...")

	// Graceful shutdown with 5 second timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error(ctx, "Server forced to shutdown", err, nil)
		log.Printf("Server forced to shutdown: %v", err)
	}

	logger.Info(ctx, "Server exited gracefully", nil)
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

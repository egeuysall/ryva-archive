// Package main provides database seeding utilities for Ryva.
package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	ctx := context.Background()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}

	if err := seedReservedSubdomains(ctx, pool); err != nil {
		log.Printf("Failed to seed reserved subdomains: %v", err)
		pool.Close()
		os.Exit(1)
	}

	log.Println("Database seeded successfully!")
	pool.Close()
}

func seedReservedSubdomains(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("Seeding reserved subdomains...")

	subdomains := []struct {
		subdomain string
		reason    string
	}{
		{"api", "API endpoint"},
		{"www", "Main website"},
		{"app", "Application"},
		{"admin", "Administration"},
		{"dashboard", "Dashboard"},
		{"auth", "Authentication"},
		{"login", "Login"},
		{"signup", "Sign up"},
		{"mail", "Email service"},
		{"email", "Email service"},
		{"smtp", "SMTP server"},
		{"imap", "IMAP server"},
		{"pop", "POP server"},
		{"ftp", "FTP server"},
		{"sftp", "SFTP server"},
		{"ssh", "SSH server"},
		{"billing", "Billing system"},
		{"payments", "Payment system"},
		{"checkout", "Checkout"},
		{"docs", "Documentation"},
		{"documentation", "Documentation"},
		{"help", "Help center"},
		{"support", "Support portal"},
		{"status", "Status page"},
		{"blog", "Blog"},
		{"news", "News"},
		{"cdn", "Content delivery"},
		{"static", "Static files"},
		{"assets", "Asset files"},
		{"media", "Media files"},
		{"images", "Images"},
		{"files", "File storage"},
		{"uploads", "Upload storage"},
		{"download", "Downloads"},
		{"downloads", "Downloads"},
		{"dev", "Development"},
		{"development", "Development"},
		{"staging", "Staging environment"},
		{"stage", "Staging environment"},
		{"prod", "Production"},
		{"production", "Production"},
		{"test", "Testing"},
		{"testing", "Testing"},
		{"demo", "Demo environment"},
		{"sandbox", "Sandbox environment"},
		{"preview", "Preview environment"},
		{"feedback", "Feedback"},
		{"analytics", "Analytics"},
		{"metrics", "Metrics"},
		{"monitoring", "Monitoring"},
		{"logs", "Logs"},
		{"sentry", "Error tracking"},
		{"errors", "Error tracking"},
		{"gitlab", "GitLab"},
		{"github", "GitHub"},
		{"bitbucket", "Bitbucket"},
		{"git", "Git"},
		{"docker", "Docker"},
		{"kubernetes", "Kubernetes"},
		{"k8s", "Kubernetes"},
		{"jenkins", "Jenkins"},
		{"ci", "Continuous integration"},
		{"cd", "Continuous deployment"},
		{"deploy", "Deployment"},
		{"deployment", "Deployment"},
		{"registry", "Container registry"},
		{"webhooks", "Webhooks"},
		{"webhook", "Webhooks"},
		{"ws", "WebSocket"},
		{"websocket", "WebSocket"},
		{"socket", "WebSocket"},
		{"realtime", "Real-time"},
		{"graphql", "GraphQL"},
		{"rest", "REST API"},
		{"grpc", "gRPC"},
		{"rpc", "RPC"},
		{"health", "Health check"},
		{"healthcheck", "Health check"},
		{"ping", "Ping endpoint"},
		{"internal", "Internal"},
		{"private", "Private"},
		{"public", "Public"},
		{"secure", "Secure"},
		{"ssl", "SSL"},
		{"tls", "TLS"},
		{"vpn", "VPN"},
		{"proxy", "Proxy"},
		{"gateway", "Gateway"},
		{"load-balancer", "Load balancer"},
		{"cache", "Cache"},
		{"redis", "Redis"},
		{"postgres", "PostgreSQL"},
		{"postgresql", "PostgreSQL"},
		{"mysql", "MySQL"},
		{"mongo", "MongoDB"},
		{"mongodb", "MongoDB"},
		{"database", "Database"},
		{"db", "Database"},
		{"storage", "Storage"},
		{"s3", "S3 storage"},
		{"backup", "Backup"},
		{"backups", "Backups"},
		{"archive", "Archive"},
		{"archives", "Archives"},
	}

	batch := &pgx.Batch{}
	for _, s := range subdomains {
		batch.Queue(
			"INSERT INTO public.reserved_subdomains (subdomain, reason) VALUES ($1, $2) ON CONFLICT (subdomain) DO NOTHING",
			s.subdomain,
			s.reason,
		)
	}

	results := pool.SendBatch(ctx, batch)
	defer func() {
		if err := results.Close(); err != nil {
			log.Printf("Warning: failed to close batch results: %v", err)
		}
	}()

	var inserted int64
	for i := 0; i < len(subdomains); i++ {
		ct, err := results.Exec()
		if err != nil {
			return err
		}
		inserted += ct.RowsAffected()
	}

	log.Printf("Inserted %d new reserved subdomains (total: %d)", inserted, len(subdomains))
	return nil
}

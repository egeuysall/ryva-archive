package waitlist

import (
	"context"
	"log"
	"strings"

	"github.com/egeuysall/ryva/internal/shared/email"
	apperrors "github.com/egeuysall/ryva/internal/shared/errors"
)

// Service handles waitlist business logic
type Service struct {
	repo        *Repository
	emailClient *email.Client
}

// NewService creates a new waitlist service
func NewService(repo *Repository, emailClient *email.Client) *Service {
	return &Service{
		repo:        repo,
		emailClient: emailClient,
	}
}

// Join adds a new user to the waitlist and Resend audience
func (s *Service) Join(ctx context.Context, req JoinWaitlistRequest) (*Data, error) {
	// Validate email
	if req.Email == "" || !isValidEmail(req.Email) {
		return nil, apperrors.InvalidEmail(req.Email)
	}

	// Normalize email
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Check if email already exists
	existing, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil && !apperrors.IsAppError(err) {
		return nil, apperrors.DatabaseError("failed to check existing entry").WithInternal(err)
	}
	if existing != nil {
		return nil, apperrors.AlreadyExists("Email already registered in waitlist")
	}

	// Prepare name
	var name *string
	if req.Name != "" {
		name = &req.Name
	}

	// Create waitlist entry in database
	entry, err := s.repo.Create(ctx, req.Email, name)
	if err != nil {
		// Repository already returns AppErrors, just pass them through
		return nil, err
	}

	// Get position in queue
	position, err := s.repo.Count(ctx)
	if err != nil {
		log.Printf("failed to get position: %v", err)
		position = 0
	}

	// Add to Resend audience - non-blocking
	go func() {
		nameStr := ""
		if entry.Name != nil {
			nameStr = *entry.Name
		}

		if err := s.emailClient.AddToAudience(context.Background(), entry.Email, nameStr); err != nil {
			log.Printf("failed to add to Resend audience: %v", err)
		}
	}()

	return &Data{
		Message:  "Successfully joined the waitlist!",
		Position: position,
	}, nil
}

// isValidEmail performs basic email validation
func isValidEmail(emailAddr string) bool {
	emailAddr = strings.TrimSpace(emailAddr)
	if emailAddr == "" {
		return false
	}

	// Basic validation
	parts := strings.Split(emailAddr, "@")
	if len(parts) != 2 {
		return false
	}

	localPart := parts[0]
	domain := parts[1]

	if localPart == "" || domain == "" {
		return false
	}

	if !strings.Contains(domain, ".") {
		return false
	}

	return true
}

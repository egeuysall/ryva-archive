package waitlist

import (
	"context"

	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/egeuysall/ryva/internal/shared/errors"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/egeuysall/ryva/internal/shared/validator"
)

// RepositoryInterface defines the interface for waitlist repository operations
type RepositoryInterface interface {
	Create(ctx context.Context, email string, name *string) (*Entry, error)
	GetByEmail(ctx context.Context, email string) (*Entry, error)
	Count(ctx context.Context) (int64, error)
}

// Service handles waitlist business logic
type Service struct {
	repo        RepositoryInterface
	emailClient *email.Client
}

// NewService creates a new waitlist service
func NewService(repo RepositoryInterface, emailClient *email.Client) *Service {
	return &Service{
		repo:        repo,
		emailClient: emailClient,
	}
}

// Join adds a new user to the waitlist and Resend audience
func (s *Service) Join(ctx context.Context, req JoinWaitlistRequest) (*Data, error) {
	// Validate and normalize email
	normalizedEmail, err := validator.Email(req.Email)
	if err != nil {
		return nil, err
	}
	req.Email = normalizedEmail

	// Check if email already exists
	existing, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		// If it's not a NotFound error, return the error
		if appErr, ok := errors.AsAppError(err); !ok || appErr.Code != errors.CodeNotFound {
			return nil, err
		}
		// NotFound is expected - email doesn't exist, continue
	} else if existing != nil {
		return nil, errors.AlreadyExists("Email already registered in waitlist")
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
		logger.Warn(ctx, "Failed to get waitlist position", map[string]interface{}{
			"email": entry.Email,
			"error": err.Error(),
		})
		position = 0
	}

	// Add to Resend audience - non-blocking
	go func() {
		nameStr := ""
		if entry.Name != nil {
			nameStr = *entry.Name
		}

		if err := s.emailClient.AddToAudience(context.Background(), entry.Email, nameStr); err != nil {
			logger.Error(context.Background(), "Failed to add to Resend audience", err, map[string]interface{}{
				"email": entry.Email,
			})
		}
	}()

	return &Data{
		Message:  "Successfully joined the waitlist!",
		Position: position,
	}, nil
}

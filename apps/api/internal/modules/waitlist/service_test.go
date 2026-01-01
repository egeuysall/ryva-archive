package waitlist

import (
	"context"
	"testing"

	"github.com/egeuysall/ryva/internal/shared/apperrors"
	"github.com/egeuysall/ryva/internal/shared/email"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository is a mock implementation of the Repository interface
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Create(ctx context.Context, emailAddr string, name *string) (*Entry, error) {
	args := m.Called(ctx, emailAddr, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Entry), args.Error(1)
}

func (m *MockRepository) GetByEmail(ctx context.Context, emailAddr string) (*Entry, error) {
	args := m.Called(ctx, emailAddr)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Entry), args.Error(1)
}

func (m *MockRepository) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func TestService_Join_Success(t *testing.T) {
	ctx := context.Background()
	repo := new(MockRepository)
	emailClient := &email.Client{} // Real client, but AddToAudience is called in goroutine

	service := NewService(repo, emailClient)

	emailAddr := "test@example.com"
	name := "Test User"

	// Mock GetByEmail to return not found
	repo.On("GetByEmail", ctx, emailAddr).Return(nil, apperrors.NotFound("not found"))

	// Mock Create to return a new entry
	entry := &Entry{
		ID:    uuid.New(),
		Email: emailAddr,
		Name:  &name,
	}
	repo.On("Create", ctx, emailAddr, &name).Return(entry, nil)

	// Mock Count to return position
	repo.On("Count", ctx).Return(int64(42), nil)

	req := JoinWaitlistRequest{
		Email: emailAddr,
		Name:  name,
	}

	result, err := service.Join(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Successfully joined the waitlist!", result.Message)
	assert.Equal(t, int64(42), result.Position)

	repo.AssertExpectations(t)
}

func TestService_Join_SuccessWithoutName(t *testing.T) {
	ctx := context.Background()
	repo := new(MockRepository)
	emailClient := &email.Client{}

	service := NewService(repo, emailClient)

	emailAddr := "test@example.com"

	// Mock GetByEmail to return not found
	repo.On("GetByEmail", ctx, emailAddr).Return(nil, apperrors.NotFound("not found"))

	// Mock Create with nil name
	entry := &Entry{
		ID:    uuid.New(),
		Email: emailAddr,
		Name:  nil,
	}
	var nilName *string
	repo.On("Create", ctx, emailAddr, nilName).Return(entry, nil)

	// Mock Count
	repo.On("Count", ctx).Return(int64(1), nil)

	req := JoinWaitlistRequest{
		Email: emailAddr,
		Name:  "",
	}

	result, err := service.Join(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(1), result.Position)

	repo.AssertExpectations(t)
}

func TestService_Join_InvalidEmail(t *testing.T) {
	ctx := context.Background()
	repo := new(MockRepository)
	emailClient := &email.Client{}

	service := NewService(repo, emailClient)

	req := JoinWaitlistRequest{
		Email: "invalid-email",
		Name:  "Test",
	}

	result, err := service.Join(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)

	// Verify no repository calls were made
	repo.AssertNotCalled(t, "GetByEmail")
	repo.AssertNotCalled(t, "Create")
}

func TestService_Join_EmailAlreadyExists(t *testing.T) {
	ctx := context.Background()
	repo := new(MockRepository)
	emailClient := &email.Client{}

	service := NewService(repo, emailClient)

	emailAddr := "existing@example.com"
	name := "Test User"

	// Mock GetByEmail to return existing entry
	existingEntry := &Entry{
		ID:    uuid.New(),
		Email: emailAddr,
		Name:  &name,
	}
	repo.On("GetByEmail", ctx, emailAddr).Return(existingEntry, nil)

	req := JoinWaitlistRequest{
		Email: emailAddr,
		Name:  name,
	}

	result, err := service.Join(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)

	appErr, ok := apperrors.AsAppError(err)
	assert.True(t, ok)
	assert.Equal(t, apperrors.CodeAlreadyExists, appErr.Code)
	assert.Contains(t, appErr.Message, "already registered")

	repo.AssertExpectations(t)
	repo.AssertNotCalled(t, "Create")
}

func TestService_Join_GetByEmailError(t *testing.T) {
	ctx := context.Background()
	repo := new(MockRepository)
	emailClient := &email.Client{}

	service := NewService(repo, emailClient)

	emailAddr := "test@example.com"

	// Mock GetByEmail to return a database error
	repo.On("GetByEmail", ctx, emailAddr).Return(nil, apperrors.Internal("database error"))

	req := JoinWaitlistRequest{
		Email: emailAddr,
		Name:  "Test",
	}

	result, err := service.Join(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)

	repo.AssertExpectations(t)
	repo.AssertNotCalled(t, "Create")
}

func TestService_Join_CreateError(t *testing.T) {
	ctx := context.Background()
	repo := new(MockRepository)
	emailClient := &email.Client{}

	service := NewService(repo, emailClient)

	emailAddr := "test@example.com"
	name := "Test User"

	// Mock GetByEmail to return not found
	repo.On("GetByEmail", ctx, emailAddr).Return(nil, apperrors.NotFound("not found"))

	// Mock Create to return an error
	repo.On("Create", ctx, emailAddr, &name).Return(nil, apperrors.Internal("database error"))

	req := JoinWaitlistRequest{
		Email: emailAddr,
		Name:  name,
	}

	result, err := service.Join(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, result)

	repo.AssertExpectations(t)
}

func TestService_Join_CountError(t *testing.T) {
	ctx := context.Background()
	repo := new(MockRepository)
	emailClient := &email.Client{}

	service := NewService(repo, emailClient)

	emailAddr := "test@example.com"
	name := "Test User"

	// Mock GetByEmail to return not found
	repo.On("GetByEmail", ctx, emailAddr).Return(nil, apperrors.NotFound("not found"))

	// Mock Create to succeed
	entry := &Entry{
		ID:    uuid.New(),
		Email: emailAddr,
		Name:  &name,
	}
	repo.On("Create", ctx, emailAddr, &name).Return(entry, nil)

	// Mock Count to return an error
	repo.On("Count", ctx).Return(int64(0), apperrors.Internal("count failed"))

	req := JoinWaitlistRequest{
		Email: emailAddr,
		Name:  name,
	}

	result, err := service.Join(ctx, req)

	// Service should still succeed even if count fails
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(0), result.Position) // Falls back to 0

	repo.AssertExpectations(t)
}

func TestService_Join_EmailNormalization(t *testing.T) {
	ctx := context.Background()
	repo := new(MockRepository)
	emailClient := &email.Client{}

	service := NewService(repo, emailClient)

	inputEmail := "  Test@EXAMPLE.com  "
	normalizedEmail := "test@example.com"
	name := "Test User"

	// Mock expects normalized email
	repo.On("GetByEmail", ctx, normalizedEmail).Return(nil, apperrors.NotFound("not found"))

	entry := &Entry{
		ID:    uuid.New(),
		Email: normalizedEmail,
		Name:  &name,
	}
	repo.On("Create", ctx, normalizedEmail, &name).Return(entry, nil)
	repo.On("Count", ctx).Return(int64(1), nil)

	req := JoinWaitlistRequest{
		Email: inputEmail,
		Name:  name,
	}

	result, err := service.Join(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)

	repo.AssertExpectations(t)
}

func TestNewService_NotNil(t *testing.T) {
	repo := new(MockRepository)
	emailClient := &email.Client{}

	service := NewService(repo, emailClient)

	assert.NotNil(t, service)
	assert.NotNil(t, service.repo)
	assert.NotNil(t, service.emailClient)
}

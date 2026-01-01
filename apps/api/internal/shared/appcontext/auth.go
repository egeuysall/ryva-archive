// Package appcontext provides context utilities for extracting authenticated user information.
package appcontext

import (
	"context"

	"github.com/egeuysall/ryva/internal/shared/apperrors"
	"github.com/egeuysall/ryva/internal/shared/middleware"
	"github.com/google/uuid"
)

// GetUserID extracts and parses the user ID from context as a UUID.
// Returns an error if the user ID is not found or cannot be parsed as a valid UUID.
func GetUserID(ctx context.Context) (uuid.UUID, error) {
	userIDStr, ok := middleware.GetUserIDFromContext(ctx)
	if !ok || userIDStr == "" {
		return uuid.Nil, apperrors.Unauthorized("user ID not found in context")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, apperrors.Unauthorized("invalid user ID format")
	}

	return userID, nil
}

// GetUserEmail extracts the user email from context.
// Returns an error if the email is not found in context.
func GetUserEmail(ctx context.Context) (string, error) {
	email, ok := middleware.GetUserEmailFromContext(ctx)
	if !ok || email == "" {
		return "", apperrors.Unauthorized("user email not found in context")
	}

	return email, nil
}

// MustGetUserID extracts the user ID from context and panics if not found.
// This should only be used in handlers protected by auth middleware where
// the user ID is guaranteed to exist.
func MustGetUserID(ctx context.Context) uuid.UUID {
	userID, err := GetUserID(ctx)
	if err != nil {
		panic("user ID not found in authenticated context")
	}
	return userID
}

// MustGetUserEmail extracts the user email from context and panics if not found.
// This should only be used in handlers protected by auth middleware where
// the email is guaranteed to exist.
func MustGetUserEmail(ctx context.Context) string {
	email, err := GetUserEmail(ctx)
	if err != nil {
		panic("user email not found in authenticated context")
	}
	return email
}

// Package middleware provides HTTP middleware components and configuration.
package middleware

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/egeuysall/ryva/internal/shared/errors"
	httputil "github.com/egeuysall/ryva/internal/shared/http"
	"github.com/egeuysall/ryva/internal/shared/logger"
	"github.com/golang-jwt/jwt/v5"
)

const (
	// jwksCacheDuration is how long to cache JWKS data
	jwksCacheDuration = 1 * time.Hour
	// httpClientTimeout is the timeout for HTTP requests to fetch JWKS
	httpClientTimeout = 10 * time.Second
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const (
	// UserIDKey is the context key for storing user ID
	UserIDKey contextKey = "user_id"
	// UserEmailKey is the context key for storing user email
	UserEmailKey contextKey = "user_email"
)

// SupabaseJWKS represents the JSON Web Key Set from Supabase
type SupabaseJWKS struct {
	Keys []SupabaseJWK `json:"keys"`
}

// SupabaseJWK represents a single JSON Web Key
type SupabaseJWK struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// SupabaseClaims represents the claims in a Supabase JWT
type SupabaseClaims struct {
	Sub   string                 `json:"sub"`
	Email string                 `json:"email"`
	Role  string                 `json:"role"`
	Aud   string                 `json:"aud"`
	Exp   int64                  `json:"exp"`
	Iat   int64                  `json:"iat"`
	Iss   string                 `json:"iss"`
	Data  map[string]interface{} `json:"app_metadata,omitempty"`
	jwt.RegisteredClaims
}

// AuthConfig holds configuration for JWT authentication
type AuthConfig struct {
	JWTSecret   string
	SupabaseURL string
	RequireAuth bool
	AllowAnon   bool
}

// Validate validates the AuthConfig
func (c AuthConfig) Validate() error {
	if c.JWTSecret == "" && c.SupabaseURL == "" {
		return fmt.Errorf("either JWT_SECRET or SUPABASE_URL must be provided")
	}
	if c.SupabaseURL != "" && !strings.HasPrefix(c.SupabaseURL, "http") {
		return fmt.Errorf("SUPABASE_URL must be a valid HTTP(S) URL")
	}
	return nil
}

var (
	publicKeyCache sync.Map
	jwksCache      *SupabaseJWKS
	jwksCacheMu    sync.RWMutex
	jwksCacheTime  time.Time
)

// RequireAuth is a middleware that validates JWT tokens and extracts user information
func RequireAuth(config AuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Extract token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				logger.Warn(ctx, "Missing authorization header", map[string]interface{}{
					"path":   r.URL.Path,
					"method": r.Method,
				})
				httputil.RespondWithError(w, r, errors.Unauthorized("authentication required"))
				return
			}

			// Parse Bearer token
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				logger.Warn(ctx, "Invalid authorization header format", map[string]interface{}{
					"path":   r.URL.Path,
					"method": r.Method,
				})
				httputil.RespondWithError(w, r, errors.Unauthorized("invalid authorization header format"))
				return
			}

			tokenString := parts[1]

			// Validate token and extract claims
			claims, err := validateSupabaseToken(tokenString, config)
			if err != nil {
				logger.Warn(ctx, "Token validation failed", map[string]interface{}{
					"error":  err.Error(),
					"path":   r.URL.Path,
					"method": r.Method,
				})
				httputil.RespondWithError(w, r, errors.Unauthorized("invalid or expired token"))
				return
			}

			// Add user information to context
			ctx = context.WithValue(ctx, UserIDKey, claims.Sub)
			ctx = context.WithValue(ctx, UserEmailKey, claims.Email)

			logger.Info(ctx, "User authenticated successfully", map[string]interface{}{
				"user_id": claims.Sub,
				"email":   claims.Email,
				"path":    r.URL.Path,
				"method":  r.Method,
			})

			// Continue with the request
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth is a middleware that extracts user info if present but doesn't require it
func OptionalAuth(config AuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				// No auth header, continue without user context
				next.ServeHTTP(w, r)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				// Invalid format, continue without user context
				next.ServeHTTP(w, r)
				return
			}

			tokenString := parts[1]
			claims, err := validateSupabaseToken(tokenString, config)
			if err != nil {
				// Invalid token, continue without user context
				next.ServeHTTP(w, r)
				return
			}

			// Add user information to context
			ctx = context.WithValue(ctx, UserIDKey, claims.Sub)
			ctx = context.WithValue(ctx, UserEmailKey, claims.Email)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// validateSupabaseToken validates a Supabase JWT token
func validateSupabaseToken(tokenString string, config AuthConfig) (*SupabaseClaims, error) {
	// Parse token
	token, err := jwt.ParseWithClaims(tokenString, &SupabaseClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			if _, rsaOk := token.Method.(*jwt.SigningMethodRSA); !rsaOk {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
		}

		// Try HMAC first (for local development with JWT_SECRET)
		if config.JWTSecret != "" {
			return []byte(config.JWTSecret), nil
		}

		// For production, get public key from JWKS
		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("missing kid in token header")
		}

		return getPublicKey(kid, config.SupabaseURL)
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	// Extract claims
	claims, ok := token.Claims.(*SupabaseClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Validate expiration
	if claims.Exp < time.Now().Unix() {
		return nil, fmt.Errorf("token expired")
	}

	return claims, nil
}

// getPublicKey retrieves the public key for a given kid from Supabase JWKS
func getPublicKey(kid, supabaseURL string) (*rsa.PublicKey, error) {
	// Check cache first
	if key, ok := publicKeyCache.Load(kid); ok {
		pubKey, ok := key.(*rsa.PublicKey)
		if !ok {
			return nil, errors.Internal("cached key type assertion failed")
		}
		return pubKey, nil
	}

	// Fetch JWKS
	jwks, err := fetchJWKS(supabaseURL)
	if err != nil {
		return nil, err
	}

	// Find the key
	for i := range jwks.Keys {
		if jwks.Keys[i].Kid == kid {
			publicKey, err := jwkToPublicKey(&jwks.Keys[i])
			if err != nil {
				return nil, err
			}
			// Cache the key
			publicKeyCache.Store(kid, publicKey)
			return publicKey, nil
		}
	}

	return nil, fmt.Errorf("key not found in JWKS")
}

// fetchJWKS fetches the JWKS from Supabase (with caching)
func fetchJWKS(supabaseURL string) (*SupabaseJWKS, error) {
	jwksCacheMu.RLock()
	if jwksCache != nil && time.Since(jwksCacheTime) < jwksCacheDuration {
		defer jwksCacheMu.RUnlock()
		return jwksCache, nil
	}
	jwksCacheMu.RUnlock()

	jwksCacheMu.Lock()
	defer jwksCacheMu.Unlock()

	// Double-check after acquiring write lock
	if jwksCache != nil && time.Since(jwksCacheTime) < jwksCacheDuration {
		return jwksCache, nil
	}

	// Fetch JWKS with timeout
	url := fmt.Sprintf("%s/auth/v1/.well-known/jwks.json", strings.TrimSuffix(supabaseURL, "/"))

	client := &http.Client{
		Timeout: httpClientTimeout,
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, errors.Internal("failed to create JWKS request").WithInternal(err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.Internal("failed to fetch JWKS").WithInternal(err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Printf("failed to close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch JWKS: status %d", resp.StatusCode)
	}

	var jwks SupabaseJWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, fmt.Errorf("failed to decode JWKS: %w", err)
	}

	jwksCache = &jwks
	jwksCacheTime = time.Now()

	return &jwks, nil
}

// jwkToPublicKey converts a JWK to an RSA public key
func jwkToPublicKey(jwk *SupabaseJWK) (*rsa.PublicKey, error) {
	// Decode N (modulus)
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("failed to decode N: %w", err)
	}

	// Decode E (exponent)
	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("failed to decode E: %w", err)
	}

	// Convert to big.Int
	n := new(big.Int).SetBytes(nBytes)
	e := new(big.Int).SetBytes(eBytes)

	// Create public key
	publicKey := &rsa.PublicKey{
		N: n,
		E: int(e.Int64()),
	}

	return publicKey, nil
}

// GetUserIDFromContext extracts the user ID from the request context
func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}

// GetUserEmailFromContext extracts the user email from the request context
func GetUserEmailFromContext(ctx context.Context) (string, bool) {
	email, ok := ctx.Value(UserEmailKey).(string)
	return email, ok
}

package waitlist

import (
	"encoding/json"
	"net/http"

	"github.com/egeuysall/ryva/internal/shared/errors"
	httputil "github.com/egeuysall/ryva/internal/shared/http"
	"github.com/egeuysall/ryva/internal/shared/logger"
)

// Handler handles HTTP requests for waitlist
type Handler struct {
	service *Service
}

// NewHandler creates a new waitlist handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Join handles POST /api/v1/waitlist
func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req JoinWaitlistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Warn(ctx, "Invalid request body", map[string]interface{}{
			"error": err.Error(),
		})
		httputil.BadRequest(w, r, "Invalid request body")
		return
	}

	logger.Info(ctx, "Waitlist join request", map[string]interface{}{
		"email": req.Email,
	})

	resp, err := h.service.Join(ctx, req)
	if err != nil {
		// Log the error with appropriate level
		if appErr, ok := errors.AsAppError(err); ok {
			if appErr.StatusCode >= 500 {
				logger.Error(ctx, "Server error in waitlist handler", err, map[string]interface{}{
					"email": req.Email,
				})
			} else {
				logger.Warn(ctx, "Client error in waitlist handler", map[string]interface{}{
					"email": req.Email,
					"error": appErr.Message,
				})
			}
		} else {
			logger.Error(ctx, "Unexpected error in waitlist handler", err, map[string]interface{}{
				"email": req.Email,
			})
		}

		// Use the new error response handler
		httputil.RespondWithError(w, r, err)
		return
	}

	logger.Info(ctx, "User successfully joined waitlist", map[string]interface{}{
		"email":    req.Email,
		"position": resp.Position,
	})

	httputil.Created(w, r, resp)
}

// Package waitlist provides data transfer objects for the waitlist module
package waitlist

// JoinWaitlistRequest represents the request to join the waitlist
type JoinWaitlistRequest struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name,omitempty"`
}

// Data represents the data returned after joining the waitlist
type Data struct {
	Message  string `json:"message"`
	Position int64  `json:"position,omitempty"`
}

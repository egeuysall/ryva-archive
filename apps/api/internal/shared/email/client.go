// Package email provides email client functionality for sending emails via Resend
package email

import (
	"context"
	"fmt"

	"github.com/resend/resend-go/v2"
)

// Client wraps the Resend email client
type Client struct {
	client     *resend.Client
	audienceID string
}

// Config holds email client configuration
type Config struct {
	APIKey     string
	AudienceID string
}

// NewClient creates a new email client
func NewClient(config Config) *Client {
	return &Client{
		client:     resend.NewClient(config.APIKey),
		audienceID: config.AudienceID,
	}
}

// AddToAudience adds a contact to the Resend audience
func (c *Client) AddToAudience(_ context.Context, email, name string) error {
	if c.audienceID == "" {
		return fmt.Errorf("audience ID not configured")
	}

	// Split name into first and last name
	firstName := name
	lastName := ""

	params := &resend.CreateContactRequest{
		Email:        email,
		FirstName:    firstName,
		LastName:     lastName,
		Unsubscribed: false,
		AudienceId:   c.audienceID,
	}

	_, err := c.client.Contacts.Create(params)
	return err
}

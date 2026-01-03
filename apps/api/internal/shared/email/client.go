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
	fromEmail  string
	fromName   string
}

// Config holds email client configuration
type Config struct {
	APIKey     string
	AudienceID string
	FromEmail  string
	FromName   string
}

// NewClient creates a new email client
func NewClient(config Config) *Client {
	return &Client{
		client:     resend.NewClient(config.APIKey),
		audienceID: config.AudienceID,
		fromEmail:  config.FromEmail,
		fromName:   config.FromName,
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

// SendBillingNotification sends a billing-related email
func (c *Client) SendBillingNotification(ctx context.Context, to, subject, htmlContent string) error {
	return c.sendEmail(ctx, to, subject, htmlContent)
}

// SendTeamActivityNotification sends a team activity email
func (c *Client) SendTeamActivityNotification(ctx context.Context, to, subject, htmlContent string) error {
	return c.sendEmail(ctx, to, subject, htmlContent)
}

// SendProductUpdateNotification sends a product update email
func (c *Client) SendProductUpdateNotification(ctx context.Context, to, subject, htmlContent string) error {
	return c.sendEmail(ctx, to, subject, htmlContent)
}

// SendMarketingEmail sends a marketing email
func (c *Client) SendMarketingEmail(ctx context.Context, to, subject, htmlContent string) error {
	return c.sendEmail(ctx, to, subject, htmlContent)
}

// sendEmail is a helper method to send emails via Resend
func (c *Client) sendEmail(_ context.Context, to, subject, htmlContent string) error {
	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("%s <%s>", c.fromName, c.fromEmail),
		To:      []string{to},
		Subject: subject,
		Html:    htmlContent,
	}

	_, err := c.client.Emails.Send(params)
	return err
}

// Params holds common email parameters
type Params struct {
	To          string
	Subject     string
	HTMLContent string
	Type        string // "billing", "team_activity", "product_update", "marketing"
}

// SendNotificationEmail sends a notification email based on type
func (c *Client) SendNotificationEmail(ctx context.Context, params Params) error {
	switch params.Type {
	case "billing":
		return c.SendBillingNotification(ctx, params.To, params.Subject, params.HTMLContent)
	case "team_activity":
		return c.SendTeamActivityNotification(ctx, params.To, params.Subject, params.HTMLContent)
	case "product_update":
		return c.SendProductUpdateNotification(ctx, params.To, params.Subject, params.HTMLContent)
	case "marketing":
		return c.SendMarketingEmail(ctx, params.To, params.Subject, params.HTMLContent)
	default:
		return fmt.Errorf("unknown email type: %s", params.Type)
	}
}

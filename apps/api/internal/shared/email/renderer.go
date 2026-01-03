package email

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"time"
)

//go:embed templates/*.html
var templatesFS embed.FS

// TemplateRenderer handles rendering email templates using Go's html/template
type TemplateRenderer struct {
	templates *template.Template
	baseURL   string
}

// NewTemplateRenderer creates a new template renderer
func NewTemplateRenderer(baseURL string) (*TemplateRenderer, error) {
	// Parse all templates from embedded filesystem
	tmpl, err := template.ParseFS(templatesFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse email templates: %w", err)
	}

	return &TemplateRenderer{
		templates: tmpl,
		baseURL:   baseURL,
	}, nil
}

// InvitationData represents data for invitation email template
type InvitationData struct {
	InviterName      string
	OrganizationName string
	Role             string
	InvitationID     string
	DaysUntilExpiry  int
	AcceptURL        string
	DeclineURL       string
	PreferencesURL   string
	Year             int
}

// OrganizationDeletedData represents data for organization deleted email template
type OrganizationDeletedData struct {
	OrganizationName string
	MemberName       string
	PreferencesURL   string
	Year             int
}

// InvitationAcceptedData represents data for invitation accepted email template
type InvitationAcceptedData struct {
	MemberName       string
	MemberEmail      string
	OrganizationName string
	Role             string
	OrganizationURL  string
	PreferencesURL   string
	Year             int
}

// SubscriptionCreatedData represents data for subscription created email template
type SubscriptionCreatedData struct {
	Plan           string
	Amount         string
	PeriodEnd      string
	DashboardURL   string
	BillingURL     string
	PreferencesURL string
	Year           int
}

// SubscriptionCancelledData represents data for subscription canceled email template
type SubscriptionCancelledData struct {
	Plan           string
	PeriodEnd      string
	BillingURL     string
	PreferencesURL string
	Year           int
}

// PaymentFailedData represents data for payment failed email template
type PaymentFailedData struct {
	Plan           string
	Amount         string
	NextRetry      string
	BillingURL     string
	PreferencesURL string
	Year           int
}

// UpcomingRenewalData represents data for upcoming renewal email template
type UpcomingRenewalData struct {
	Plan           string
	Amount         string
	RenewalDate    string
	BillingURL     string
	PreferencesURL string
	Year           int
}

// PlanChangedData represents data for plan changed email template
type PlanChangedData struct {
	OldPlan         string
	NewPlan         string
	NewAmount       string
	NextBillingDate string
	DashboardURL    string
	BillingURL      string
	PreferencesURL  string
	Year            int
}

// setDefaultURLs sets common default URLs for template data
func (r *TemplateRenderer) setDefaultURLs(dashboardURL, billingURL, preferencesURL *string, year *int) {
	if dashboardURL != nil && *dashboardURL == "" {
		*dashboardURL = fmt.Sprintf("%s/app", r.baseURL)
	}
	if billingURL != nil && *billingURL == "" {
		*billingURL = fmt.Sprintf("%s/app/settings/billing", r.baseURL)
	}
	if preferencesURL != nil && *preferencesURL == "" {
		*preferencesURL = fmt.Sprintf("%s/app/settings/preferences", r.baseURL)
	}
	if year != nil && *year == 0 {
		*year = time.Now().Year()
	}
}

// RenderInvitation renders the invitation email template
func (r *TemplateRenderer) RenderInvitation(_ context.Context, data *InvitationData) (string, error) {
	// Set URLs if not provided
	if data.AcceptURL == "" {
		data.AcceptURL = fmt.Sprintf("%s/app/invitations/%s/accept", r.baseURL, data.InvitationID)
	}
	if data.DeclineURL == "" {
		data.DeclineURL = fmt.Sprintf("%s/app/invitations/%s/decline", r.baseURL, data.InvitationID)
	}
	r.setDefaultURLs(nil, nil, &data.PreferencesURL, &data.Year)

	return r.renderTemplate("invitation.html", data)
}

// RenderOrganizationDeleted renders the organization deleted email template
func (r *TemplateRenderer) RenderOrganizationDeleted(_ context.Context, data *OrganizationDeletedData) (string, error) {
	r.setDefaultURLs(nil, nil, &data.PreferencesURL, &data.Year)
	return r.renderTemplate("organization-deleted.html", data)
}

// RenderInvitationAccepted renders the invitation accepted email template
func (r *TemplateRenderer) RenderInvitationAccepted(_ context.Context, data *InvitationAcceptedData) (string, error) {
	r.setDefaultURLs(&data.OrganizationURL, nil, &data.PreferencesURL, &data.Year)
	return r.renderTemplate("invitation-accepted.html", data)
}

// RenderSubscriptionCreated renders the subscription created email template
func (r *TemplateRenderer) RenderSubscriptionCreated(_ context.Context, data *SubscriptionCreatedData) (string, error) {
	r.setDefaultURLs(&data.DashboardURL, &data.BillingURL, &data.PreferencesURL, &data.Year)
	return r.renderTemplate("subscription-created.html", data)
}

// RenderSubscriptionCancelled renders the subscription canceled email template
func (r *TemplateRenderer) RenderSubscriptionCancelled(_ context.Context, data *SubscriptionCancelledData) (string, error) {
	r.setDefaultURLs(nil, &data.BillingURL, &data.PreferencesURL, &data.Year)
	return r.renderTemplate("subscription-cancelled.html", data)
}

// RenderPaymentFailed renders the payment failed email template
func (r *TemplateRenderer) RenderPaymentFailed(_ context.Context, data *PaymentFailedData) (string, error) {
	r.setDefaultURLs(nil, &data.BillingURL, &data.PreferencesURL, &data.Year)
	return r.renderTemplate("payment-failed.html", data)
}

// RenderUpcomingRenewal renders the upcoming renewal email template
func (r *TemplateRenderer) RenderUpcomingRenewal(_ context.Context, data *UpcomingRenewalData) (string, error) {
	r.setDefaultURLs(nil, &data.BillingURL, &data.PreferencesURL, &data.Year)
	return r.renderTemplate("upcoming-renewal.html", data)
}

// RenderPlanChanged renders the plan changed email template
func (r *TemplateRenderer) RenderPlanChanged(_ context.Context, data *PlanChangedData) (string, error) {
	r.setDefaultURLs(&data.DashboardURL, &data.BillingURL, &data.PreferencesURL, &data.Year)
	return r.renderTemplate("plan-changed.html", data)
}

// renderTemplate is a generic method to render any template
func (r *TemplateRenderer) renderTemplate(templateName string, data interface{}) (string, error) {
	var buf bytes.Buffer

	// Execute the template
	if err := r.templates.ExecuteTemplate(&buf, templateName, data); err != nil {
		return "", fmt.Errorf("failed to execute template %s: %w", templateName, err)
	}

	return buf.String(), nil
}

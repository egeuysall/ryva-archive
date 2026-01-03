# Email Notification System

A comprehensive email notification system with user preference management and type-based routing.

## Overview

The email notification system provides a flexible way to send transactional and marketing emails while respecting user preferences. It includes:

- **Type-based notifications** - Different email types (billing, invitations, team activity, etc.)
- **User preference management** - Users can opt-in/opt-out of non-critical emails
- **Critical notification protection** - Billing and security emails are always sent
- **Graceful fallbacks** - Default preferences for new users and error cases

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Service Layer                            │
│  (organizations, auth, billing modules)                     │
└───────────────┬─────────────────────────────────────────────┘
                │
                │ Calls SendNotification()
                ▼
┌─────────────────────────────────────────────────────────────┐
│              NotificationService                            │
│  • Checks user preferences                                  │
│  • Applies business rules (critical vs optional)            │
│  • Routes to email client                                   │
└───────────────┬─────────────────────────────────────────────┘
                │
                │ If user opted in
                ▼
┌─────────────────────────────────────────────────────────────┐
│                  Email Client                               │
│  • Resend API integration                                   │
│  • Template rendering                                       │
│  • Delivery tracking                                        │
└─────────────────────────────────────────────────────────────┘
```

## Notification Types

### Critical Notifications (Always Sent)

These notifications are **always sent** regardless of user preferences:

1. **`billing`** - Invoices, payment failures, subscription changes
2. **`invitation`** - Organization invitations (required for onboarding)

### Optional Notifications (Respect Preferences)

These notifications respect user preferences and can be disabled:

1. **`team_activity`** - Team member joins, role changes
2. **`product_update`** - Feature announcements, changelog
3. **`marketing`** - Tips, tutorials, promotional content

## User Preferences Structure

```json
{
  "notifications": {
    "email_billing": true, // Always true (critical)
    "email_invitation": true, // Always true (critical)
    "email_team_activity": false, // Default: disabled
    "email_product_update": false, // Default: disabled
    "email_marketing": false // Default: disabled
  }
}
```

## Usage

### Basic Usage

```go
import (
    "github.com/egeuysall/ryva/internal/shared/email"
)

// Create notification service
client := email.NewClient(apiKey, fromEmail, fromName)
notificationSvc := email.NewNotificationService(client)

// Send notification
err := notificationSvc.SendNotification(ctx, email.NotificationRequest{
    To:              "user@example.com",
    Subject:         "Welcome to the team!",
    HTMLContent:     "<html>...</html>",
    Type:            email.NotificationTypeTeamActivity,
    UserPreferences: userPrefs, // map[string]any from database
})
```

### In Organization Module

```go
func (s *Service) sendInvitationEmail(
    ctx context.Context,
    invitationID uuid.UUID,
    inviteeEmail, orgName, role string,
) {
    // Get user preferences (with fallback to defaults for new users)
    prefs := s.getUserPreferencesWithDefault(ctx, userID)

    // Build HTML content
    htmlContent := buildInvitationHTML(invitationID, orgName, role)

    // Send notification
    err := s.notificationSvc.SendNotification(ctx, email.NotificationRequest{
        To:              inviteeEmail,
        Subject:         fmt.Sprintf("You've been invited to %s", orgName),
        HTMLContent:     htmlContent,
        Type:            email.NotificationTypeInvitation,
        UserPreferences: prefs,
    })

    if err != nil {
        logger.Error(ctx, "Failed to send invitation email", err, nil)
    }
}
```

### Handling New Users

For users who don't have preferences yet (e.g., receiving their first invitation):

```go
// Try to get existing user preferences
inviteeUser, err := s.authQueries.GetUserByEmail(ctx, inviteeEmail)
if err != nil {
    // User doesn't exist yet - use default preferences
    prefs = getDefaultPreferences()
} else {
    // Parse existing preferences
    json.Unmarshal(inviteeUser.Preferences, &prefs)
}
```

## Default Preferences

Default preferences are applied when:

- User is new (first invitation)
- User preferences are empty
- Preferences JSON is invalid
- Database query fails

```go
func getDefaultPreferences() map[string]any {
    return map[string]any{
        "notifications": map[string]any{
            "email_billing":        true,  // Critical
            "email_invitation":     true,  // Critical
            "email_team_activity":  false, // Opt-in required
            "email_product_update": false, // Opt-in required
            "email_marketing":      false, // Opt-in required
        },
    }
}
```

## Preference Checking Logic

The `NotificationService.shouldSendEmail()` method implements the following logic:

```go
func (s *NotificationService) shouldSendEmail(
    notifType NotificationType,
    prefs map[string]any,
) bool {
    // 1. Critical notifications are always sent
    if notifType == NotificationTypeInvitation ||
       notifType == NotificationTypeBilling {
        return true
    }

    // 2. Extract user preferences
    notificationsPrefs, ok := prefs["notifications"].(map[string]any)
    if !ok {
        return s.getDefaultForType(notifType)
    }

    // 3. Check user's preference for this type
    prefKey := fmt.Sprintf("email_%s", notifType)
    if prefValue, exists := notificationsPrefs[prefKey]; exists {
        if enabled, ok := prefValue.(bool); ok {
            return enabled
        }
    }

    // 4. Fall back to defaults
    return s.getDefaultForType(notifType)
}
```

## Testing

### Unit Tests

Test notification service logic:

```bash
cd apps/api
go test ./internal/shared/email -v
```

Tests cover:

- Critical notifications always sent
- Optional notifications respect preferences
- Invalid preference handling
- Default value behavior

### Integration Tests

Test full email flow with organization module:

```bash
go test ./internal/modules/organizations -v -run TestEmailNotificationFlow
```

Tests cover:

- Invitation emails for existing users
- Invitation emails for new users
- Organization deletion emails
- Invitation acceptance emails
- Invalid preference handling
- Email content validation

## Email Templates

All email templates follow these guidelines:

1. **Responsive design** - Works on mobile and desktop
2. **Dark mode friendly** - Neutral colors, good contrast
3. **Clear CTAs** - Primary action button prominently displayed
4. **Branding** - Consistent Ryva branding and footer
5. **Preferences link** - Easy access to notification settings

### Template Structure

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  </head>
  <body style="...">
    <table role="presentation">
      <!-- Header -->
      <tr>
        <td><!-- Title --></td>
      </tr>

      <!-- Content -->
      <tr>
        <td><!-- Message --></td>
      </tr>

      <!-- CTA -->
      <tr>
        <td><!-- Action buttons --></td>
      </tr>

      <!-- Footer -->
      <tr>
        <td>
          <a href="https://app.ryva.io/app/settings/preferences"> Notification Preferences </a>
        </td>
      </tr>
    </table>
  </body>
</html>
```

## API Endpoints

### Get User Preferences

```http
GET /v1/auth/preferences
Authorization: Bearer {jwt_token}
```

Response:

```json
{
  "preferences": {
    "notifications": {
      "email_billing": true,
      "email_team_activity": true,
      "email_product_updates": false,
      "email_marketing": false
    }
  }
}
```

### Update User Preferences

```http
PUT /v1/auth/preferences
Authorization: Bearer {jwt_token}
Content-Type: application/json

{
  "preferences": {
    "notifications": {
      "email_team_activity": true,
      "email_product_updates": true
    }
  }
}
```

## Best Practices

### 1. Always Use Correct Notification Type

```go
// ✅ Good
email.NotificationTypeBilling      // For payments, invoices
email.NotificationTypeInvitation   // For organization invites
email.NotificationTypeTeamActivity // For team changes

// ❌ Bad
"billing" // Don't use raw strings
```

### 2. Handle Preferences Gracefully

```go
// ✅ Good - Use helper with fallback
prefs := s.getUserPreferencesWithDefault(ctx, userID)

// ❌ Bad - Direct query without fallback
prefs, _ := s.authQueries.GetUserPreferences(ctx, userID)
```

### 3. Log Email Attempts

```go
// ✅ Good
if err != nil {
    logger.Error(ctx, "Failed to send email", err, map[string]any{
        "type":  email.NotificationTypeInvitation,
        "to":    recipientEmail,
    })
}

// ❌ Bad - Silent failure
_ = sendEmail(...)
```

### 4. Send Emails Asynchronously

```go
// ✅ Good - Non-blocking
go s.sendInvitationEmail(context.Background(), ...)

// ❌ Bad - Blocks request
s.sendInvitationEmail(ctx, ...)
```

### 5. Include Unsubscribe Links

All marketing and product update emails should include preference management links:

```html
<a href="https://app.ryva.io/app/settings/preferences"> Notification Preferences </a>
```

## Error Handling

The notification system handles errors gracefully:

1. **Invalid preferences** → Use defaults
2. **Missing preferences** → Use defaults
3. **Email send failure** → Log error, don't crash
4. **User not found** → Use defaults (for invitations)

```go
// Error handling example
func (s *Service) sendEmail(ctx context.Context, ...) {
    // Get preferences with fallback
    prefs := s.getUserPreferencesWithDefault(ctx, userID)

    // Send notification - errors are logged, not returned
    err := s.notificationSvc.SendNotification(ctx, req)
    if err != nil {
        logger.Error(ctx, "Email send failed", err, fields)
        // Continue - don't fail the parent operation
    }
}
```

## Security Considerations

1. **No PII in logs** - Don't log email content or sensitive data
2. **Rate limiting** - Prevent email spam (handled by Resend)
3. **Preference enforcement** - Always check preferences before sending
4. **Critical overrides** - Billing/security emails bypass opt-out

## Monitoring

Key metrics to monitor:

- Email send success/failure rates
- User preference opt-out rates by type
- Email open rates (if tracking enabled)
- Delivery failures and bounces

## Future Enhancements

Potential improvements:

1. **Email templates** - Move to template engine (Handlebars, etc.)
2. **Batch sending** - Group notifications for efficiency
3. **Digest mode** - Daily/weekly email summaries
4. **SMS support** - Extend to other notification channels
5. **User timezone** - Send at optimal times
6. **A/B testing** - Test email variations
7. **Analytics** - Track engagement metrics

## Related Documentation

- [Auth Module](../modules/auth/README.md)
- [Organizations Module](../modules/organizations/README.md)
- [Billing Module](../modules/billing/README.md)
- [API Documentation](../../../../docs/api/README.md)

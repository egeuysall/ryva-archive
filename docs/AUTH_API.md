# Authentication API Documentation

JWT-based authentication API for user profiles, preferences, and onboarding.

**Base URL**: `/api/v1/auth` | **Auth**: Bearer token required

```http
Authorization: Bearer <your-jwt-token>
```

---

## Endpoints

### GET /api/v1/auth/me

Get current user profile with organizations.

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "full_name": "John Doe",
    "avatar_url": "https://example.com/avatar.jpg",
    "onboarding_completed": true,
    "preferences": { "theme": "dark", "language": "en" },
    "organizations": [
      {
        "organization_id": "660e8400-e29b-41d4-a716-446655440001",
        "organization_name": "Acme Corp",
        "role": "owner"
      }
    ]
  }
}
```

---

### PATCH /api/v1/auth/profile

Update profile (name and/or avatar).

**Request:**

```json
{
  "full_name": "Jane Doe",
  "avatar_url": "https://example.com/avatar.jpg"
}
```

**Validation:**

- `full_name`: 3-255 characters
- `avatar_url`: Valid HTTP(S) URL, max 500 chars
- At least one field required

---

### POST /api/v1/auth/onboarding/complete

Mark onboarding as complete (once only).

**Response:**

```json
{
  "success": true,
  "data": {
    "onboarding_completed": true
  }
}
```

---

### GET /api/v1/auth/preferences

Get user preferences.

### PUT /api/v1/auth/preferences

Update preferences (replaces all).

**Request:**

```json
{
  "preferences": {
    "theme": "dark",
    "language": "en",
    "notifications": { "email": true }
  }
}
```

**Common keys:** `theme`, `language`, `timezone`, `notifications`

---

## Error Responses

```json
{
  "success": false,
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid token"
  }
}
```

**Codes:** `UNAUTHORIZED` (401), `NOT_FOUND` (404), `INVALID_INPUT` (400), `DATABASE_ERROR` (500)

---

## Quick Start

```bash
# Get user
curl https://api.ryva.dev/api/v1/auth/me \
  -H "Authorization: Bearer YOUR_TOKEN"

# Update profile
curl -X PATCH https://api.ryva.dev/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"full_name": "Jane Doe"}'

# Set preferences
curl -X PUT https://api.ryva.dev/api/v1/auth/preferences \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"preferences": {"theme": "dark"}}'
```

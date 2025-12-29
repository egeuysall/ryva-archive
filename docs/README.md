# Documentation

This `/docs` directory contains the project documentation files.

## Purpose

The documentation here provides:

- User guides and tutorials
- API reference documentation
- Architecture and design documents
- Infrastructure and deployment guides
- Contributing guidelines
- Development setup instructions

## Structure

Documentation files are organized by topic and intended audience to make information easy to find and maintain.

```
docs/
├── infrastructure/          # Infrastructure & deployment
│   ├── README.md           # Main infrastructure guide
│   └── docker.md           # Docker orchestration
├── development/            # Development guides
│   ├── testing.mdx         # Testing documentation
│   └── workflows.mdx       # Development workflows
├── frontend/               # Frontend documentation
│   ├── auth.mdx            # Authentication
│   ├── state.mdx           # State management
│   └── ...
├── api/                    # Backend API documentation
│   ├── auth.mdx            # API authentication
│   ├── context.mdx         # Context usage
│   └── ...
└── README.md               # This file
```

## Quick Links

### Infrastructure & Deployment

- **[Infrastructure Overview](./infrastructure/overview.md)** - Complete infrastructure architecture
- **[Docker Configuration](./infrastructure/docker.md)** - Container setup and multi-stage builds
- **[Rate Limiting](./infrastructure/rate-limiting.md)** - Edge-level rate limiting configuration
- **[CORS Configuration](./infrastructure/cors.md)** - Cross-origin resource sharing setup
- **[CI/CD Pipeline](./infrastructure/cicd.md)** - Continuous integration and deployment
- **[Environment Setup](./infrastructure/environment.md)** - Development, staging, and production config
- **[Security Architecture](./infrastructure/security.md)** - Security measures and compliance

### Development

- **[Testing Guide](./development/testing.mdx)** - Comprehensive testing documentation
- **[Development Workflows](./development/workflows.mdx)** - Development processes and workflows

### Frontend

- **[State Management](./frontend/state.mdx)** - TanStack Query + Zustand
- **[Authentication](./frontend/auth.mdx)** - Frontend auth implementation

### Backend API

- **[API Authentication](./api/auth.mdx)** - Backend authentication
- **[Context Usage](./api/context.mdx)** - Go context patterns

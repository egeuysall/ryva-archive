# Contributing to Ryva

Thank you for your interest in contributing to Ryva! This document provides guidelines and instructions for contributing.

## Code of Conduct

- Be respectful and considerate
- Welcome newcomers and help them learn
- Focus on constructive feedback
- Respect different viewpoints and experiences

## Getting Started

### Prerequisites

- Node.js 20+
- pnpm 9+
- Go 1.22+
- Docker & Docker Compose
- Air (Go hot reload tool)
- pre-commit framework

### Setup Development Environment

1. Fork and clone the repository

```bash
git clone https://github.com/your-username/ryva.git
cd ryva
```

2. Install dependencies

```bash
make install
```

3. Set up pre-commit hooks

```bash
make pre-commit-install
```

4. Copy environment files

```bash
cp .env.example .env
cp apps/web/.env.example apps/web/.env
cp apps/api/.env.example apps/api/.env
```

5. Start development servers

```bash
make dev
```

## Development Workflow

### Making Changes

1. Create a new branch for your feature or fix

```bash
git checkout -b feature/your-feature-name
```

2. Make your changes following our coding standards

3. Write or update tests for your changes

4. Run tests locally

```bash
make test
```

5. Run linting and formatting

```bash
make lint
make format
```

6. Commit your changes

```bash
git commit -m "feat: add new feature"
```

### Commit Message Convention

We follow [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `style:` - Code style changes (formatting, missing semicolons, etc.)
- `refactor:` - Code refactoring
- `test:` - Adding or updating tests
- `chore:` - Maintenance tasks

**Examples**:

```
feat: add user authentication
fix: resolve database connection timeout
docs: update API documentation
test: add tests for user service
```

### Pull Request Process

1. Update documentation if needed
2. Ensure all tests pass
3. Update the README.md if you've added features
4. Push your branch and create a Pull Request
5. Fill out the PR template with:
   - Description of changes
   - Related issue numbers
   - Testing performed
   - Screenshots (if UI changes)

## Coding Standards

### TypeScript/React

- **Strict TypeScript**: No `any` types
- **Server Components**: Use by default, add `'use client'` only when needed
- **Type Props**: Always define interfaces for component props
- **File Organization**:
  - Components in `src/components/`
  - Pages in `src/app/`
  - Utilities in `src/lib/`
- **Naming Conventions**:
  - PascalCase for components and interfaces
  - camelCase for functions and variables
  - kebab-case for file names

**Example**:

```typescript
interface ButtonProps {
  label: string;
  onClick: () => void;
  variant?: 'primary' | 'secondary';
}

export function Button({ label, onClick, variant = 'primary' }: ButtonProps) {
  return (
    <button onClick={onClick} className={`btn btn-${variant}`}>
      {label}
    </button>
  );
}
```

### Go

- **Error Handling**: Never ignore errors, always return and wrap them
- **Context Usage**: Use `context.Context` for all database operations
- **Function Organization**: Keep handlers thin, business logic in services
- **Naming Conventions**:
  - PascalCase for exported functions and types
  - camelCase for unexported functions
- **Code Structure**: Follow clean architecture pattern

**Example**:

```go
func (s *UserService) GetUser(ctx context.Context, id string) (*User, error) {
    if id == "" {
        return nil, errors.New("user ID is required")
    }

    user, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, fmt.Errorf("failed to find user: %w", err)
    }

    return user, nil
}
```

## Testing Guidelines

### Frontend Tests

- Write tests for all components with business logic
- Use React Testing Library and test from user's perspective
- Mock external API calls
- Aim for 80%+ coverage on critical paths

**Example**:

```typescript
describe('LoginForm', () => {
  it('should submit form with valid credentials', async () => {
    const handleSubmit = vi.fn();
    const user = userEvent.setup();

    render(<LoginForm onSubmit={handleSubmit} />);

    await user.type(screen.getByLabelText('Email'), 'user@example.com');
    await user.type(screen.getByLabelText('Password'), 'password123');
    await user.click(screen.getByRole('button', { name: 'Login' }));

    expect(handleSubmit).toHaveBeenCalledWith({
      email: 'user@example.com',
      password: 'password123',
    });
  });
});
```

### Backend Tests

- Write unit tests with mocked dependencies
- Write integration tests for HTTP handlers
- Use table-driven tests for multiple scenarios
- Test both success and error paths

**Example**:

```go
func TestUserService_GetUser(t *testing.T) {
    tests := []struct {
        name        string
        userID      string
        mockReturn  *User
        mockError   error
        expectError bool
    }{
        {
            name:       "successful retrieval",
            userID:     "123",
            mockReturn: &User{ID: "123", Name: "John"},
            mockError:  nil,
            expectError: false,
        },
        {
            name:        "user not found",
            userID:      "999",
            mockReturn:  nil,
            mockError:   sql.ErrNoRows,
            expectError: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockRepo := new(MockRepository)
            mockRepo.On("FindByID", mock.Anything, tt.userID).
                Return(tt.mockReturn, tt.mockError)

            service := NewUserService(mockRepo)
            user, err := service.GetUser(context.Background(), tt.userID)

            if tt.expectError {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, tt.mockReturn, user)
            }
        })
    }
}
```

## Documentation

- Update documentation for any new features
- Include code examples in documentation
- Keep README.md up to date
- Add inline comments for complex logic

## Questions or Need Help?

- Open an issue for bugs or feature requests
- Use discussions for questions
- Tag maintainers for urgent issues

## License

By contributing, you agree that your contributions will be licensed under the same license as the project (see LICENSE file).

Thank you for contributing to Ryva!

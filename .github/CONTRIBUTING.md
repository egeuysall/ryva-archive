# Contributing to Ryva

Thank you for your interest in contributing to Ryva! This document provides guidelines and standards for contributing to the project.

## Table of Contents

- [Branch Naming Convention](#branch-naming-convention)
- [Commit Message Convention](#commit-message-convention)
- [Pull Request Process](#pull-request-process)
- [Development Workflow](#development-workflow)
- [Code Style](#code-style)

## Branch Naming Convention

We follow a structured branch naming convention to keep the repository organized and make it easy to understand the purpose of each branch.

### Branch Types

- **`master`** - Production-ready code (protected)
- **`develop`** - Integration branch for features (protected)
- **`feature/*`** - New features
- **`fix/*`** - Bug fixes
- **`hotfix/*`** - Urgent production fixes
- **`release/*`** - Release preparation
- **`refactor/*`** - Code refactoring
- **`docs/*`** - Documentation updates
- **`test/*`** - Test-related changes
- **`chore/*`** - Maintenance tasks

### Branch Naming Format

```
<type>/<ticket-number>-<short-description>
```

**Examples:**

```
feature/RYVA-123-user-authentication
fix/RYVA-456-login-validation
hotfix/RYVA-789-security-patch
refactor/RYVA-234-api-structure
docs/RYVA-567-api-documentation
test/RYVA-890-e2e-tests
chore/RYVA-345-update-dependencies
```

### Rules

1. Use lowercase letters and hyphens
2. Keep descriptions short and descriptive
3. Include ticket/issue number when applicable
4. Use present tense verbs
5. Maximum length: 50 characters

## Commit Message Convention

We follow the [Conventional Commits](https://www.conventionalcommits.org/) specification.

**Important:** Commit messages are automatically validated by pre-commit hooks and CI/CD pipelines. Invalid commits will be rejected locally before they're even pushed.

### Format

```
<type>(<scope>): <subject>

[optional body]

[optional footer(s)]
```

### Types

- **feat**: New feature
- **fix**: Bug fix
- **docs**: Documentation changes
- **style**: Code style changes (formatting, missing semicolons, etc.)
- **refactor**: Code refactoring without changing functionality
- **perf**: Performance improvements
- **test**: Adding or updating tests
- **build**: Changes to build system or dependencies
- **ci**: Changes to CI/CD configuration
- **chore**: Other changes that don't modify src or test files
- **revert**: Reverts a previous commit

### Scope (Optional)

The scope should be the name of the affected module or component:

- `api` - Backend API changes
- `web` - Frontend web app changes
- `auth` - Authentication-related changes
- `db` - Database-related changes
- `ui` - UI component changes
- etc.

### Subject

- Use imperative, present tense: "change" not "changed" nor "changes"
- Don't capitalize the first letter
- No period (.) at the end
- Maximum 100 characters

### Examples

```bash
# Simple commit
feat(auth): add JWT token validation

# With body
fix(api): resolve race condition in user service

The user service had a race condition when multiple requests
tried to update the same user simultaneously. Added mutex
locking to prevent concurrent updates.

Fixes #123

# Breaking change
feat(api)!: change API response format

BREAKING CHANGE: API responses now use snake_case instead of camelCase
to maintain consistency across the entire API.

# Multiple scopes
feat(web,api): implement user profile page
```

### Commit Message Rules

**Automated Validation:** All commits are validated by:

- ✅ **Pre-commit hook** - Validates locally before commit
- ✅ **CI/CD pipeline** - Validates in pull requests

1. **Header (first line)**:
   - Max 100 characters
   - Must match pattern: `type(scope): subject`
   - Subject must be lowercase
   - No period at the end

2. **Body** (optional):
   - Blank line after header
   - Max 100 characters per line
   - Explain WHAT and WHY, not HOW
   - Reference issues/tickets

3. **Footer** (optional):
   - Blank line before footer
   - Use for breaking changes and issue references
   - Format: `BREAKING CHANGE: description` or `Fixes #123`

### Testing Your Commit Message

If your commit fails validation:

```bash
# This will fail ❌
git commit -m "updated code"

# Error: 'updated' is not a valid type

# This will pass ✅
git commit -m "feat(api): add user authentication endpoint"
```

## Pull Request Process

### Before Creating a PR

1. **Ensure your branch is up to date**:

   ```bash
   git checkout develop
   git pull origin develop
   git checkout your-feature-branch
   git rebase develop
   ```

2. **Run all tests**:

   ```bash
   # For API
   cd apps/api
   make test-all

   # For Web
   cd apps/web
   pnpm test
   pnpm test:e2e
   ```

3. **Run linters**:

   ```bash
   # For API
   cd apps/api
   make lint

   # For Web
   cd apps/web
   pnpm lint
   ```

4. **Ensure code is formatted**:

   ```bash
   # For API
   cd apps/api
   make format

   # For Web
   cd apps/web
   pnpm format
   ```

### PR Title

PR titles must follow the same convention as commit messages:

```
<type>(<scope>): <description>
```

**Examples:**

```
feat(auth): add OAuth2 integration
fix(api): resolve database connection leak
docs(readme): update installation instructions
```

### PR Description Template

```markdown
## Description

Brief description of the changes

## Type of Change

- [ ] Bug fix (non-breaking change which fixes an issue)
- [ ] New feature (non-breaking change which adds functionality)
- [ ] Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] Documentation update

## Related Issue

Fixes #(issue number)

## Changes Made

- Change 1
- Change 2
- Change 3

## Testing

Describe the testing you've done:

- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] E2E tests pass
- [ ] Manual testing completed

## Screenshots (if applicable)

Add screenshots to help explain your changes

## Checklist

- [ ] My code follows the project's code style
- [ ] I have performed a self-review of my code
- [ ] I have commented my code, particularly in hard-to-understand areas
- [ ] I have made corresponding changes to the documentation
- [ ] My changes generate no new warnings
- [ ] I have added tests that prove my fix is effective or that my feature works
- [ ] New and existing unit tests pass locally with my changes
- [ ] Any dependent changes have been merged and published
```

### PR Review Process

1. At least **one approval** required before merging
2. All CI/CD checks must pass
3. No unresolved conversations
4. Branch must be up to date with base branch
5. Squash and merge is preferred to keep history clean

## Development Workflow

### Git Flow

We use a modified Git Flow workflow:

```
master (production)
  ↑
release/* ← develop (integration)
             ↑
             feature/*
             fix/*
             refactor/*
```

### Workflow Steps

1. **Create a feature branch from develop**:

   ```bash
   git checkout develop
   git pull origin develop
   git checkout -b feature/RYVA-123-new-feature
   ```

2. **Make your changes and commit**:

   ```bash
   git add .
   git commit -m "feat(scope): add new feature"
   ```

3. **Keep your branch updated**:

   ```bash
   git fetch origin
   git rebase origin/develop
   ```

4. **Push your branch**:

   ```bash
   git push origin feature/RYVA-123-new-feature
   ```

5. **Create a Pull Request** to `develop`

6. **After approval and CI passes**, the PR will be merged

7. **Release process**:

   ```bash
   # Create release branch from develop
   git checkout develop
   git pull origin develop
   git checkout -b release/v1.0.0

   # Make any final adjustments
   # Update version numbers, changelog, etc.

   # Merge to master
   git checkout master
   git merge release/v1.0.0
   git tag -a v1.0.0 -m "Release version 1.0.0"

   # Merge back to develop
   git checkout develop
   git merge release/v1.0.0
   ```

8. **Hotfix process** (for urgent production fixes):

   ```bash
   # Create hotfix branch from master
   git checkout master
   git pull origin master
   git checkout -b hotfix/RYVA-999-critical-fix

   # Make fix and commit
   git commit -m "fix(api): critical security patch"

   # Merge to master
   git checkout master
   git merge hotfix/RYVA-999-critical-fix
   git tag -a v1.0.1 -m "Hotfix version 1.0.1"

   # Merge back to develop
   git checkout develop
   git merge hotfix/RYVA-999-critical-fix
   ```

## Code Style

### Go (API)

- Follow official [Effective Go](https://golang.org/doc/effective_go) guidelines
- Run `make format` before committing
- Run `make lint` to check for issues
- Write tests for all new code
- Aim for >80% code coverage

### TypeScript/React (Web)

- Follow [TypeScript best practices](https://www.typescriptlang.org/docs/handbook/declaration-files/do-s-and-don-ts.html)
- Use functional components with hooks
- Run `pnpm format` before committing
- Run `pnpm lint` to check for issues
- Write tests for components and utilities
- Aim for >80% code coverage

## Questions?

If you have questions or need help, please:

1. Check existing documentation
2. Search existing issues
3. Create a new issue with the `question` label
4. Join our community discussions

Thank you for contributing to Ryva! 🚀

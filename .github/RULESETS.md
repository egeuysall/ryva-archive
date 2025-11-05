# GitHub Rulesets Configuration

This document describes the GitHub rulesets that should be configured for the Ryva repository to enforce code quality, security, and workflow standards.

## Overview

GitHub Rulesets replace the older Branch Protection Rules with a more flexible and powerful system. They can be applied to branches and tags with fine-grained control.

## How to Configure

Navigate to: **Repository Settings → Rules → Rulesets → New ruleset**

---

## Ruleset 1: Protected Branches (master & develop)

### Basic Settings

- **Name**: `Protected Main Branches`
- **Enforcement status**: Active
- **Bypass list**: Repository administrators only
- **Target branches**:
  - `master`
  - `develop`

### Branch Rules

#### 1. Restrict Deletions

- ✅ Enable
- Prevents deletion of protected branches

#### 2. Require a Pull Request Before Merging

- ✅ Enable
- **Required approvals**: 1
- ✅ Dismiss stale pull request approvals when new commits are pushed
- ✅ Require review from Code Owners (if CODEOWNERS file exists)
- ❌ Require approval of the most recent reviewable push
- ✅ Require conversation resolution before merging

#### 3. Require Status Checks to Pass

- ✅ Enable
- ✅ Require branches to be up to date before merging
- **Required status checks**:
  - `lint` (API CI/CD)
  - `test` (API CI/CD)
  - `build` (API CI/CD)
  - `security` (API CI/CD)
  - `lint` (Web CI/CD)
  - `type-check` (Web CI/CD)
  - `test` (Web CI/CD)
  - `e2e` (Web CI/CD)
  - `build` (Web CI/CD)
  - `security` (Web CI/CD)
  - `commitlint / Validate Commit Messages`

#### 4. Block Force Pushes

- ✅ Enable
- Prevents force pushes to protected branches

#### 5. Require Linear History

- ✅ Enable
- Enforces a linear commit history (no merge commits)
- Use "Squash and merge" or "Rebase and merge" strategies

#### 6. Require Signed Commits

- ⚠️ Optional (recommended for enhanced security)
- Requires all commits to be signed with GPG/SSH

#### 7. Require Deployments to Succeed

- ⚠️ Optional
- Enable if you have deployment workflows

---

## Ruleset 2: Feature Branches

### Basic Settings

- **Name**: `Feature Branch Standards`
- **Enforcement status**: Active
- **Bypass list**: None
- **Target branches**:
  - `feature/**`
  - `fix/**`
  - `hotfix/**`
  - `refactor/**`
  - `docs/**`
  - `test/**`
  - `chore/**`

### Branch Rules

#### 1. Restrict Deletions

- ❌ Disable
- Allow deletion after merge

#### 2. Require Status Checks to Pass

- ✅ Enable
- ❌ Do NOT require branches to be up to date (more flexible for features)
- **Required status checks**:
  - Same as protected branches

#### 3. Block Force Pushes

- ❌ Disable
- Allow force pushes for cleaning up feature branch history

---

## Ruleset 3: Release Branches

### Basic Settings

- **Name**: `Release Branch Protection`
- **Enforcement status**: Active
- **Bypass list**: Repository administrators only
- **Target branches**:
  - `release/**`

### Branch Rules

#### 1. Restrict Deletions

- ✅ Enable
- Preserve release branch history

#### 2. Require a Pull Request Before Merging

- ✅ Enable
- **Required approvals**: 2 (higher requirement for releases)
- ✅ Dismiss stale pull request approvals when new commits are pushed
- ✅ Require review from Code Owners
- ✅ Require conversation resolution before merging

#### 3. Require Status Checks to Pass

- ✅ Enable
- ✅ Require branches to be up to date before merging
- **Required status checks**: All CI/CD checks

#### 4. Block Force Pushes

- ✅ Enable

#### 5. Require Linear History

- ✅ Enable

---

## Ruleset 4: Tag Protection

### Basic Settings

- **Name**: `Tag Protection`
- **Enforcement status**: Active
- **Bypass list**: Repository administrators only
- **Target tags**:
  - `v*` (e.g., v1.0.0, v2.1.3)

### Tag Rules

#### 1. Restrict Deletions

- ✅ Enable
- Never allow tag deletion

#### 2. Restrict Updates

- ✅ Enable
- Prevent tag modification

#### 3. Require Signed Commits

- ⚠️ Recommended
- Ensure release authenticity

---

## Ruleset 5: Commit Message Standards

### Basic Settings

- **Name**: `Commit Message Validation`
- **Enforcement status**: Active
- **Bypass list**: None
- **Target branches**: `**` (all branches)

### Commit Rules

#### 1. Metadata Restrictions

- ✅ Require commit message to match pattern:
  ```regex
  ^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\(.+\))?: .{1,100}$
  ```
- This enforces Conventional Commits format

---

## Ruleset 6: Branch Naming Standards

### Basic Settings

- **Name**: `Branch Naming Convention`
- **Enforcement status**: Active
- **Bypass list**: None
- **Target branches**: `**` (all branches except protected)

### Branch Rules

#### 1. Restrict Branch Creation

- ✅ Enable branch name pattern matching
- **Allowed patterns**:
  - `master`
  - `develop`
  - `feature/**`
  - `fix/**`
  - `hotfix/**`
  - `release/**`
  - `refactor/**`
  - `docs/**`
  - `test/**`
  - `chore/**`

---

## Additional Repository Settings

### General Settings

Navigate to: **Repository Settings → General**

#### Pull Requests

- ✅ Allow squash merging
  - Default to pull request title
- ✅ Allow rebase merging
- ❌ Disable merge commits (to maintain linear history)
- ✅ Always suggest updating pull request branches
- ✅ Allow auto-merge
- ✅ Automatically delete head branches

#### Merge Button

- Default merge method: **Squash and merge**

### Branch Settings

Navigate to: **Repository Settings → Branches**

#### Default Branch

- Set to: `develop`

---

## Code Owners (Optional but Recommended)

Create `.github/CODEOWNERS` file:

```
# Global owners
* @your-username

# API specific
/apps/api/** @backend-team @your-username

# Web specific
/apps/web/** @frontend-team @your-username

# Infrastructure
/.github/** @devops-team @your-username
/docker/** @devops-team @your-username

# Database
/apps/api/db/** @backend-team @database-team

# Documentation
*.md @documentation-team
/docs/** @documentation-team
```

---

## Monitoring and Compliance

### Repository Insights

Monitor compliance through:

1. **Insights → Pulse**: Track pull requests and commits
2. **Insights → Contributors**: Review contribution patterns
3. **Insights → Network**: Visualize branch structure
4. **Security → Code scanning alerts**: Monitor security issues

### Recommended GitHub Actions

Already implemented in `.github/workflows/`:

- ✅ API CI/CD (`api.yml`)
- ✅ Web CI/CD (`web.yml`)
- ✅ Commit Message Linting (`commit-lint.yml`)

Additional workflows to consider:

- Dependency updates (Dependabot - already configured)
- Security scanning (CodeQL)
- Performance benchmarking
- Deployment workflows

---

## Applying These Rulesets

### Step-by-Step Instructions

1. **Navigate to Rulesets**:

   ```
   GitHub Repository → Settings → Rules → Rulesets
   ```

2. **Create New Ruleset**:
   - Click "New ruleset" → "New branch ruleset"

3. **For Each Ruleset Above**:
   - Enter the name
   - Set enforcement status to "Active"
   - Add bypass permissions (if needed)
   - Add target branches/tags
   - Enable required rules
   - Configure rule parameters
   - Click "Create" or "Save changes"

4. **Test the Rulesets**:
   - Create a test branch
   - Try to push commits
   - Create a test PR
   - Verify rules are enforced

5. **Adjust as Needed**:
   - Monitor developer feedback
   - Adjust rules based on team needs
   - Document any exceptions

---

## Troubleshooting

### Common Issues

**Issue**: CI checks are failing and blocking PRs

- **Solution**: Review the workflow logs and fix issues before merging

**Issue**: Cannot push to protected branch

- **Solution**: Create a pull request instead of pushing directly

**Issue**: Commit message validation failing

- **Solution**: Follow the conventional commits format: `type(scope): message`

**Issue**: Branch name rejected

- **Solution**: Use approved branch name format: `type/ticket-description`

**Issue**: Need to bypass rules in emergency

- **Solution**: Contact repository administrator for bypass permission

---

## Maintenance

### Regular Reviews

- **Monthly**: Review ruleset effectiveness
- **Quarterly**: Update status check requirements
- **Per Release**: Adjust release branch protections
- **As Needed**: Update based on team feedback

### Documentation Updates

Keep this document updated when:

- Adding new rulesets
- Modifying existing rules
- Changing workflow requirements
- Updating team structure

---

## Resources

- [GitHub Rulesets Documentation](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [Git Flow Workflow](https://nvie.com/posts/a-successful-git-branching-model/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)

---

## Summary

These rulesets provide:

- ✅ Code quality enforcement
- ✅ Security best practices
- ✅ Consistent commit history
- ✅ Proper review processes
- ✅ Automated testing requirements
- ✅ Branch naming standards
- ✅ Release management protection

Configure these rulesets to maintain high code quality and streamlined development workflows in the Ryva repository.

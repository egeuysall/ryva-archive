# GitHub Repository Setup Guide

This guide walks you through setting up all the GitHub rulesets and configurations for the Ryva repository.

## 🚀 Quick Setup Checklist

- [ ] Configure GitHub Rulesets
- [ ] Enable Required Status Checks
- [ ] Set Up Code Owners
- [ ] Configure Repository Settings
- [ ] Test the Setup

---

## Step 1: Configure GitHub Rulesets

Navigate to: **Repository → Settings → Rules → Rulesets**

### Ruleset 1: Protected Main Branches

**Create New Branch Ruleset**

1. Click **"New ruleset"** → **"New branch ruleset"**

2. **Basic Settings**:
   - Name: `Protected Main Branches`
   - Enforcement status: **Active**
   - Bypass list: Click "Add bypass" → Select "Repository administrators"

3. **Target branches**:
   - Click "Add target" → "Include by pattern"
   - Add pattern: `master`
   - Click "Add target" → "Include by pattern"
   - Add pattern: `develop`

4. **Rules** (check these boxes):
   - ✅ **Restrict deletions**
   - ✅ **Require a pull request before merging**
     - Required approvals: `1`
     - ✅ Dismiss stale pull request approvals when new commits are pushed
     - ✅ Require review from Code Owners
     - ✅ Require conversation resolution before merging
   - ✅ **Require status checks to pass**
     - ✅ Require branches to be up to date before merging
     - Add status checks (click "Add checks" after CI runs once):
       - `lint` (from API CI/CD)
       - `test` (from API CI/CD)
       - `build` (from API CI/CD)
       - `security` (from API CI/CD)
       - `lint` (from Web CI/CD)
       - `type-check` (from Web CI/CD)
       - `test` (from Web CI/CD)
       - `e2e` (from Web CI/CD)
       - `build` (from Web CI/CD)
       - `security` (from Web CI/CD)
       - `commitlint / Validate Commit Messages`
   - ✅ **Block force pushes**
   - ✅ **Require linear history**

5. Click **"Create"**

### Ruleset 2: Feature Branches

**Create New Branch Ruleset**

1. Click **"New ruleset"** → **"New branch ruleset"**

2. **Basic Settings**:
   - Name: `Feature Branch Standards`
   - Enforcement status: **Active**
   - Bypass list: None

3. **Target branches**:
   - Click "Add target" → "Include by pattern"
   - Add patterns (one at a time):
     - `feature/**`
     - `fix/**`
     - `hotfix/**`
     - `refactor/**`
     - `docs/**`
     - `test/**`
     - `chore/**`

4. **Rules**:
   - ✅ **Require status checks to pass**
     - ❌ Do NOT check "Require branches to be up to date"
     - Add same status checks as Ruleset 1

5. Click **"Create"**

### Ruleset 3: Release Branches

**Create New Branch Ruleset**

1. Click **"New ruleset"** → **"New branch ruleset"**

2. **Basic Settings**:
   - Name: `Release Branch Protection`
   - Enforcement status: **Active**
   - Bypass list: Click "Add bypass" → Select "Repository administrators"

3. **Target branches**:
   - Click "Add target" → "Include by pattern"
   - Add pattern: `release/**`

4. **Rules**:
   - ✅ **Restrict deletions**
   - ✅ **Require a pull request before merging**
     - Required approvals: `2` (higher for releases)
     - ✅ Dismiss stale pull request approvals when new commits are pushed
     - ✅ Require review from Code Owners
     - ✅ Require conversation resolution before merging
   - ✅ **Require status checks to pass**
     - ✅ Require branches to be up to date before merging
     - Add all status checks
   - ✅ **Block force pushes**
   - ✅ **Require linear history**

5. Click **"Create"**

### Ruleset 4: Tag Protection

**Create New Tag Ruleset**

1. Click **"New ruleset"** → **"New tag ruleset"**

2. **Basic Settings**:
   - Name: `Tag Protection`
   - Enforcement status: **Active**
   - Bypass list: Click "Add bypass" → Select "Repository administrators"

3. **Target tags**:
   - Click "Add target" → "Include by pattern"
   - Add pattern: `v*`

4. **Rules**:
   - ✅ **Restrict deletions**
   - ✅ **Restrict updates**

5. Click **"Create"**

---

## Step 2: Configure Repository Settings

Navigate to: **Repository → Settings → General**

### Pull Requests

Scroll to **"Pull Requests"** section:

- ✅ **Allow squash merging**
  - Default message: "Pull request title"
- ✅ **Allow rebase merging**
- ❌ **Allow merge commits** (uncheck to maintain linear history)
- ✅ **Always suggest updating pull request branches**
- ✅ **Allow auto-merge**
- ✅ **Automatically delete head branches**

Click **"Save"** at the bottom

### Branches

Navigate to: **Repository → Settings → Branches**

- **Default branch**: Change to `develop`
  - Click the switch icon next to `master`
  - Select `develop`
  - Click "Update"
  - Confirm the change

---

## Step 3: Verify GitHub Actions

Navigate to: **Repository → Actions**

### Enable GitHub Actions

If not already enabled:

1. Click **"I understand my workflows, go ahead and enable them"**

### Verify Workflows

You should see these workflows:

- ✅ API CI/CD (`.github/workflows/api.yml`)
- ✅ Web CI/CD (`.github/workflows/web.yml`)
- ✅ Commit Message Lint (`.github/workflows/commit-lint.yml`)

---

## Step 4: Set Up Secrets (if needed)

Navigate to: **Repository → Settings → Secrets and variables → Actions**

### Optional Secrets

If you want to enable additional security scanning:

1. **SNYK_TOKEN** (for Snyk security scanning):
   - Click "New repository secret"
   - Name: `SNYK_TOKEN`
   - Value: Your Snyk API token from https://snyk.io
   - Click "Add secret"

2. **CODECOV_TOKEN** (for coverage reports):
   - Click "New repository secret"
   - Name: `CODECOV_TOKEN`
   - Value: Your Codecov token from https://codecov.io
   - Click "Add secret"

---

## Step 5: Test the Setup

### Test 1: Branch Protection

```bash
# Try to push directly to master (should fail)
git checkout master
echo "test" >> test.txt
git add test.txt
git commit -m "test: direct push"
git push origin master
# Expected: ❌ Error - protected branch
```

### Test 2: Commit Message Validation

```bash
# Create a test branch
git checkout develop
git checkout -b test/validation
echo "test" >> test.txt
git add test.txt

# Try invalid commit (should work locally, fail in PR)
git commit -m "invalid commit message"
git push origin test/validation

# Create PR - commit lint will fail
# Then fix the commit:
git commit --amend -m "test: validate commit message format"
git push origin test/validation --force-with-lease
```

### Test 3: CI/CD Pipeline

```bash
# Create a test feature branch
git checkout develop
git pull origin develop
git checkout -b test/ci-pipeline

# Make a small change
echo "// Test CI" >> apps/web/src/app/page.tsx
git add .
git commit -m "test(ci): trigger CI pipeline"
git push origin test/ci-pipeline

# Create PR and watch CI run
```

### Test 4: PR Requirements

1. Create a test PR
2. Verify these checks appear:
   - ✅ Commit message validation
   - ✅ API linting
   - ✅ API tests
   - ✅ API build
   - ✅ Web linting
   - ✅ Web type-check
   - ✅ Web tests
   - ✅ Web build
3. Try to merge without approval (should be blocked)
4. Get approval and merge

---

## Step 6: Cleanup Test

After verifying everything works:

```bash
# Delete test branches
git branch -D test/validation test/ci-pipeline
git push origin --delete test/validation test/ci-pipeline
```

---

## Verification Checklist

After setup, verify:

- [ ] Cannot push directly to `master` or `develop`
- [ ] PRs require at least 1 approval
- [ ] All CI checks must pass before merge
- [ ] Commit messages are validated
- [ ] Invalid branch names are rejected
- [ ] Tags cannot be deleted
- [ ] Force pushes are blocked on protected branches
- [ ] Auto-delete of merged branches works
- [ ] Code owners are automatically assigned

---

## Troubleshooting

### Issue: Status checks not appearing

**Solution**:

1. Push a commit to trigger workflows
2. Wait for workflows to complete
3. Then add status checks to ruleset

### Issue: Cannot add status checks to ruleset

**Solution**:
Status checks only appear after they've run at least once. Create a test PR to trigger all workflows first.

### Issue: Commit lint failing on valid commits

**Solution**:
Check your commit message format:

```
type(scope): subject
```

Valid types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert

### Issue: CI workflows not running

**Solution**:

1. Check `.github/workflows/` files exist
2. Verify GitHub Actions is enabled
3. Check workflow file syntax (YAML)
4. Review Actions tab for error messages

### Issue: CODEOWNERS not working

**Solution**:

1. Verify file is at `.github/CODEOWNERS`
2. Ensure usernames are correct (with @)
3. Re-enable "Require review from Code Owners" in ruleset

---

## Additional Configuration

### Enable Dependabot Alerts

Navigate to: **Repository → Settings → Security → Code security and analysis**

Enable:

- ✅ Dependency graph
- ✅ Dependabot alerts
- ✅ Dependabot security updates

### Enable Secret Scanning

Navigate to: **Repository → Settings → Security → Code security and analysis**

Enable:

- ✅ Secret scanning
- ✅ Push protection

### Enable Code Scanning

Navigate to: **Repository → Settings → Security → Code security and analysis**

- Click "Set up" for CodeQL analysis
- Choose default configuration
- Click "Enable CodeQL"

---

## Maintenance

### Regular Tasks

**Weekly**:

- Review Dependabot PRs
- Check CI/CD performance
- Monitor failed workflows

**Monthly**:

- Review ruleset effectiveness
- Update status check requirements
- Review and update CODEOWNERS

**Quarterly**:

- Audit security settings
- Review branch protection rules
- Update documentation

### Updating Rulesets

To modify a ruleset:

1. Navigate to **Settings → Rules → Rulesets**
2. Click on the ruleset name
3. Click "Edit"
4. Make changes
5. Click "Save changes"

---

## Resources

- [GitHub Rulesets Documentation](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [Semantic Versioning](https://semver.org/)

---

## Summary

You've successfully set up:

✅ **4 GitHub Rulesets**:

- Protected main branches (master, develop)
- Feature branch standards
- Release branch protection
- Tag protection

✅ **3 CI/CD Workflows**:

- API CI/CD (lint, test, build, security)
- Web CI/CD (lint, type-check, test, e2e, build, security)
- Commit message validation

✅ **Repository Settings**:

- PR merge strategies
- Auto-delete merged branches
- Default branch (develop)

✅ **Documentation**:

- CONTRIBUTING.md
- WORKFLOW.md
- RULESETS.md
- CODEOWNERS
- PR template

Your repository is now production-ready with:

- 🔒 Strong branch protection
- 🤖 Automated quality checks
- 📝 Enforced standards
- 👥 Code review requirements
- 🚀 CI/CD automation

Happy coding! 🎉

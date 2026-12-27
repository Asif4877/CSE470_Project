# How to push this work to the team GitHub repository

Repository: `https://github.com/Asif4877/CSE470_Project` (you are a collaborator with write access, so you push a **branch** and open a **Pull Request** into `main`; do not push straight to `main`).

## 0. One-time checks
```
git --version
git config user.name
git config user.email
```
If name/e-mail are empty: `git config --global user.name "Your Name"` and `git config --global user.email "you@example.com"` (use the e-mail linked to your GitHub account).

## 1. Update your clone and create a branch
Open a terminal in **your own clone** of the repository (the folder that contains `.git`):
```
git checkout main
git pull origin main
git checkout -b feature/recruiter-admin-portal
```

## 2. Copy the new code into your clone
Unzip `CSE470_Project_updated.zip` and copy its contents (`backend`, `supabase`, `docs`, `.gitattributes`, `README.md`) **over** the same folders in your clone, choosing "Replace" when asked. The zip has no `.git` folder, so your history and remotes are untouched. Keep your own `backend/.env` (never commit it; `.gitignore` already ignores it).

If your teammates changed the same files on `main` meanwhile, copy carefully: files I changed in existing code are listed in section 5.

## 3. Check before committing
```
cd backend
go mod tidy
go build ./...
go vet ./...
go test ./...
cd ..
git status
```
`git status` may list many existing files as "modified" only because of line endings (the project now has a `.gitattributes` that stores everything with LF). `git diff --stat` shows the real changes. Real content changes should be confined to the files in section 5.

## 4. Commit
Easiest (one commit):
```
git add -A
git status          # make sure no .env or secret file is listed
git commit -m "feat: add recruiter, admin, moderation, notification and interview modules"
```
Or, for a readable history, several commits (each message may be adapted; only the final state is guaranteed to build):
```
git add .gitattributes supabase backend/web/static/js/auth.js backend/web/templates/pages/register.html backend/web/templates/pages/home.html backend/web/static/css/theme.css backend/internal/middleware/auth.go
git commit -m "feat: role choice at sign-up, admin seed script and migrations"

git add backend/cmd backend/go.mod backend/internal/apperrors backend/internal/repositories/db.go backend/internal/repositories/membership_repository.go backend/internal/repositories/notification_repository.go backend/internal/models/notification.go backend/internal/services/common.go backend/internal/services/notification_service.go backend/internal/controllers/common.go backend/internal/controllers/notification_controller.go backend/internal/routes/notification_routes.go backend/web/static/js/portal.js backend/web/static/css/portal.css backend/web/static/js/notifications.js backend/web/templates/pages/notifications.html
git commit -m "feat: module wiring, shared helpers and notification center"

git add backend/internal/*/company* backend/internal/*/vacancy* backend/web/static/js/recruiter-company.js backend/web/static/js/admin-companies.js backend/web/static/js/recruiter-job*.js backend/web/templates/pages/recruiter-company.html backend/web/templates/pages/admin-companies.html backend/web/templates/pages/recruiter-job*.html backend/internal/models/job.go backend/internal/repositories/job_repository.go backend/web/static/js/jobs.js backend/web/templates/pages/jobs.html
git commit -m "feat: company profile, verification and vacancy lifecycle"

git add backend/internal/*/recruiter_application* backend/internal/*/analytics* backend/internal/*/moderation* backend/internal/*/*_routes.go backend/web/static/js/recruiter-applicants.js backend/web/static/js/recruiter-analytics.js backend/web/static/js/admin-reports.js backend/web/static/js/job-report.js backend/web/templates/pages/recruiter-applicants.html backend/web/templates/pages/recruiter-analytics.html backend/web/templates/pages/admin-reports.html
git commit -m "feat: applicant management, status workflow, analytics and job moderation"

git add -A
git commit -m "feat: interview scheduling and WebRTC video interviews; project documentation"
```
(On Windows PowerShell, wildcards such as `backend/internal/*/company*` are expanded by Git itself, so the commands work as written. If a `git add` complains about a pattern, use `git add -A` for that step.)

## 5. Existing files that were modified (review these in the PR)
`backend/cmd/api/main.go`, `backend/go.mod`, `backend/internal/middleware/auth.go` (WebSocket token), `backend/internal/models/job.go`, `backend/internal/repositories/job_repository.go` (`SearchPublished` now also returns requirements and salary), `backend/web/static/js/auth.js`, `backend/web/static/js/jobs.js`, `backend/web/static/css/theme.css`, `backend/web/templates/pages/{home,jobs,register}.html`, `README.md`. Everything else is new.

## 6. Push and open the Pull Request
```
git push -u origin feature/recruiter-admin-portal
```
GitHub prints a link, or go to the repository -> **Compare & pull request** -> base `main`, compare `feature/recruiter-admin-portal` -> describe the change -> **Create pull request**. Ask a teammate to review, then **Merge**.
If Git asks you to log in, sign in with the browser prompt or use a Personal Access Token as the password.

## 7. Afterwards
```
git checkout main
git pull origin main
```
Teammates run `git pull` and then apply the two SQL migrations (see `docs/SETUP.md`) if they use their own Supabase project.

## 8. Common problems
* **"rejected - non-fast-forward"**: someone pushed first. `git pull --rebase origin main`, fix conflicts (`git status` lists them), `git add <files>`, `git rebase --continue`, then push again.
* **Wrong files committed**: before pushing, `git reset --soft HEAD~1` undoes the last commit and keeps your files.
* **Accidentally staged `.env`**: `git restore --staged backend/.env`.
* **Do not** use `git push --force` on a shared branch.

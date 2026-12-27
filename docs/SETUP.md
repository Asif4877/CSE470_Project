# Setup

## 1. Database (Supabase SQL editor)
Migrations 000001-000004 are already applied in your project. Apply **in order**:
1. `supabase/migrations/000005_roles_and_resume_access.sql` - recruiter role at sign-up, recruiter access to submitted résumés.
2. `supabase/migrations/000006_job_requirements.sql` - adds the `requirements` column to `jobs`.

## 2. Administrator account
Register normally (the form only offers Candidate / Recruiter), then edit the e-mail at the top of `supabase/seed/create_admin.sql` and run it in the SQL editor. The user becomes admin and is redirected to `/admin/companies` after login.

## 3. Run
```
cd backend
go mod tidy
go build ./... && go vet ./... && go test ./...
go run ./cmd/api
```
No new environment variables are needed. Camera/microphone access needs `http://localhost` or `https`.

## 4. Quick manual test
1. Register a recruiter -> create the company -> create a vacancy (draft). Publishing is refused until the company is verified.
2. Log in as the admin -> `/admin/companies` -> approve. Publish the vacancy (deadline in the future).
3. Register a candidate -> apply. As recruiter: `/recruiter/applicants` -> shortlist.
4. Recruiter: `/recruiter/interviews` -> offer a slot. Candidate: `/candidate/interviews` -> choose it. Within the join window both open the room.
5. Candidate: Report a vacancy. Admin: `/admin/reports` -> hide/restore.

## 5. `supabase/testing/00_supabase_stub.sql`
LOCAL TEST ONLY (stand-ins for Supabase's `auth`/`storage` schemas for plain PostgreSQL). **Never run it on Supabase.**


## Sample vacancies (optional)

To fill the portal with demo jobs, register a recruiter account, set the e-mail at the top of `supabase/seed/a_seed_recruiter_jobs.sql`, and run it in the Supabase SQL editor. It creates (or reuses) the recruiter's company, marks it verified, and adds 10 vacancies (published, draft, closed, archived) with skills and screening questions. It is safe to run again.

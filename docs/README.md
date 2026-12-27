# Job and Internship Recruitment Portal - Documentation

Stack: **Go + Gin**, **HTML / CSS / JavaScript** (server-rendered pages, vanilla JS), **Supabase PostgreSQL** (plus Supabase Auth and Storage). No MERN components are used.

| Document | Contents |
|---|---|
| [MVC_ARCHITECTURE.md](MVC_ARCHITECTURE.md) | Which file is a Model / View / Controller (and Service / Repository) and why |
| [FEATURES_AND_API.md](FEATURES_AND_API.md) | Every assignment feature mapped to pages, endpoints and rules |
| [THIRD_PARTY.md](THIRD_PARTY.md) | Third-party packages, services and APIs, purpose and licence |
| [SETUP.md](SETUP.md) | Database migrations, admin account, running and testing |
| [GIT_PUSH_GUIDE.md](GIT_PUSH_GUIDE.md) | How to push this work to the team repository |
| [DATABASE_DESIGN.md](DATABASE_DESIGN.md) | Database design (existing file) |

## Roles
* **Candidate** - profile, résumés, search, saved jobs, applications, tracking, reporting, interviews.
* **Recruiter** - company profile, vacancies, applicants, status workflow, analytics, interviews. Chosen at sign-up.
* **Administrator** - company verification and job moderation. Created with `supabase/seed/create_admin.sql` (never through the sign-up form).

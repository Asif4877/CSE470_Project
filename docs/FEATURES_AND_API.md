# Features, pages and API

Pages are HTML; all data comes from `/api/v1/...` with `Authorization: Bearer <Supabase access token>`.

## Candidate side (already implemented, unchanged apart from small additions)
Profile, résumé upload, job listing/search/filters, saved jobs, application submission and validation, application tracking, recommendations. **Additions:** the job card shows compensation and requirements, and a **Report** button (see moderation).

## Company profile (feature 9) - `/recruiter/company`
`GET/POST/PUT /api/v1/recruiter/company`, `POST /api/v1/recruiter/company/verification-request`. Name, description, industry, website, location; shows verification status. Only the company owner edits the profile and requests verification.

## Company verification (admin) - `/admin/companies`
`GET /api/v1/admin/companies`, `GET /:companyID`, `POST /:companyID/verification` (`approve` or `reject`; a reason is required to reject). Decisions are stored with reviewer and time; the company's members are notified.

## Vacancy creation, editing, lifecycle, dashboard (features 6, 10) - `/recruiter/jobs`, `/recruiter/jobs/new`, `/recruiter/jobs/:jobID/edit`
`GET|POST /api/v1/recruiter/jobs`, `GET|PUT /:jobID`, `POST /:jobID/status`.
* Lifecycle: Draft -> Published -> Closed -> Archived (no skipping, no reopening).
* Publishing needs a **verified** company, a visible job and a future deadline.
* Published jobs whose deadline has passed are **closed automatically** (background worker, checks every minute; the database also refuses applications after the deadline).
* Dashboard: status, deadline, application count, filters (status, title, deadline range).

## Screening questions
`GET|PUT /api/v1/recruiter/jobs/:jobID/screening-questions` (max 15; locked after the first application arrives). Candidates answer them while applying (existing feature); recruiters see the answers in the applicant view.

## Applicant management and status workflow (features 7, 14) - `/recruiter/applicants`
`GET /api/v1/recruiter/applications` (filters: `job_id, status, submitted_from, submitted_to, q, sort, page`), `GET /:applicationID` (résumé info, education, experience, skills, answers, history), `GET /:applicationID/resume` (5-minute signed link), `POST /:applicationID/status`, `POST /bulk-status` (1-100 applications, all-or-nothing on ownership).
Stages: Submitted, Under Review, Shortlisted, Rejected. Every change is recorded by a database trigger with actor, source and timestamp, an optional note, and the candidate is notified; the candidate sees the history on the tracking page.

## Recruitment analytics - `/recruiter/analytics`
`GET /api/v1/recruiter/analytics?job_id=` - totals, per-stage counts, per-vacancy table (including vacancies with no applications), 30-day daily counts, shortlist rate. Calculated by SQL from real rows.

## Suspicious job reporting and moderation - `/admin/reports`
Candidate: `POST /api/v1/candidate/jobs/:jobID/report` (reason 3-200 chars; one active report per candidate and vacancy, also enforced by a unique index), `GET /api/v1/candidate/reports`.
Admin: `GET /api/v1/admin/reports?status=pending|dismissed|job_hidden|all`, `POST /reports/:reportID/dismiss`, `POST /reports/:reportID/hide-job` (reason required), `GET /jobs/hidden`, `POST /jobs/:jobID/restore`, `GET /jobs/:jobID/moderation-history`. Hidden vacancies disappear from search and cannot receive applications; every decision is kept in `job_moderation_actions`; the company is notified.

## Notification center - `/notifications`
`GET /api/v1/notifications`, `GET /unread-count`, `POST /read-all`, `POST /:notificationID/read`. Notifications are created for status changes, verification decisions, moderation decisions and interview events, each linking to the relevant page.

## Interviews and video (feature 8) - `/recruiter/interviews`, `/candidate/interviews`, `/interviews/:interviewID/room`
Recruiter: `POST|GET /api/v1/recruiter/jobs/:jobID/interview-slots`, `DELETE /api/v1/recruiter/interview-slots/:slotID`, `GET /api/v1/recruiter/interviews`, `PUT /interviews/:interviewID/notes`, `POST /interviews/:interviewID/cancel`.
Candidate: `GET /api/v1/candidate/interviews`, `POST /interviews/book`, `POST /interviews/:interviewID/cancel`.
Shared: `GET /api/v1/interviews/:interviewID`, WebSocket `GET /ws/interviews/:interviewID?access_token=...`.
Rules: 1-20 slots per request, in the future, 10-240 minutes, no overlap with the recruiter's other open slots; only **shortlisted** candidates see slots; booking is race-safe (a slot can be booked once); notes/results only after the start time; the video room is open from 10 minutes before the start to 30 minutes after the end, for the two participants only. Interviews never change the application status.

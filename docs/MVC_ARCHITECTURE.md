# MVC architecture

Request flow: **View (HTML + JS) -> Route -> Controller -> Service -> Repository -> Supabase PostgreSQL**, and back.

| MVC role | Layer in this project | Responsibility | Never contains |
|---|---|---|---|
| **Model** | `internal/models/*.go` | Data shapes (structs, constants, small pure helpers such as `IsRecruiterStage`) | HTTP, SQL |
| **Model** (data logic) | `internal/repositories/*.go` | All SQL, transactions, DB error translation | HTTP, validation rules |
| **Model** (business logic) | `internal/services/*.go` | Business rules: validation, lifecycle and workflow rules, notifications, who may do what | `gin` types, SQL |
| **Controller** | `internal/controllers/*.go` | Reads the request (path, query, JSON), calls one service method, writes the response; renders the page template | Business rules, SQL |
| **View** | `web/templates/pages/*.html`, `web/static/js/*.js`, `web/static/css/*.css` | Presentation and user interaction. JS only calls the API and renders what comes back | Rules (the backend enforces every rule; the UI only offers sensible buttons) |
| Routing | `internal/routes/*.go` | URL -> controller method, role guards | Logic |
| Wiring | `cmd/api/modules.go`, `cmd/api/wiring_*.go` | Builds repository -> service -> controller for each feature | Logic |

Cross-cutting: `internal/middleware` (authentication, role guard), `internal/apperrors` (error kinds -> HTTP status), `internal/storage` (Supabase Storage client), `internal/realtime` (WebRTC signalling hub).

## Feature modules (each is one vertical slice)

| Feature | Model(s) | Repository | Service | Controller | Views |
|---|---|---|---|---|---|
| Notifications | `notification.go` | `notification_repository.go` | `notification_service.go` | `notification_controller.go` | `notifications.html`, `notifications.js` |
| Company profile + verification | `company.go` | `company_repository.go`, `membership_repository.go` | `company_service.go` | `company_controller.go` | `recruiter-company.html`, `admin-companies.html` (+ js) |
| Vacancies, lifecycle, screening questions, dashboard | `vacancy.go` | `vacancy_repository.go` | `vacancy_service.go` | `vacancy_controller.go` | `recruiter-jobs.html`, `recruiter-job-form.html` (+ js) |
| Applicants, status workflow, analytics | `recruiter_application.go`, `analytics.go` | `recruiter_application_repository.go`, `analytics_repository.go` | `recruiter_application_service.go` (applicants + analytics) | `recruiter_application_controller.go` | `recruiter-applicants.html`, `recruiter-analytics.html` (+ js) |
| Reporting + moderation | `moderation.go` | `moderation_repository.go` | `moderation_service.go` | `moderation_controller.go` | `admin-reports.html`, `job-report.js` (report dialog on the job list) |
| Interviews + video | `interview.go` | `interview_repository.go` | `interview_service.go` | `interview_controller.go`, `interview_signaling_controller.go` | `recruiter-interviews.html`, `candidate-interviews.html`, `interview-room.html` (+ js) |

## Why code sits where it does (viva answers)
* *Why is the 30-minute/10-minute video join window in a service?* It is a business rule (`interviewCanJoin`), so it is unit-tested without HTTP or a database, and both the controller (room info) and the WebSocket controller reuse it.
* *Why SQL only in repositories?* Changing a query never touches a rule, and services can be tested with a fake repository (see `*_service_test.go`).
* *Why is the view logic-free?* The JavaScript only sends requests and renders results. For example, the status buttons call `POST .../status`; the backend decides whether the move is allowed and records the history.
* *Where is the "only verified companies publish" rule?* `VacancyService` (rule) and a database trigger (second line of defence).
* *Where do audit records come from?* Repositories set `app.actor_id` / `app.change_source` for the transaction; database triggers write `application_status_history` and `job_status_history` with timestamps.
* *Why a signalling hub?* WebRTC media goes browser-to-browser; Go only relays offer/answer/ICE messages. `realtime.Hub` knows nothing about HTTP, `InterviewSignalingController` adapts it to WebSockets.

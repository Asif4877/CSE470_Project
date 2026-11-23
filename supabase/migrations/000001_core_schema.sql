-- Recruitment Portal - core PostgreSQL schema
-- Intended for a Supabase PostgreSQL project.
-- Run this migration once, after creating the Supabase project.

BEGIN;

-- -----------------------------------------------------------------------------
-- 1. ENUM TYPES
-- -----------------------------------------------------------------------------

CREATE TYPE public.app_role AS ENUM ('candidate', 'recruiter', 'admin');
CREATE TYPE public.account_status AS ENUM ('active', 'suspended', 'deactivated');
CREATE TYPE public.company_verification_status AS ENUM ('unverified', 'pending', 'verified', 'rejected');
CREATE TYPE public.verification_request_status AS ENUM ('pending', 'approved', 'rejected');
CREATE TYPE public.company_member_role AS ENUM ('owner', 'admin', 'recruiter', 'hiring_manager');
CREATE TYPE public.company_member_status AS ENUM ('invited', 'active', 'suspended');
CREATE TYPE public.employment_type AS ENUM ('internship', 'full_time', 'part_time', 'contract', 'temporary');
CREATE TYPE public.workplace_type AS ENUM ('onsite', 'hybrid', 'remote');
CREATE TYPE public.job_status AS ENUM ('draft', 'published', 'closed', 'archived');
CREATE TYPE public.job_moderation_status AS ENUM ('visible', 'hidden');
CREATE TYPE public.question_type AS ENUM ('short_text', 'long_text', 'yes_no', 'single_choice', 'multiple_choice', 'number');
CREATE TYPE public.application_status AS ENUM ('submitted', 'under_review', 'shortlisted', 'interview', 'offered', 'hired', 'rejected', 'withdrawn');
CREATE TYPE public.status_change_source AS ENUM ('candidate', 'recruiter', 'admin', 'system');
CREATE TYPE public.interview_mode AS ENUM ('video', 'in_person', 'phone');
CREATE TYPE public.interview_slot_status AS ENUM ('open', 'cancelled');
CREATE TYPE public.interview_status AS ENUM ('scheduled', 'completed', 'cancelled', 'no_show');
CREATE TYPE public.conversation_participant_role AS ENUM ('candidate', 'recruiter');
CREATE TYPE public.notification_type AS ENUM ('application_status', 'interview_invitation', 'new_message', 'job_recommendation', 'company_verification', 'job_moderation', 'system');
CREATE TYPE public.job_report_status AS ENUM ('pending', 'dismissed', 'job_hidden');
CREATE TYPE public.moderation_action_type AS ENUM ('hide_job', 'restore_job', 'dismiss_report');

-- -----------------------------------------------------------------------------
-- 2. IDENTITY, PROFILES, ROLES AND SHARED LOOKUP DATA
-- -----------------------------------------------------------------------------

-- Supabase Auth owns credentials and authentication identities.
-- This table stores application-specific profile information only.
CREATE TABLE public.profiles (
    id UUID PRIMARY KEY REFERENCES auth.users(id) ON DELETE CASCADE,
    full_name TEXT,
    phone TEXT,
    avatar_storage_path TEXT,
    account_status public.account_status NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- A user can hold more than one role. Admin roles must only be assigned by a
-- trusted administrative process, never from an unrestricted public signup form.
CREATE TABLE public.user_roles (
    user_id UUID NOT NULL REFERENCES public.profiles(id) ON DELETE CASCADE,
    role public.app_role NOT NULL,
    granted_by UUID REFERENCES public.profiles(id) ON DELETE SET NULL,
    granted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role)
);

CREATE TABLE public.departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- -----------------------------------------------------------------------------
-- 3. CANDIDATE PROFILE
-- -----------------------------------------------------------------------------

CREATE TABLE public.candidate_profiles (
    user_id UUID PRIMARY KEY REFERENCES public.profiles(id) ON DELETE CASCADE,
    headline TEXT,
    summary TEXT,
    department_id UUID REFERENCES public.departments(id) ON DELETE SET NULL,
    graduation_year SMALLINT CHECK (graduation_year IS NULL OR graduation_year BETWEEN 1900 AND 2200),
    city TEXT,
    country TEXT,
    years_experience NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (years_experience >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE public.candidate_educations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE CASCADE,
    institution TEXT NOT NULL,
    degree TEXT,
    field_of_study TEXT,
    department_id UUID REFERENCES public.departments(id) ON DELETE SET NULL,
    start_date DATE,
    end_date DATE,
    graduation_year SMALLINT CHECK (graduation_year IS NULL OR graduation_year BETWEEN 1900 AND 2200),
    grade TEXT,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (start_date IS NULL OR end_date IS NULL OR end_date >= start_date)
);

CREATE TABLE public.candidate_experiences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE CASCADE,
    organization_name TEXT NOT NULL,
    job_title TEXT NOT NULL,
    employment_type TEXT,
    city TEXT,
    country TEXT,
    start_date DATE,
    end_date DATE,
    is_current BOOLEAN NOT NULL DEFAULT false,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (start_date IS NULL OR end_date IS NULL OR end_date >= start_date),
    CHECK (NOT is_current OR end_date IS NULL)
);

CREATE TABLE public.skills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    category TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX skills_name_ci_uidx ON public.skills (lower(name));

CREATE TABLE public.candidate_skills (
    candidate_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE CASCADE,
    skill_id UUID NOT NULL REFERENCES public.skills(id) ON DELETE RESTRICT,
    proficiency_level TEXT CHECK (proficiency_level IS NULL OR proficiency_level IN ('beginner', 'intermediate', 'advanced', 'expert')),
    years_experience NUMERIC(5,2) CHECK (years_experience IS NULL OR years_experience >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (candidate_id, skill_id)
);

CREATE TABLE public.candidate_portfolio_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- The PDF itself is stored in Supabase Storage. This table stores its metadata.
CREATE TABLE public.candidate_resumes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE CASCADE,
    storage_bucket TEXT NOT NULL DEFAULT 'resumes',
    storage_path TEXT NOT NULL UNIQUE,
    original_filename TEXT NOT NULL,
    mime_type TEXT NOT NULL DEFAULT 'application/pdf' CHECK (mime_type = 'application/pdf'),
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 10485760),
    is_default BOOLEAN NOT NULL DEFAULT false,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (id, candidate_id)
);
CREATE UNIQUE INDEX candidate_one_default_resume_uidx
    ON public.candidate_resumes(candidate_id)
    WHERE is_default = true AND archived_at IS NULL;
CREATE INDEX candidate_resumes_candidate_idx ON public.candidate_resumes(candidate_id);
CREATE INDEX candidate_skills_skill_idx ON public.candidate_skills(skill_id, candidate_id);

-- -----------------------------------------------------------------------------
-- 4. COMPANIES, RECRUITER MEMBERSHIPS AND VERIFICATION
-- -----------------------------------------------------------------------------

CREATE TABLE public.companies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT,
    industry TEXT,
    website TEXT,
    city TEXT,
    country TEXT,
    verification_status public.company_verification_status NOT NULL DEFAULT 'unverified',
    created_by UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE public.company_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES public.companies(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES public.profiles(id) ON DELETE CASCADE,
    role public.company_member_role NOT NULL DEFAULT 'recruiter',
    status public.company_member_status NOT NULL DEFAULT 'active',
    invited_by UUID REFERENCES public.profiles(id) ON DELETE SET NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (company_id, user_id)
);

CREATE TABLE public.company_verification_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES public.companies(id) ON DELETE CASCADE,
    submitted_by UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    status public.verification_request_status NOT NULL DEFAULT 'pending',
    submission_note TEXT,
    rejection_reason TEXT,
    reviewed_by UUID REFERENCES public.profiles(id) ON DELETE SET NULL,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_at TIMESTAMPTZ,
    CHECK (status <> 'rejected' OR length(trim(coalesce(rejection_reason, ''))) > 0),
    CHECK (status = 'pending' OR reviewed_at IS NOT NULL)
);
CREATE UNIQUE INDEX one_pending_company_verification_uidx
    ON public.company_verification_requests(company_id)
    WHERE status = 'pending';
CREATE INDEX company_verification_requests_status_idx
    ON public.company_verification_requests(status, submitted_at);

CREATE TABLE public.company_verification_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    verification_request_id UUID NOT NULL REFERENCES public.company_verification_requests(id) ON DELETE CASCADE,
    storage_bucket TEXT NOT NULL DEFAULT 'company-verification',
    storage_path TEXT NOT NULL UNIQUE,
    original_filename TEXT NOT NULL,
    mime_type TEXT,
    size_bytes BIGINT CHECK (size_bytes IS NULL OR size_bytes > 0),
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- -----------------------------------------------------------------------------
-- 5. JOBS, SKILLS AND SCREENING QUESTIONS
-- -----------------------------------------------------------------------------

CREATE TABLE public.jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES public.companies(id) ON DELETE RESTRICT,
    created_by UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    department_id UUID REFERENCES public.departments(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    employment_type public.employment_type NOT NULL,
    workplace_type public.workplace_type NOT NULL DEFAULT 'onsite',
    city TEXT,
    country TEXT,
    salary_min NUMERIC(12,2),
    salary_max NUMERIC(12,2),
    salary_currency CHAR(3),
    application_deadline TIMESTAMPTZ NOT NULL,
    eligible_graduation_year_from SMALLINT,
    eligible_graduation_year_to SMALLINT,
    status public.job_status NOT NULL DEFAULT 'draft',
    moderation_status public.job_moderation_status NOT NULL DEFAULT 'visible',
    published_at TIMESTAMPTZ,
    closed_at TIMESTAMPTZ,
    archived_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (salary_min IS NULL OR salary_min >= 0),
    CHECK (salary_max IS NULL OR salary_max >= 0),
    CHECK (salary_min IS NULL OR salary_max IS NULL OR salary_max >= salary_min),
    CHECK (eligible_graduation_year_from IS NULL OR eligible_graduation_year_from BETWEEN 1900 AND 2200),
    CHECK (eligible_graduation_year_to IS NULL OR eligible_graduation_year_to BETWEEN 1900 AND 2200),
    CHECK (eligible_graduation_year_from IS NULL OR eligible_graduation_year_to IS NULL OR eligible_graduation_year_to >= eligible_graduation_year_from),
    UNIQUE (id, company_id)
);
CREATE INDEX jobs_company_status_idx ON public.jobs(company_id, status);
CREATE INDEX jobs_search_status_deadline_idx ON public.jobs(status, moderation_status, application_deadline);
CREATE INDEX jobs_department_idx ON public.jobs(department_id);
CREATE INDEX jobs_location_idx ON public.jobs(country, city);
CREATE INDEX jobs_eligible_graduation_year_idx ON public.jobs(eligible_graduation_year_from, eligible_graduation_year_to);
CREATE INDEX jobs_search_fts_idx ON public.jobs USING GIN (to_tsvector('english', coalesce(title, '') || ' ' || coalesce(description, '')));

CREATE TABLE public.job_skills (
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE CASCADE,
    skill_id UUID NOT NULL REFERENCES public.skills(id) ON DELETE RESTRICT,
    is_required BOOLEAN NOT NULL DEFAULT true,
    match_weight NUMERIC(5,4) NOT NULL DEFAULT 1.0 CHECK (match_weight >= 0 AND match_weight <= 1),
    PRIMARY KEY (job_id, skill_id)
);
CREATE INDEX job_skills_skill_idx ON public.job_skills(skill_id, job_id);

CREATE TABLE public.job_screening_questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE CASCADE,
    question_text TEXT NOT NULL,
    question_type public.question_type NOT NULL DEFAULT 'short_text',
    options JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_required BOOLEAN NOT NULL DEFAULT true,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (jsonb_typeof(options) = 'array'),
    CHECK (question_type NOT IN ('single_choice', 'multiple_choice') OR jsonb_array_length(options) > 0),
    UNIQUE (id, job_id)
);
CREATE INDEX job_screening_questions_job_order_idx
    ON public.job_screening_questions(job_id, display_order);

-- -----------------------------------------------------------------------------
-- 6. APPLICATIONS, ANSWERS, STATUS HISTORY, SAVED JOBS AND RECOMMENDATIONS
-- -----------------------------------------------------------------------------

CREATE TABLE public.applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE RESTRICT,
    candidate_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE RESTRICT,
    resume_id UUID NOT NULL,
    status public.application_status NOT NULL DEFAULT 'submitted',
    cover_letter TEXT,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (job_id, candidate_id),
    UNIQUE (id, job_id),
    FOREIGN KEY (resume_id, candidate_id)
        REFERENCES public.candidate_resumes(id, candidate_id)
        ON DELETE RESTRICT
);
CREATE INDEX applications_candidate_submitted_idx ON public.applications(candidate_id, submitted_at DESC);
CREATE INDEX applications_job_status_idx ON public.applications(job_id, status, submitted_at DESC);

CREATE TABLE public.application_screening_answers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL,
    job_id UUID NOT NULL,
    question_id UUID NOT NULL,
    answer_text TEXT,
    answer_json JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (application_id, question_id),
    FOREIGN KEY (application_id, job_id)
        REFERENCES public.applications(id, job_id) ON DELETE CASCADE,
    FOREIGN KEY (question_id, job_id)
        REFERENCES public.job_screening_questions(id, job_id) ON DELETE RESTRICT,
    CHECK (answer_text IS NOT NULL OR answer_json IS NOT NULL)
);
CREATE INDEX application_answers_application_idx
    ON public.application_screening_answers(application_id);

CREATE TABLE public.application_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES public.applications(id) ON DELETE CASCADE,
    previous_status public.application_status,
    new_status public.application_status NOT NULL,
    changed_by UUID REFERENCES public.profiles(id) ON DELETE SET NULL,
    change_source public.status_change_source NOT NULL DEFAULT 'system',
    note TEXT,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX application_status_history_application_time_idx
    ON public.application_status_history(application_id, changed_at);

CREATE TABLE public.saved_jobs (
    candidate_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE CASCADE,
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE CASCADE,
    saved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (candidate_id, job_id)
);
CREATE INDEX saved_jobs_job_idx ON public.saved_jobs(job_id);

-- Recommendation scores are generated by Go from candidate skills, department,
-- graduation year and application history. This table caches scores/explanations.
CREATE TABLE public.job_recommendations (
    candidate_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE CASCADE,
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE CASCADE,
    match_percentage NUMERIC(5,2) NOT NULL CHECK (match_percentage BETWEEN 0 AND 100),
    explanation JSONB NOT NULL DEFAULT '{}'::jsonb,
    algorithm_version TEXT,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ,
    PRIMARY KEY (candidate_id, job_id),
    CHECK (jsonb_typeof(explanation) = 'object')
);
CREATE INDEX job_recommendations_candidate_score_idx
    ON public.job_recommendations(candidate_id, match_percentage DESC);

-- -----------------------------------------------------------------------------
-- 7. INTERVIEW SLOTS AND BOOKINGS
-- -----------------------------------------------------------------------------

CREATE TABLE public.interview_slots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE CASCADE,
    created_by UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    mode public.interview_mode NOT NULL DEFAULT 'video',
    location_or_instructions TEXT,
    status public.interview_slot_status NOT NULL DEFAULT 'open',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at),
    UNIQUE (id, job_id)
);
CREATE INDEX interview_slots_job_start_idx ON public.interview_slots(job_id, starts_at);

CREATE TABLE public.interviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL,
    application_id UUID NOT NULL,
    slot_id UUID NOT NULL,
    scheduled_by UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    status public.interview_status NOT NULL DEFAULT 'scheduled',
    video_provider TEXT,
    video_room_id TEXT,
    recruiter_notes TEXT,
    outcome TEXT,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (application_id, job_id)
        REFERENCES public.applications(id, job_id) ON DELETE CASCADE,
    FOREIGN KEY (slot_id, job_id)
        REFERENCES public.interview_slots(id, job_id) ON DELETE RESTRICT,
    UNIQUE (slot_id)
);
CREATE INDEX interviews_application_idx ON public.interviews(application_id, created_at DESC);

-- -----------------------------------------------------------------------------
-- 8. RECRUITER-CANDIDATE CHAT AND NOTIFICATIONS
-- -----------------------------------------------------------------------------

CREATE TABLE public.conversation_threads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL UNIQUE REFERENCES public.applications(id) ON DELETE CASCADE,
    recruiter_user_id UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    created_by UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_message_at TIMESTAMPTZ
);

CREATE TABLE public.conversation_participants (
    thread_id UUID NOT NULL REFERENCES public.conversation_threads(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES public.profiles(id) ON DELETE CASCADE,
    participant_role public.conversation_participant_role NOT NULL,
    last_read_at TIMESTAMPTZ,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (thread_id, user_id),
    UNIQUE (thread_id, participant_role)
);

CREATE TABLE public.conversation_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    thread_id UUID NOT NULL REFERENCES public.conversation_threads(id) ON DELETE CASCADE,
    sender_id UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    body TEXT NOT NULL CHECK (length(trim(body)) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    edited_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX conversation_messages_thread_time_idx
    ON public.conversation_messages(thread_id, created_at DESC);

CREATE TABLE public.notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient_id UUID NOT NULL REFERENCES public.profiles(id) ON DELETE CASCADE,
    type public.notification_type NOT NULL,
    title TEXT NOT NULL,
    body TEXT,
    target_url TEXT,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (jsonb_typeof(payload) = 'object')
);
CREATE INDEX notifications_recipient_unread_time_idx
    ON public.notifications(recipient_id, created_at DESC)
    WHERE read_at IS NULL;

-- -----------------------------------------------------------------------------
-- 9. JOB REPORTING AND ADMIN MODERATION
-- -----------------------------------------------------------------------------

CREATE TABLE public.job_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE CASCADE,
    reporter_id UUID NOT NULL REFERENCES public.candidate_profiles(user_id) ON DELETE RESTRICT,
    reason TEXT NOT NULL,
    details TEXT,
    status public.job_report_status NOT NULL DEFAULT 'pending',
    reviewed_by UUID REFERENCES public.profiles(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    resolution_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (length(trim(reason)) > 0),
    CHECK (status = 'pending' OR reviewed_at IS NOT NULL)
);
-- A candidate may have only one unresolved/pending report for a particular job.
CREATE UNIQUE INDEX one_pending_report_per_candidate_job_uidx
    ON public.job_reports(job_id, reporter_id)
    WHERE status = 'pending';
CREATE INDEX job_reports_status_created_idx ON public.job_reports(status, created_at);

CREATE TABLE public.job_moderation_actions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE RESTRICT,
    report_id UUID REFERENCES public.job_reports(id) ON DELETE SET NULL,
    action public.moderation_action_type NOT NULL,
    admin_user_id UUID NOT NULL REFERENCES public.profiles(id) ON DELETE RESTRICT,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX job_moderation_actions_job_time_idx
    ON public.job_moderation_actions(job_id, created_at DESC);

-- -----------------------------------------------------------------------------
-- 10. JOB LIFECYCLE HISTORY
-- -----------------------------------------------------------------------------

CREATE TABLE public.job_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES public.jobs(id) ON DELETE CASCADE,
    previous_status public.job_status,
    new_status public.job_status NOT NULL,
    changed_by UUID REFERENCES public.profiles(id) ON DELETE SET NULL,
    change_source public.status_change_source NOT NULL DEFAULT 'system',
    note TEXT,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX job_status_history_job_time_idx ON public.job_status_history(job_id, changed_at);

-- -----------------------------------------------------------------------------
-- 11. DATABASE-LEVEL BUSINESS RULES AND AUDIT TRIGGERS
-- -----------------------------------------------------------------------------

-- Create an application profile and default candidate role after Supabase Auth
-- creates a new auth.users row. Admin/recruiter privileges are assigned separately.
CREATE OR REPLACE FUNCTION public.handle_new_auth_user()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = ''
AS $$
BEGIN
    INSERT INTO public.profiles (id, full_name)
    VALUES (
        NEW.id,
        NULLIF(trim(NEW.raw_user_meta_data ->> 'full_name'), '')
    )
    ON CONFLICT (id) DO NOTHING;

    INSERT INTO public.user_roles (user_id, role)
    VALUES (NEW.id, 'candidate')
    ON CONFLICT (user_id, role) DO NOTHING;

    RETURN NEW;
END;
$$;

CREATE TRIGGER on_auth_user_created
AFTER INSERT ON auth.users
FOR EACH ROW EXECUTE FUNCTION public.handle_new_auth_user();

-- Only verified companies may publish jobs. Application code must also check
-- that the recruiter is an active member of the relevant company.
CREATE OR REPLACE FUNCTION public.enforce_verified_company_before_publish()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_verification_status public.company_verification_status;
BEGIN
    IF NEW.status = 'published'
       AND (TG_OP = 'INSERT' OR OLD.status IS DISTINCT FROM NEW.status) THEN
        SELECT verification_status
        INTO v_verification_status
        FROM public.companies
        WHERE id = NEW.company_id;

        IF v_verification_status IS DISTINCT FROM 'verified' THEN
            RAISE EXCEPTION 'Only verified companies can publish job postings.'
                USING ERRCODE = 'check_violation';
        END IF;

        IF NOT EXISTS (
            SELECT 1
            FROM public.company_memberships cm
            WHERE cm.company_id = NEW.company_id
              AND cm.user_id = NEW.created_by
              AND cm.status = 'active'
        ) THEN
            RAISE EXCEPTION 'The job creator must be an active member of the company.'
                USING ERRCODE = 'check_violation';
        END IF;

        IF NEW.moderation_status <> 'visible' THEN
            RAISE EXCEPTION 'A hidden job posting cannot be published.'
                USING ERRCODE = 'check_violation';
        END IF;

        IF NEW.application_deadline <= now() THEN
            RAISE EXCEPTION 'A job with a past application deadline cannot be published.'
                USING ERRCODE = 'check_violation';
        END IF;

        IF NEW.published_at IS NULL THEN
            NEW.published_at := now();
        END IF;
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER jobs_verified_company_publish_guard
BEFORE INSERT OR UPDATE OF status ON public.jobs
FOR EACH ROW EXECUTE FUNCTION public.enforce_verified_company_before_publish();

-- Prevent applications to unpublished, hidden, closed or expired jobs.
-- The UNIQUE(job_id, candidate_id) constraint separately prevents duplicates.
CREATE OR REPLACE FUNCTION public.enforce_job_accepts_applications()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM public.jobs j
        WHERE j.id = NEW.job_id
          AND j.status = 'published'
          AND j.moderation_status = 'visible'
          AND j.application_deadline > now()
    ) THEN
        RAISE EXCEPTION 'This job is not accepting applications.'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER applications_open_job_guard
BEFORE INSERT ON public.applications
FOR EACH ROW EXECUTE FUNCTION public.enforce_job_accepts_applications();

-- Record application status transitions automatically. The Go backend may set
-- transaction-local values app.actor_id and app.change_source for attribution.
CREATE OR REPLACE FUNCTION public.record_application_status_change()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_actor_id UUID;
    v_source public.status_change_source;
    v_actor_text TEXT;
    v_source_text TEXT;
BEGIN
    v_actor_text := current_setting('app.actor_id', true);
    v_source_text := current_setting('app.change_source', true);
    v_actor_id := NULLIF(v_actor_text, '')::UUID;
    v_source := COALESCE(NULLIF(v_source_text, '')::public.status_change_source, 'system');

    IF TG_OP = 'INSERT' THEN
        INSERT INTO public.application_status_history
            (application_id, previous_status, new_status, changed_by, change_source)
        VALUES
            (NEW.id, NULL, NEW.status, v_actor_id, v_source);
    ELSIF OLD.status IS DISTINCT FROM NEW.status THEN
        INSERT INTO public.application_status_history
            (application_id, previous_status, new_status, changed_by, change_source)
        VALUES
            (NEW.id, OLD.status, NEW.status, v_actor_id, v_source);
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER applications_status_history_audit
AFTER INSERT OR UPDATE OF status ON public.applications
FOR EACH ROW EXECUTE FUNCTION public.record_application_status_change();

-- Record job lifecycle transitions in the same way.
CREATE OR REPLACE FUNCTION public.record_job_status_change()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_actor_id UUID;
    v_source public.status_change_source;
    v_actor_text TEXT;
    v_source_text TEXT;
BEGIN
    v_actor_text := current_setting('app.actor_id', true);
    v_source_text := current_setting('app.change_source', true);
    v_actor_id := NULLIF(v_actor_text, '')::UUID;
    v_source := COALESCE(NULLIF(v_source_text, '')::public.status_change_source, 'system');

    IF TG_OP = 'INSERT' THEN
        INSERT INTO public.job_status_history
            (job_id, previous_status, new_status, changed_by, change_source)
        VALUES
            (NEW.id, NULL, NEW.status, v_actor_id, v_source);
    ELSIF OLD.status IS DISTINCT FROM NEW.status THEN
        INSERT INTO public.job_status_history
            (job_id, previous_status, new_status, changed_by, change_source)
        VALUES
            (NEW.id, OLD.status, NEW.status, v_actor_id, v_source);
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER jobs_status_history_audit
AFTER INSERT OR UPDATE OF status ON public.jobs
FOR EACH ROW EXECUTE FUNCTION public.record_job_status_change();

-- A booked interview must use a future, open slot for the same job, and the
-- application must have reached at least the shortlisted stage.
CREATE OR REPLACE FUNCTION public.enforce_interview_booking_rules()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_slot_status public.interview_slot_status;
    v_slot_starts_at TIMESTAMPTZ;
    v_application_status public.application_status;
BEGIN
    SELECT status, starts_at
    INTO v_slot_status, v_slot_starts_at
    FROM public.interview_slots
    WHERE id = NEW.slot_id AND job_id = NEW.job_id;

    IF NOT FOUND OR v_slot_status <> 'open' OR v_slot_starts_at <= now() THEN
        RAISE EXCEPTION 'The selected interview slot is unavailable.'
            USING ERRCODE = 'check_violation';
    END IF;

    SELECT status
    INTO v_application_status
    FROM public.applications
    WHERE id = NEW.application_id AND job_id = NEW.job_id;

    IF v_application_status NOT IN ('shortlisted', 'interview', 'offered') THEN
        RAISE EXCEPTION 'Only shortlisted applications can be scheduled for an interview.'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER interviews_booking_guard
BEFORE INSERT ON public.interviews
FOR EACH ROW EXECUTE FUNCTION public.enforce_interview_booking_rules();

-- A job-related chat can only be opened after shortlisting, and the selected
-- recruiter must be an active member of the company that owns the job.
CREATE OR REPLACE FUNCTION public.enforce_shortlisted_conversation()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_application_status public.application_status;
    v_candidate_id UUID;
    v_company_id UUID;
BEGIN
    SELECT a.status, a.candidate_id, j.company_id
    INTO v_application_status, v_candidate_id, v_company_id
    FROM public.applications a
    JOIN public.jobs j ON j.id = a.job_id
    WHERE a.id = NEW.application_id;

    IF v_application_status NOT IN ('shortlisted', 'interview', 'offered', 'hired') THEN
        RAISE EXCEPTION 'Job-related chat is available only after shortlisting.'
            USING ERRCODE = 'check_violation';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM public.company_memberships cm
        WHERE cm.company_id = v_company_id
          AND cm.user_id = NEW.recruiter_user_id
          AND cm.status = 'active'
    ) THEN
        RAISE EXCEPTION 'The conversation recruiter must be an active member of the hiring company.'
            USING ERRCODE = 'check_violation';
    END IF;

    IF NEW.created_by NOT IN (v_candidate_id, NEW.recruiter_user_id) THEN
        RAISE EXCEPTION 'Only the candidate or assigned recruiter can create this conversation.'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER conversations_shortlisted_guard
BEFORE INSERT ON public.conversation_threads
FOR EACH ROW EXECUTE FUNCTION public.enforce_shortlisted_conversation();

-- Only the candidate and designated recruiter can be added as participants.
CREATE OR REPLACE FUNCTION public.enforce_conversation_participant()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_candidate_id UUID;
    v_recruiter_id UUID;
BEGIN
    SELECT a.candidate_id, t.recruiter_user_id
    INTO v_candidate_id, v_recruiter_id
    FROM public.conversation_threads t
    JOIN public.applications a ON a.id = t.application_id
    WHERE t.id = NEW.thread_id;

    IF NEW.participant_role = 'candidate' AND NEW.user_id <> v_candidate_id THEN
        RAISE EXCEPTION 'The candidate participant must be the applicant.'
            USING ERRCODE = 'check_violation';
    END IF;

    IF NEW.participant_role = 'recruiter' AND NEW.user_id <> v_recruiter_id THEN
        RAISE EXCEPTION 'The recruiter participant must be the assigned recruiter.'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER conversation_participant_guard
BEFORE INSERT OR UPDATE ON public.conversation_participants
FOR EACH ROW EXECUTE FUNCTION public.enforce_conversation_participant();

-- A message sender must already be a participant in the conversation.
CREATE OR REPLACE FUNCTION public.enforce_conversation_message_sender()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM public.conversation_participants cp
        WHERE cp.thread_id = NEW.thread_id
          AND cp.user_id = NEW.sender_id
    ) THEN
        RAISE EXCEPTION 'Message sender is not a participant in this conversation.'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER conversation_message_sender_guard
BEFORE INSERT ON public.conversation_messages
FOR EACH ROW EXECUTE FUNCTION public.enforce_conversation_message_sender();

-- Keep conversation last_message_at current for inbox sorting.
CREATE OR REPLACE FUNCTION public.update_conversation_last_message()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE public.conversation_threads
    SET last_message_at = NEW.created_at
    WHERE id = NEW.thread_id;
    RETURN NEW;
END;
$$;

CREATE TRIGGER conversation_last_message_update
AFTER INSERT ON public.conversation_messages
FOR EACH ROW EXECUTE FUNCTION public.update_conversation_last_message();

-- Shared updated_at maintenance. Go can rely on this trigger for these tables.
CREATE OR REPLACE FUNCTION public.set_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END;
$$;

CREATE TRIGGER profiles_set_updated_at BEFORE UPDATE ON public.profiles
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();
CREATE TRIGGER candidate_profiles_set_updated_at BEFORE UPDATE ON public.candidate_profiles
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();
CREATE TRIGGER companies_set_updated_at BEFORE UPDATE ON public.companies
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();
CREATE TRIGGER jobs_set_updated_at BEFORE UPDATE ON public.jobs
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();
CREATE TRIGGER applications_set_updated_at BEFORE UPDATE ON public.applications
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();
CREATE TRIGGER interviews_set_updated_at BEFORE UPDATE ON public.interviews
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- -----------------------------------------------------------------------------
-- 12. ROW LEVEL SECURITY
-- -----------------------------------------------------------------------------
-- The browser should call the Go/Gin backend for recruitment data. These tables
-- have RLS enabled so the Supabase Data API does not expose rows by default.
-- No end-user policies are added in this initial migration. Add narrowly scoped
-- policies only if you later decide to access these tables directly from a
-- Supabase client. The Go backend must enforce authentication, authorization
-- and ownership checks for every operation.

ALTER TABLE public.profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.user_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.departments ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.candidate_profiles ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.candidate_educations ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.candidate_experiences ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.skills ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.candidate_skills ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.candidate_portfolio_links ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.candidate_resumes ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.companies ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.company_memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.company_verification_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.company_verification_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.job_skills ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.job_screening_questions ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.applications ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.application_screening_answers ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.application_status_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.saved_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.job_recommendations ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.interview_slots ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.interviews ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.conversation_threads ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.conversation_participants ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.conversation_messages ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.notifications ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.job_reports ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.job_moderation_actions ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.job_status_history ENABLE ROW LEVEL SECURITY;

-- Narrow SELECT policies for browser-side Supabase Realtime subscriptions.
-- All writes and ordinary application reads still go through the Gin backend.
CREATE POLICY notifications_select_own
ON public.notifications
FOR SELECT TO authenticated
USING (recipient_id = auth.uid());

CREATE POLICY conversation_participants_select_self
ON public.conversation_participants
FOR SELECT TO authenticated
USING (user_id = auth.uid());

CREATE POLICY conversation_messages_select_participants
ON public.conversation_messages
FOR SELECT TO authenticated
USING (
    EXISTS (
        SELECT 1
        FROM public.conversation_participants cp
        WHERE cp.thread_id = conversation_messages.thread_id
          AND cp.user_id = auth.uid()
    )
);

-- A SECURITY DEFINER helper lets the application-history policy check the
-- candidate and active company members without granting broad table access.
CREATE OR REPLACE FUNCTION public.can_read_application(p_application_id UUID)
RETURNS BOOLEAN
LANGUAGE SQL
STABLE
SECURITY DEFINER
SET search_path = ''
AS $$
    SELECT EXISTS (
        SELECT 1
        FROM public.applications a
        JOIN public.jobs j ON j.id = a.job_id
        WHERE a.id = p_application_id
          AND (
              a.candidate_id = auth.uid()
              OR EXISTS (
                  SELECT 1
                  FROM public.company_memberships cm
                  WHERE cm.company_id = j.company_id
                    AND cm.user_id = auth.uid()
                    AND cm.status = 'active'
              )
          )
    );
$$;
GRANT EXECUTE ON FUNCTION public.can_read_application(UUID) TO authenticated;

CREATE POLICY application_status_history_select_related_users
ON public.application_status_history
FOR SELECT TO authenticated
USING (public.can_read_application(application_id));

-- Enable Supabase Realtime for chat, notification and application timeline rows.
-- The Supabase project normally includes this publication by default.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_publication WHERE pubname = 'supabase_realtime') THEN
        IF NOT EXISTS (SELECT 1 FROM pg_publication_tables WHERE pubname = 'supabase_realtime' AND schemaname = 'public' AND tablename = 'conversation_messages') THEN
            ALTER PUBLICATION supabase_realtime ADD TABLE public.conversation_messages;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM pg_publication_tables WHERE pubname = 'supabase_realtime' AND schemaname = 'public' AND tablename = 'notifications') THEN
            ALTER PUBLICATION supabase_realtime ADD TABLE public.notifications;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM pg_publication_tables WHERE pubname = 'supabase_realtime' AND schemaname = 'public' AND tablename = 'application_status_history') THEN
            ALTER PUBLICATION supabase_realtime ADD TABLE public.application_status_history;
        END IF;
    END IF;
END;
$$;

COMMIT;

-- IMPLEMENTATION NOTES:
-- 1. Apply this migration to a Supabase project, not to a local SQLite database.
-- 2. The 10 MiB résumé limit is an initial policy choice; adjust if required.
-- 3. The Go service must create candidate_profiles when a candidate completes
--    onboarding; the Auth trigger creates profiles and the default candidate role.
-- 4. The Go service must insert application answers in the same transaction as
--    the application, and validate that all required questions were answered.
-- 5. The Go service must verify active company membership before recruiter actions.
-- 6. A scheduled Go worker (or configured Supabase Cron job) must close published
--    jobs whose application_deadline has passed. The application trigger already
--    blocks late applications even before that scheduled status update runs.
-- 7. Interview slot booking, shortlisted-only chat access, role changes, report
--    review and notification creation must also be enforced in backend logic.
-- 8. Store résumé and verification files in private Supabase Storage buckets.
--    Do not store file bytes in PostgreSQL or commit uploaded files to GitHub.
-- 9. Video calls require an external video/WebRTC provider. Store only provider
--    and room metadata here; never store provider secrets in browser code.

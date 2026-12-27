

BEGIN;

CREATE OR REPLACE VIEW public.job_application_counts
WITH (security_invoker = true)
AS
SELECT
    j.id AS job_id,
    j.company_id,
    j.title AS job_title,
    j.status AS job_status,
    COUNT(a.id)::BIGINT AS total_applications
FROM public.jobs j
LEFT JOIN public.applications a ON a.job_id = j.id
GROUP BY j.id, j.company_id, j.title, j.status;

CREATE OR REPLACE VIEW public.job_application_stage_counts
WITH (security_invoker = true)
AS
SELECT
    j.company_id,
    a.job_id,
    h.new_status AS stage,
    COUNT(DISTINCT a.id)::BIGINT AS applications_reached_stage
FROM public.applications a
JOIN public.jobs j ON j.id = a.job_id
JOIN public.application_status_history h ON h.application_id = a.id
GROUP BY j.company_id, a.job_id, h.new_status;

CREATE OR REPLACE VIEW public.job_time_to_hire
WITH (security_invoker = true)
AS
WITH first_hire AS (
    SELECT
        application_id,
        MIN(changed_at) AS hired_at
    FROM public.application_status_history
    WHERE new_status = 'hired'
    GROUP BY application_id
)
SELECT
    j.company_id,
    a.job_id,
    COUNT(*)::BIGINT AS hires,
    AVG(fh.hired_at - a.submitted_at) AS average_time_to_hire
FROM first_hire fh
JOIN public.applications a ON a.id = fh.application_id
JOIN public.jobs j ON j.id = a.job_id
GROUP BY j.company_id, a.job_id;

CREATE OR REPLACE VIEW public.job_applicant_skill_frequency
WITH (security_invoker = true)
AS
SELECT
    j.company_id,
    a.job_id,
    s.id AS skill_id,
    s.name AS skill_name,
    COUNT(DISTINCT a.candidate_id)::BIGINT AS applicant_count
FROM public.applications a
JOIN public.jobs j ON j.id = a.job_id
JOIN public.candidate_skills cs ON cs.candidate_id = a.candidate_id
JOIN public.skills s ON s.id = cs.skill_id
GROUP BY j.company_id, a.job_id, s.id, s.name;

COMMIT;
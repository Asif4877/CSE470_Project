 .

BEGIN;

 
-- 1. Role chosen at sign-up
 
 
CREATE OR REPLACE FUNCTION public.handle_new_auth_user()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = ''
AS $$
DECLARE
    v_requested TEXT;
    v_role public.app_role;
BEGIN
    v_requested := lower(trim(COALESCE(NEW.raw_user_meta_data ->> 'requested_role', 'candidate')));

    IF v_requested = 'recruiter' THEN
        v_role := 'recruiter';
    ELSE
        v_role := 'candidate';
    END IF;

    INSERT INTO public.profiles (id, full_name)
    VALUES (
        NEW.id,
        NULLIF(trim(NEW.raw_user_meta_data ->> 'full_name'), '')
    )
    ON CONFLICT (id) DO NOTHING;

    INSERT INTO public.user_roles (user_id, role)
    VALUES (NEW.id, v_role)
    ON CONFLICT (user_id, role) DO NOTHING;

    RETURN NEW;
END;
$$;

 
-- 2. Résumé access for the recruiters who received the application
 
 
CREATE OR REPLACE FUNCTION public.recruiter_can_read_resume(p_object_name TEXT)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = ''
AS $$
    SELECT EXISTS (
        SELECT 1
        FROM public.candidate_resumes r
        JOIN public.applications a
          ON a.resume_id = r.id AND a.candidate_id = r.candidate_id
        JOIN public.jobs j ON j.id = a.job_id
        JOIN public.company_memberships cm ON cm.company_id = j.company_id
        WHERE r.storage_path = p_object_name
          AND r.storage_bucket = 'resumes'
          AND cm.user_id = auth.uid()
          AND cm.status = 'active'
    );
$$;

GRANT EXECUTE ON FUNCTION public.recruiter_can_read_resume(TEXT) TO authenticated;

DROP POLICY IF EXISTS "resume_select_recruiter" ON storage.objects;

CREATE POLICY "resume_select_recruiter"
ON storage.objects
FOR SELECT
TO authenticated
USING (
    bucket_id = 'resumes'
    AND public.recruiter_can_read_resume(name)
);

COMMIT;

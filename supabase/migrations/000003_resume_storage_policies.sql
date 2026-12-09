BEGIN;

DROP POLICY IF EXISTS "resume_select_own"
ON storage.objects;

CREATE POLICY "resume_select_own"
ON storage.objects
FOR SELECT
TO authenticated
USING (
    bucket_id = 'resumes'
    AND (storage.foldername(name))[1] = auth.uid()::text
);


DROP POLICY IF EXISTS "resume_insert_own"
ON storage.objects;

CREATE POLICY "resume_insert_own"
ON storage.objects
FOR INSERT
TO authenticated
WITH CHECK (
    bucket_id = 'resumes'
    AND (storage.foldername(name))[1] = auth.uid()::text
);


DROP POLICY IF EXISTS "resume_update_own"
ON storage.objects;

CREATE POLICY "resume_update_own"
ON storage.objects
FOR UPDATE
TO authenticated
USING (
    bucket_id = 'resumes'
    AND (storage.foldername(name))[1] = auth.uid()::text
)
WITH CHECK (
    bucket_id = 'resumes'
    AND (storage.foldername(name))[1] = auth.uid()::text
);


DROP POLICY IF EXISTS "resume_delete_own"
ON storage.objects;

CREATE POLICY "resume_delete_own"
ON storage.objects
FOR DELETE
TO authenticated
USING (
    bucket_id = 'resumes'
    AND (storage.foldername(name))[1] = auth.uid()::text
);

COMMIT;
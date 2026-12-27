-- job requirements.
 

BEGIN;

ALTER TABLE public.jobs
    ADD COLUMN IF NOT EXISTS requirements TEXT;

COMMIT;

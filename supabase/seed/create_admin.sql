 

DO $$
DECLARE
    v_email   TEXT := 'admin@example.com';    
    v_user_id UUID;
BEGIN
    SELECT id INTO v_user_id FROM auth.users WHERE lower(email) = lower(v_email);

    IF v_user_id IS NULL THEN
        RAISE EXCEPTION 'No registered user with e-mail %. Register first.', v_email;
    END IF;

    INSERT INTO public.user_roles (user_id, role)
    VALUES (v_user_id, 'admin')
    ON CONFLICT (user_id, role) DO NOTHING;

    
    DELETE FROM public.user_roles
    WHERE user_id = v_user_id AND role IN ('candidate', 'recruiter');
END;
$$;

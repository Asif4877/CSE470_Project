-- Seed sample job vacancies for a recruiter.

 

DO $$
DECLARE
    v_email      TEXT := 'recruiter@example.com';    
    v_user_id    UUID;
    v_company_id UUID;
    v_job_id     UUID;
    v_def        JSONB;
    v_skill      JSONB;
    v_question   JSONB;
    v_order      INTEGER;
    v_inserted   INTEGER := 0;
    v_final      public.job_status;
    v_jobs CONSTANT JSONB := $jobs$
    [
      {"title":"Backend Developer Intern (Go)","status":"published","type":"internship","workplace":"hybrid",
       "city":"Dhaka","country":"Bangladesh","min":15000,"max":20000,"cur":"BDT","days":30,
       "dept":"Computer Science and Engineering","grad_from":2026,"grad_to":2027,
       "description":"Join our platform team and build REST APIs in Go with the Gin framework, backed by PostgreSQL. You will pair with senior engineers, write tests and ship features to production.",
       "requirements":"Currently studying CSE or a related field. Solid programming fundamentals, basic SQL, and familiarity with Git. Knowledge of Go is a plus.",
       "skills":[["Go",true],["SQL",true],["Git",true],["PostgreSQL",false],["REST API Design",false],["Gin",false]],
       "questions":[{"text":"When can you start the internship?","type":"short_text","required":true},
                    {"text":"Describe a project where you built or used an API.","type":"long_text","required":true}]},

      {"title":"Frontend Developer Intern","status":"published","type":"internship","workplace":"onsite",
       "city":"Dhaka","country":"Bangladesh","min":12000,"max":18000,"cur":"BDT","days":25,
       "dept":"Software Engineering","grad_from":2026,"grad_to":2028,
       "description":"Help us design and build responsive web interfaces with HTML, CSS and JavaScript, working closely with our designers and backend team.",
       "requirements":"Good knowledge of HTML, CSS and JavaScript. A portfolio or GitHub link with at least one web project.",
       "skills":[["HTML",true],["CSS",true],["JavaScript",true],["React",false],["Git",false]],
       "questions":[{"text":"Share a link to your best web project.","type":"short_text","required":true},
                    {"text":"Are you comfortable working on-site in Dhaka?","type":"yes_no","required":true}]},

      {"title":"Junior Software Engineer","status":"published","type":"full_time","workplace":"onsite",
       "city":"Dhaka","country":"Bangladesh","min":45000,"max":65000,"cur":"BDT","days":45,
       "dept":"Software Engineering","grad_from":2024,"grad_to":2026,
       "description":"Design, build and maintain web services used by thousands of students. You will take ownership of features from design to deployment in a small, friendly team.",
       "requirements":"BSc in CSE/SWE or equivalent. 0-2 years of experience. Strong problem solving and good communication.",
       "skills":[["Java",true],["SQL",true],["Problem Solving",true],["Docker",false],["Linux",false],["Teamwork",false]],
       "questions":[{"text":"How many years of professional experience do you have?","type":"number","required":true},
                    {"text":"Which of these tools have you used?","type":"multiple_choice",
                     "options":["Docker","Linux","CI/CD pipelines","Cloud platforms"],"required":false}]},

      {"title":"Data Analyst Intern","status":"published","type":"internship","workplace":"remote",
       "city":"Dhaka","country":"Bangladesh","min":10000,"max":15000,"cur":"BDT","days":20,
       "dept":"Statistics","grad_from":2026,"grad_to":2027,
       "description":"Clean, analyse and visualise recruitment data to help our team make better hiring decisions. Fully remote with weekly check-ins.",
       "requirements":"Coursework in statistics or data analysis. Comfortable with Python and SQL. Curious and detail-oriented.",
       "skills":[["Python",true],["SQL",true],["Data Analysis",true],["Communication",false]],
       "questions":[{"text":"How many hours per week can you commit?","type":"single_choice",
                     "options":["10-15 hours","15-20 hours","20-30 hours"],"required":true}]},

      {"title":"Machine Learning Engineer","status":"published","type":"full_time","workplace":"hybrid",
       "city":"Chattogram","country":"Bangladesh","min":70000,"max":100000,"cur":"BDT","days":50,
       "dept":"Computer Science and Engineering","grad_from":null,"grad_to":null,
       "description":"Build and deploy recommendation models that match candidates with suitable vacancies. You will own the model lifecycle from experimentation to monitoring.",
       "requirements":"Experience with Python and machine learning libraries. Understanding of model evaluation. Publications or competition results are a plus.",
       "skills":[["Python",true],["Machine Learning",true],["SQL",true],["Data Analysis",false],["Docker",false]],
       "questions":[{"text":"Briefly describe a machine learning project you completed.","type":"long_text","required":true}]},

      {"title":"Marketing Executive","status":"published","type":"full_time","workplace":"onsite",
       "city":"Dhaka","country":"Bangladesh","min":35000,"max":50000,"cur":"BDT","days":35,
       "dept":"Marketing","grad_from":2023,"grad_to":2026,
       "description":"Plan and run campaigns that grow our employer and candidate community across social media, email and campus events.",
       "requirements":"Degree in Marketing or Business. Excellent written and spoken English and Bangla. Experience with social media campaigns preferred.",
       "skills":[["Communication",true],["Teamwork",true],["Project Management",false]],
       "questions":[{"text":"Have you managed a social media account or campaign before?","type":"yes_no","required":true}]},

      {"title":"DevOps Engineer (Contract)","status":"published","type":"contract","workplace":"remote",
       "city":"Dhaka","country":"Bangladesh","min":80000,"max":110000,"cur":"BDT","days":14,
       "dept":"Information Technology","grad_from":null,"grad_to":null,
       "description":"Six-month contract to containerise our services, build CI/CD pipelines and improve monitoring. Possibility of extension.",
       "requirements":"Hands-on experience with Docker, Linux and Git-based workflows. Understanding of PostgreSQL operations is a plus.",
       "skills":[["Docker",true],["Linux",true],["Git",true],["PostgreSQL",false]],
       "questions":[{"text":"Describe a deployment pipeline you built or maintained.","type":"long_text","required":true},
                    {"text":"What is your expected monthly rate (BDT)?","type":"number","required":true}]},

      {"title":"Technical Writer (Draft)","status":"draft","type":"part_time","workplace":"remote",
       "city":"Dhaka","country":"Bangladesh","min":20000,"max":28000,"cur":"BDT","days":60,
       "dept":"Other","grad_from":null,"grad_to":null,
       "description":"Write clear developer documentation, API guides and release notes. This vacancy is still being prepared and is not visible to candidates.",
       "requirements":"Strong written English. Ability to read code and explain it simply.",
       "skills":[["Technical Writing",true],["Communication",true],["Git",false]],
       "questions":[]},

      {"title":"QA Engineer Intern (Closed)","status":"closed","type":"internship","workplace":"onsite",
       "city":"Dhaka","country":"Bangladesh","min":10000,"max":14000,"cur":"BDT","days":10,
       "dept":"Software Engineering","grad_from":2026,"grad_to":2027,
       "description":"Test web features, write test cases and report defects. Applications for this vacancy have closed.",
       "requirements":"Attention to detail and basic understanding of the software testing lifecycle.",
       "skills":[["Problem Solving",true],["Teamwork",false]],
       "questions":[{"text":"Why are you interested in software testing?","type":"short_text","required":true}]},

      {"title":"Systems Administrator (Archived)","status":"archived","type":"full_time","workplace":"onsite",
       "city":"Sylhet","country":"Bangladesh","min":40000,"max":55000,"cur":"BDT","days":10,
       "dept":"Information Technology","grad_from":null,"grad_to":null,
       "description":"Maintain servers and internal tools. This vacancy was filled and has been archived.",
       "requirements":"Experience with Linux administration and basic networking.",
       "skills":[["Linux",true],["Problem Solving",false]],
       "questions":[]}
    ]
    $jobs$::JSONB;
BEGIN
    -- 1. The recruiter account -------------------------------------------------
    SELECT id INTO v_user_id FROM auth.users WHERE lower(email) = lower(v_email);
    IF v_user_id IS NULL THEN
        RAISE EXCEPTION 'No registered user with e-mail %. Register first.', v_email;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM public.user_roles
                   WHERE user_id = v_user_id AND role = 'recruiter') THEN
        RAISE EXCEPTION 'User % is not a recruiter. Register with the Recruiter role.', v_email;
    END IF;

   
    PERFORM set_config('app.actor_id', v_user_id::text, true);
    PERFORM set_config('app.change_source', 'recruiter', true);

    -- 2. The company (existing, or a new one) ----------------------------------
    SELECT company_id INTO v_company_id
    FROM public.company_memberships
    WHERE user_id = v_user_id AND status = 'active'
    ORDER BY joined_at
    LIMIT 1;

    IF v_company_id IS NULL THEN
        INSERT INTO public.companies
            (name, slug, description, industry, website, city, country, created_by)
        VALUES
            ('Nexus Tech Solutions',
             'nexus-tech-solutions-' || substr(replace(gen_random_uuid()::text, '-', ''), 1, 6),
             'A growing software company building recruitment and education technology.',
             'Information Technology', 'https://www.example.com', 'Dhaka', 'Bangladesh',
             v_user_id)
        RETURNING id INTO v_company_id;

        INSERT INTO public.company_memberships (company_id, user_id, role, status)
        VALUES (v_company_id, v_user_id, 'owner', 'active');
    END IF;

   
    UPDATE public.companies
    SET verification_status = 'verified'
    WHERE id = v_company_id AND verification_status <> 'verified';

    -- 3. The vacancies ---------------------------------------------------------
    FOR v_def IN SELECT * FROM jsonb_array_elements(v_jobs) LOOP

        CONTINUE WHEN EXISTS (
            SELECT 1 FROM public.jobs
            WHERE company_id = v_company_id AND title = v_def ->> 'title');

        v_final := (v_def ->> 'status')::public.job_status;

         
        INSERT INTO public.jobs
            (company_id, created_by, department_id, title, description, requirements,
             employment_type, workplace_type, city, country,
             salary_min, salary_max, salary_currency, application_deadline,
             eligible_graduation_year_from, eligible_graduation_year_to, status)
        VALUES
            (v_company_id, v_user_id,
             (SELECT id FROM public.departments WHERE name = v_def ->> 'dept'),
             v_def ->> 'title', v_def ->> 'description', v_def ->> 'requirements',
             (v_def ->> 'type')::public.employment_type,
             (v_def ->> 'workplace')::public.workplace_type,
             v_def ->> 'city', v_def ->> 'country',
             (v_def ->> 'min')::NUMERIC, (v_def ->> 'max')::NUMERIC, v_def ->> 'cur',
             now() + ((v_def ->> 'days')::INTEGER * INTERVAL '1 day'),
             (v_def ->> 'grad_from')::SMALLINT, (v_def ->> 'grad_to')::SMALLINT,
             CASE WHEN v_final = 'draft' THEN 'draft'::public.job_status
                  ELSE 'published'::public.job_status END)
        RETURNING id INTO v_job_id;

        IF v_final IN ('closed', 'archived') THEN
            UPDATE public.jobs SET status = 'closed', closed_at = now() WHERE id = v_job_id;
        END IF;
        IF v_final = 'archived' THEN
            UPDATE public.jobs SET status = 'archived', archived_at = now() WHERE id = v_job_id;
        END IF;

        -- skills.
        FOR v_skill IN SELECT * FROM jsonb_array_elements(v_def -> 'skills') LOOP
            INSERT INTO public.job_skills (job_id, skill_id, is_required)
            SELECT v_job_id, s.id, (v_skill ->> 1)::BOOLEAN
            FROM public.skills s
            WHERE s.name = v_skill ->> 0
            ON CONFLICT (job_id, skill_id) DO NOTHING;
        END LOOP;

        -- Screening questions.
        v_order := 0;
        FOR v_question IN SELECT * FROM jsonb_array_elements(v_def -> 'questions') LOOP
            INSERT INTO public.job_screening_questions
                (job_id, question_text, question_type, options, is_required, display_order)
            VALUES
                (v_job_id, v_question ->> 'text', (v_question ->> 'type')::public.question_type,
                 COALESCE(v_question -> 'options', '[]'::JSONB),
                 COALESCE((v_question ->> 'required')::BOOLEAN, true), v_order);
            v_order := v_order + 1;
        END LOOP;

        v_inserted := v_inserted + 1;
    END LOOP;

    RAISE NOTICE 'Seeded % new vacancies for % (company %).', v_inserted, v_email, v_company_id;
END;
$$;

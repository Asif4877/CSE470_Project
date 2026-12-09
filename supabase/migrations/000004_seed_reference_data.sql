BEGIN;

INSERT INTO public.departments (name, description)
VALUES
    ('Computer Science and Engineering',
     'Computing, software, algorithms and information systems.'),

    ('Software Engineering',
     'Software design, development, testing and maintenance.'),

    ('Information Technology',
     'Information systems and technology operations.'),

    ('Electrical and Electronic Engineering',
     'Electrical systems, electronics and communications.'),

    ('Mechanical Engineering',
     'Mechanical systems and manufacturing.'),

    ('Civil Engineering',
     'Infrastructure and structural engineering.'),

    ('Business Administration',
     'Business and organizational management.'),

    ('Finance',
     'Financial management and accounting.'),

    ('Marketing',
     'Marketing and market research.'),

    ('Economics',
     'Economic theory and quantitative analysis.'),

    ('Mathematics',
     'Pure and applied mathematics.'),

    ('Statistics',
     'Statistical methods and probability.'),

    ('Physics',
     'Theoretical and applied physics.'),

    ('Other',
     'Other academic or professional disciplines.')

ON CONFLICT (name) DO NOTHING;


INSERT INTO public.skills (name, category)
VALUES
    ('Go', 'Programming Languages'),
    ('Python', 'Programming Languages'),
    ('Java', 'Programming Languages'),
    ('C', 'Programming Languages'),
    ('C++', 'Programming Languages'),
    ('C#', 'Programming Languages'),
    ('JavaScript', 'Programming Languages'),
    ('TypeScript', 'Programming Languages'),

    ('HTML', 'Web Development'),
    ('CSS', 'Web Development'),
    ('React', 'Frontend Development'),

    ('SQL', 'Databases'),
    ('PostgreSQL', 'Databases'),
    ('MySQL', 'Databases'),
    ('MongoDB', 'Databases'),

    ('Git', 'Developer Tools'),
    ('Linux', 'Operating Systems'),
    ('Docker', 'Developer Tools'),

    ('REST API Design', 'Backend Development'),
    ('Gin', 'Backend Development'),
    ('Django', 'Backend Development'),

    ('Data Analysis', 'Data'),
    ('Machine Learning', 'Data'),

    ('Communication', 'Professional Skills'),
    ('Problem Solving', 'Professional Skills'),
    ('Project Management', 'Professional Skills'),
    ('Teamwork', 'Professional Skills'),
    ('Technical Writing', 'Professional Skills')

ON CONFLICT ((lower(name))) DO NOTHING;

COMMIT;
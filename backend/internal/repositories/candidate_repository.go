package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

// CandidateRepository contains database operations for candidate-owned data.
type CandidateRepository struct {
	pool *pgxpool.Pool
}

// NewCandidateRepository creates a repository using the application's shared pool.
func NewCandidateRepository(pool *pgxpool.Pool) *CandidateRepository {
	return &CandidateRepository{pool: pool}
}

// EnsureCandidate creates the candidate_profiles row after the user's account exists.
// The user's Supabase Auth UUID is also the candidate_profiles.user_id value.
func (r *CandidateRepository) EnsureCandidate(ctx context.Context, candidateID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO candidate_profiles (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, candidateID)
	if err != nil {
		return fmt.Errorf("ensure candidate profile: %w", err)
	}
	return nil
}

// GetProfile combines public.profiles and candidate_profiles into one response model.
func (r *CandidateRepository) GetProfile(ctx context.Context, candidateID string) (models.CandidateProfile, error) {
	var profile models.CandidateProfile

	err := r.pool.QueryRow(ctx, `
		SELECT
			p.id::text,
			COALESCE(p.full_name, ''),
			COALESCE(p.phone, ''),
			COALESCE(cp.headline, ''),
			COALESCE(cp.summary, ''),
			COALESCE(cp.department_id::text, ''),
			COALESCE(d.name, ''),
			COALESCE(cp.graduation_year, 0),
			COALESCE(cp.city, ''),
			COALESCE(cp.country, ''),
			COALESCE(cp.years_experience, 0)::float8
		FROM profiles AS p
		JOIN candidate_profiles AS cp ON cp.user_id = p.id
		LEFT JOIN departments AS d ON d.id = cp.department_id
		WHERE p.id = $1
	`, candidateID).Scan(
		&profile.UserID,
		&profile.FullName,
		&profile.Phone,
		&profile.Headline,
		&profile.Summary,
		&profile.DepartmentID,
		&profile.DepartmentName,
		&profile.GraduationYear,
		&profile.City,
		&profile.Country,
		&profile.YearsExperience,
	)
	if err != nil {
		return models.CandidateProfile{}, fmt.Errorf("get candidate profile: %w", err)
	}
	return profile, nil
}

// UpsertProfile updates account fields and candidate-specific profile fields atomically.
func (r *CandidateRepository) UpsertProfile(ctx context.Context, candidateID string, input models.CandidateProfileInput) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin profile update: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		UPDATE profiles
		SET full_name = $2,
		    phone = NULLIF($3, ''),
		    updated_at = NOW()
		WHERE id = $1
	`, candidateID, input.FullName, input.Phone)
	if err != nil {
		return fmt.Errorf("update account profile fields: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO candidate_profiles (
			user_id, headline, summary, department_id,
			graduation_year, city, country, years_experience, updated_at
		)
		VALUES (
			$1, NULLIF($2, ''), NULLIF($3, ''),
			NULLIF($4, '')::uuid, NULLIF($5, 0),
			NULLIF($6, ''), NULLIF($7, ''), $8, NOW()
		)
		ON CONFLICT (user_id) DO UPDATE SET
			headline = EXCLUDED.headline,
			summary = EXCLUDED.summary,
			department_id = EXCLUDED.department_id,
			graduation_year = EXCLUDED.graduation_year,
			city = EXCLUDED.city,
			country = EXCLUDED.country,
			years_experience = EXCLUDED.years_experience,
			updated_at = NOW()
	`, candidateID, input.Headline, input.Summary, input.DepartmentID,
		input.GraduationYear, input.City, input.Country, input.YearsExperience)
	if err != nil {
		return fmt.Errorf("upsert candidate profile fields: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit profile update: %w", err)
	}
	return nil
}

func (r *CandidateRepository) ListDepartments(ctx context.Context) ([]models.Department, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, name, COALESCE(description, '')
		FROM departments
		ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("list departments: %w", err)
	}
	defer rows.Close()

	departments := make([]models.Department, 0)
	for rows.Next() {
		var department models.Department
		if err := rows.Scan(&department.ID, &department.Name, &department.Description); err != nil {
			return nil, fmt.Errorf("scan department: %w", err)
		}
		departments = append(departments, department)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate departments: %w", err)
	}
	return departments, nil
}

// Education ------------------------------------------------------------------

func (r *CandidateRepository) ListEducation(ctx context.Context, candidateID string) ([]models.Education, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			e.id::text,
			e.institution,
			COALESCE(e.degree, ''),
			COALESCE(e.field_of_study, ''),
			COALESCE(e.department_id::text, ''),
			COALESCE(d.name, ''),
			COALESCE(TO_CHAR(e.start_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(e.end_date, 'YYYY-MM-DD'), ''),
			COALESCE(e.graduation_year, 0),
			COALESCE(e.grade, ''),
			COALESCE(e.description, '')
		FROM candidate_educations AS e
		LEFT JOIN departments AS d ON d.id = e.department_id
		WHERE e.candidate_id = $1
		ORDER BY e.start_date DESC NULLS LAST, e.created_at DESC
	`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list candidate education: %w", err)
	}
	defer rows.Close()

	items := make([]models.Education, 0)
	for rows.Next() {
		var item models.Education
		if err := rows.Scan(
			&item.ID, &item.Institution, &item.Degree, &item.FieldOfStudy,
			&item.DepartmentID, &item.DepartmentName, &item.StartDate,
			&item.EndDate, &item.GraduationYear, &item.Grade, &item.Description,
		); err != nil {
			return nil, fmt.Errorf("scan candidate education: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate education: %w", err)
	}
	return items, nil
}

func (r *CandidateRepository) CreateEducation(ctx context.Context, candidateID string, input models.EducationInput) (models.Education, error) {
	var id string

	err := r.pool.QueryRow(ctx, `
		INSERT INTO candidate_educations (
			candidate_id, institution, degree, field_of_study, department_id,
			start_date, end_date, graduation_year, grade, description
		)
		VALUES (
			$1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, '')::uuid,
			NULLIF($6, '')::date, NULLIF($7, '')::date, NULLIF($8, 0),
			NULLIF($9, ''), NULLIF($10, '')
		)
		RETURNING id::text
	`, candidateID, input.Institution, input.Degree, input.FieldOfStudy,
		input.DepartmentID, input.StartDate, input.EndDate, input.GraduationYear,
		input.Grade, input.Description).Scan(&id)
	if err != nil {
		return models.Education{}, fmt.Errorf("create candidate education: %w", err)
	}

	return r.getEducation(ctx, candidateID, id)
}

func (r *CandidateRepository) UpdateEducation(ctx context.Context, candidateID, educationID string, input models.EducationInput) (models.Education, error) {
	result, err := r.pool.Exec(ctx, `
		UPDATE candidate_educations
		SET institution = $3,
		    degree = NULLIF($4, ''),
		    field_of_study = NULLIF($5, ''),
		    department_id = NULLIF($6, '')::uuid,
		    start_date = NULLIF($7, '')::date,
		    end_date = NULLIF($8, '')::date,
		    graduation_year = NULLIF($9, 0),
		    grade = NULLIF($10, ''),
		    description = NULLIF($11, '')
		WHERE candidate_id = $1 AND id = $2
	`, candidateID, educationID, input.Institution, input.Degree,
		input.FieldOfStudy, input.DepartmentID, input.StartDate,
		input.EndDate, input.GraduationYear, input.Grade, input.Description)
	if err != nil {
		return models.Education{}, fmt.Errorf("update candidate education: %w", err)
	}
	if result.RowsAffected() == 0 {
		return models.Education{}, pgx.ErrNoRows
	}
	return r.getEducation(ctx, candidateID, educationID)
}

func (r *CandidateRepository) DeleteEducation(ctx context.Context, candidateID, educationID string) error {
	result, err := r.pool.Exec(ctx, `
		DELETE FROM candidate_educations
		WHERE candidate_id = $1 AND id = $2
	`, candidateID, educationID)
	if err != nil {
		return fmt.Errorf("delete candidate education: %w", err)
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *CandidateRepository) getEducation(ctx context.Context, candidateID, educationID string) (models.Education, error) {
	var item models.Education

	err := r.pool.QueryRow(ctx, `
		SELECT
			e.id::text, e.institution, COALESCE(e.degree, ''),
			COALESCE(e.field_of_study, ''), COALESCE(e.department_id::text, ''),
			COALESCE(d.name, ''), COALESCE(TO_CHAR(e.start_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(e.end_date, 'YYYY-MM-DD'), ''),
			COALESCE(e.graduation_year, 0), COALESCE(e.grade, ''),
			COALESCE(e.description, '')
		FROM candidate_educations AS e
		LEFT JOIN departments AS d ON d.id = e.department_id
		WHERE e.candidate_id = $1 AND e.id = $2
	`, candidateID, educationID).Scan(
		&item.ID, &item.Institution, &item.Degree, &item.FieldOfStudy,
		&item.DepartmentID, &item.DepartmentName, &item.StartDate,
		&item.EndDate, &item.GraduationYear, &item.Grade, &item.Description,
	)
	if err != nil {
		return models.Education{}, fmt.Errorf("get candidate education: %w", err)
	}
	return item, nil
}

// Experience -----------------------------------------------------------------

func (r *CandidateRepository) ListExperience(ctx context.Context, candidateID string) ([]models.Experience, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			id::text, organization_name, job_title,
			COALESCE(employment_type, ''), COALESCE(city, ''), COALESCE(country, ''),
			COALESCE(TO_CHAR(start_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(end_date, 'YYYY-MM-DD'), ''),
			is_current, COALESCE(description, '')
		FROM candidate_experiences
		WHERE candidate_id = $1
		ORDER BY is_current DESC, start_date DESC NULLS LAST, created_at DESC
	`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list candidate experience: %w", err)
	}
	defer rows.Close()

	items := make([]models.Experience, 0)
	for rows.Next() {
		var item models.Experience
		if err := rows.Scan(
			&item.ID, &item.Organization, &item.JobTitle, &item.EmploymentType,
			&item.City, &item.Country, &item.StartDate, &item.EndDate,
			&item.IsCurrent, &item.Description,
		); err != nil {
			return nil, fmt.Errorf("scan candidate experience: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate experience: %w", err)
	}
	return items, nil
}

func (r *CandidateRepository) CreateExperience(ctx context.Context, candidateID string, input models.ExperienceInput) (models.Experience, error) {
	var id string

	err := r.pool.QueryRow(ctx, `
		INSERT INTO candidate_experiences (
			candidate_id, organization_name, job_title, employment_type,
			city, country, start_date, end_date, is_current, description
		)
		VALUES (
			$1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''),
			NULLIF($7, '')::date,
			CASE WHEN $8 = '' OR $9 THEN NULL ELSE $8::date END,
			$9, NULLIF($10, '')
		)
		RETURNING id::text
	`, candidateID, input.Organization, input.JobTitle, input.EmploymentType,
		input.City, input.Country, input.StartDate, input.EndDate,
		input.IsCurrent, input.Description).Scan(&id)
	if err != nil {
		return models.Experience{}, fmt.Errorf("create candidate experience: %w", err)
	}

	return r.getExperience(ctx, candidateID, id)
}

func (r *CandidateRepository) UpdateExperience(ctx context.Context, candidateID, experienceID string, input models.ExperienceInput) (models.Experience, error) {
	result, err := r.pool.Exec(ctx, `
		UPDATE candidate_experiences
		SET organization_name = $3,
		    job_title = $4,
		    employment_type = NULLIF($5, ''),
		    city = NULLIF($6, ''),
		    country = NULLIF($7, ''),
		    start_date = NULLIF($8, '')::date,
		    end_date = CASE WHEN $9 = '' OR $10 THEN NULL ELSE $9::date END,
		    is_current = $10,
		    description = NULLIF($11, '')
		WHERE candidate_id = $1 AND id = $2
	`, candidateID, experienceID, input.Organization, input.JobTitle,
		input.EmploymentType, input.City, input.Country, input.StartDate,
		input.EndDate, input.IsCurrent, input.Description)
	if err != nil {
		return models.Experience{}, fmt.Errorf("update candidate experience: %w", err)
	}
	if result.RowsAffected() == 0 {
		return models.Experience{}, pgx.ErrNoRows
	}
	return r.getExperience(ctx, candidateID, experienceID)
}

func (r *CandidateRepository) DeleteExperience(ctx context.Context, candidateID, experienceID string) error {
	result, err := r.pool.Exec(ctx, `
		DELETE FROM candidate_experiences
		WHERE candidate_id = $1 AND id = $2
	`, candidateID, experienceID)
	if err != nil {
		return fmt.Errorf("delete candidate experience: %w", err)
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *CandidateRepository) getExperience(ctx context.Context, candidateID, experienceID string) (models.Experience, error) {
	var item models.Experience

	err := r.pool.QueryRow(ctx, `
		SELECT
			id::text, organization_name, job_title, COALESCE(employment_type, ''),
			COALESCE(city, ''), COALESCE(country, ''),
			COALESCE(TO_CHAR(start_date, 'YYYY-MM-DD'), ''),
			COALESCE(TO_CHAR(end_date, 'YYYY-MM-DD'), ''),
			is_current, COALESCE(description, '')
		FROM candidate_experiences
		WHERE candidate_id = $1 AND id = $2
	`, candidateID, experienceID).Scan(
		&item.ID, &item.Organization, &item.JobTitle, &item.EmploymentType,
		&item.City, &item.Country, &item.StartDate, &item.EndDate,
		&item.IsCurrent, &item.Description,
	)
	if err != nil {
		return models.Experience{}, fmt.Errorf("get candidate experience: %w", err)
	}
	return item, nil
}

// Skills ---------------------------------------------------------------------

func (r *CandidateRepository) ListSkills(ctx context.Context, search string, limit int) ([]models.Skill, error) {
	if limit < 1 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id::text, name, COALESCE(category, '')
		FROM skills
		WHERE $1 = '' OR name ILIKE '%' || $1 || '%'
		ORDER BY name
		LIMIT $2
	`, search, limit)
	if err != nil {
		return nil, fmt.Errorf("list skills: %w", err)
	}
	defer rows.Close()

	items := make([]models.Skill, 0)
	for rows.Next() {
		var item models.Skill
		if err := rows.Scan(&item.ID, &item.Name, &item.Category); err != nil {
			return nil, fmt.Errorf("scan skill: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate skills: %w", err)
	}
	return items, nil
}

func (r *CandidateRepository) ListCandidateSkills(ctx context.Context, candidateID string) ([]models.CandidateSkill, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			s.id::text, s.name, COALESCE(s.category, ''),
			COALESCE(cs.proficiency_level, ''),
			COALESCE(cs.years_experience, 0)::float8
		FROM candidate_skills AS cs
		JOIN skills AS s ON s.id = cs.skill_id
		WHERE cs.candidate_id = $1
		ORDER BY s.name
	`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list candidate skills: %w", err)
	}
	defer rows.Close()

	items := make([]models.CandidateSkill, 0)
	for rows.Next() {
		var item models.CandidateSkill
		if err := rows.Scan(
			&item.SkillID, &item.Name, &item.Category,
			&item.ProficiencyLevel, &item.YearsExperience,
		); err != nil {
			return nil, fmt.Errorf("scan candidate skill: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate skills: %w", err)
	}
	return items, nil
}

func (r *CandidateRepository) AddCandidateSkill(ctx context.Context, candidateID string, input models.CandidateSkillInput) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO candidate_skills (
			candidate_id, skill_id, proficiency_level, years_experience
		)
		VALUES ($1, $2, NULLIF($3, ''), $4)
		ON CONFLICT (candidate_id, skill_id) DO UPDATE SET
			proficiency_level = EXCLUDED.proficiency_level,
			years_experience = EXCLUDED.years_experience
	`, candidateID, input.SkillID, input.ProficiencyLevel, input.YearsExperience)
	if err != nil {
		return fmt.Errorf("add candidate skill: %w", err)
	}
	return nil
}

func (r *CandidateRepository) DeleteCandidateSkill(ctx context.Context, candidateID, skillID string) error {
	result, err := r.pool.Exec(ctx, `
		DELETE FROM candidate_skills
		WHERE candidate_id = $1 AND skill_id = $2
	`, candidateID, skillID)
	if err != nil {
		return fmt.Errorf("delete candidate skill: %w", err)
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// Portfolio links ------------------------------------------------------------

func (r *CandidateRepository) ListPortfolioLinks(ctx context.Context, candidateID string) ([]models.PortfolioLink, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, label, url
		FROM candidate_portfolio_links
		WHERE candidate_id = $1
		ORDER BY created_at DESC
	`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list portfolio links: %w", err)
	}
	defer rows.Close()

	items := make([]models.PortfolioLink, 0)
	for rows.Next() {
		var item models.PortfolioLink
		if err := rows.Scan(&item.ID, &item.Label, &item.URL); err != nil {
			return nil, fmt.Errorf("scan portfolio link: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate portfolio links: %w", err)
	}
	return items, nil
}

func (r *CandidateRepository) CreatePortfolioLink(ctx context.Context, candidateID string, input models.PortfolioLinkInput) (models.PortfolioLink, error) {
	var item models.PortfolioLink

	err := r.pool.QueryRow(ctx, `
		INSERT INTO candidate_portfolio_links (candidate_id, label, url)
		VALUES ($1, $2, $3)
		RETURNING id::text, label, url
	`, candidateID, input.Label, input.URL).Scan(&item.ID, &item.Label, &item.URL)
	if err != nil {
		return models.PortfolioLink{}, fmt.Errorf("create portfolio link: %w", err)
	}
	return item, nil
}

func (r *CandidateRepository) UpdatePortfolioLink(ctx context.Context, candidateID, linkID string, input models.PortfolioLinkInput) (models.PortfolioLink, error) {
	var item models.PortfolioLink

	err := r.pool.QueryRow(ctx, `
		UPDATE candidate_portfolio_links
		SET label = $3, url = $4
		WHERE candidate_id = $1 AND id = $2
		RETURNING id::text, label, url
	`, candidateID, linkID, input.Label, input.URL).Scan(&item.ID, &item.Label, &item.URL)
	if err != nil {
		return models.PortfolioLink{}, fmt.Errorf("update portfolio link: %w", err)
	}
	return item, nil
}

func (r *CandidateRepository) DeletePortfolioLink(ctx context.Context, candidateID, linkID string) error {
	result, err := r.pool.Exec(ctx, `
		DELETE FROM candidate_portfolio_links
		WHERE candidate_id = $1 AND id = $2
	`, candidateID, linkID)
	if err != nil {
		return fmt.Errorf("delete portfolio link: %w", err)
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// Résumés --------------------------------------------------------------------

func (r *CandidateRepository) ListResumes(ctx context.Context, candidateID string) ([]models.Resume, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			id::text, original_filename, mime_type, size_bytes,
			is_default, TO_CHAR(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		FROM candidate_resumes
		WHERE candidate_id = $1 AND archived_at IS NULL
		ORDER BY is_default DESC, created_at DESC
	`, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list candidate resumes: %w", err)
	}
	defer rows.Close()

	items := make([]models.Resume, 0)
	for rows.Next() {
		var item models.Resume
		if err := rows.Scan(
			&item.ID, &item.OriginalFilename, &item.MIMEType,
			&item.SizeBytes, &item.IsDefault, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan candidate resume: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate resumes: %w", err)
	}
	return items, nil
}

func (r *CandidateRepository) CreateResume(ctx context.Context, candidateID, storagePath, originalFilename, mimeType string, sizeBytes int64) (models.ResumeRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return models.ResumeRecord{}, fmt.Errorf("begin resume creation: %w", err)
	}
	defer tx.Rollback(ctx)

	// Lock the parent candidate row so concurrent uploads cannot both become default.
	var lockedID string
	if err := tx.QueryRow(ctx, `
		SELECT user_id::text FROM candidate_profiles WHERE user_id = $1 FOR UPDATE
	`, candidateID).Scan(&lockedID); err != nil {
		return models.ResumeRecord{}, fmt.Errorf("lock candidate for resume creation: %w", err)
	}

	var item models.ResumeRecord
	err = tx.QueryRow(ctx, `
		INSERT INTO candidate_resumes (
			candidate_id, storage_bucket, storage_path,
			original_filename, mime_type, size_bytes, is_default
		)
		VALUES (
			$1, 'resumes', $2, $3, $4, $5,
			NOT EXISTS (
				SELECT 1 FROM candidate_resumes
				WHERE candidate_id = $1 AND archived_at IS NULL AND is_default = TRUE
			)
		)
		RETURNING
			id::text, candidate_id::text, storage_bucket, storage_path,
			original_filename, mime_type, size_bytes, is_default,
			COALESCE(TO_CHAR(archived_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), ''),
			TO_CHAR(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
	`, candidateID, storagePath, originalFilename, mimeType, sizeBytes).Scan(
		&item.ID, &item.CandidateID, &item.StorageBucket, &item.StoragePath,
		&item.OriginalFilename, &item.MIMEType, &item.SizeBytes,
		&item.IsDefault, &item.ArchivedAt, &item.CreatedAt,
	)
	if err != nil {
		return models.ResumeRecord{}, fmt.Errorf("insert candidate resume: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.ResumeRecord{}, fmt.Errorf("commit resume creation: %w", err)
	}
	return item, nil
}

func (r *CandidateRepository) GetResume(ctx context.Context, candidateID, resumeID string) (models.ResumeRecord, error) {
	var item models.ResumeRecord

	err := r.pool.QueryRow(ctx, `
		SELECT
			id::text, candidate_id::text, storage_bucket, storage_path,
			original_filename, mime_type, size_bytes, is_default,
			COALESCE(TO_CHAR(archived_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), ''),
			TO_CHAR(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		FROM candidate_resumes
		WHERE candidate_id = $1 AND id = $2 AND archived_at IS NULL
	`, candidateID, resumeID).Scan(
		&item.ID, &item.CandidateID, &item.StorageBucket, &item.StoragePath,
		&item.OriginalFilename, &item.MIMEType, &item.SizeBytes,
		&item.IsDefault, &item.ArchivedAt, &item.CreatedAt,
	)
	if err != nil {
		return models.ResumeRecord{}, fmt.Errorf("get candidate resume: %w", err)
	}
	return item, nil
}

func (r *CandidateRepository) SetDefaultResume(ctx context.Context, candidateID, resumeID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin default resume update: %w", err)
	}
	defer tx.Rollback(ctx)

	var lockedID string
	if err := tx.QueryRow(ctx, `
		SELECT user_id::text FROM candidate_profiles WHERE user_id = $1 FOR UPDATE
	`, candidateID).Scan(&lockedID); err != nil {
		return fmt.Errorf("lock candidate for default resume update: %w", err)
	}

	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM candidate_resumes
			WHERE id = $2 AND candidate_id = $1 AND archived_at IS NULL
		)
	`, candidateID, resumeID).Scan(&exists); err != nil {
		return fmt.Errorf("check resume ownership: %w", err)
	}
	if !exists {
		return pgx.ErrNoRows
	}

	if _, err := tx.Exec(ctx, `
		UPDATE candidate_resumes
		SET is_default = FALSE
		WHERE candidate_id = $1 AND archived_at IS NULL AND is_default = TRUE
	`, candidateID); err != nil {
		return fmt.Errorf("clear previous default resume: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE candidate_resumes
		SET is_default = TRUE
		WHERE candidate_id = $1 AND id = $2 AND archived_at IS NULL
	`, candidateID, resumeID); err != nil {
		return fmt.Errorf("set new default resume: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit default resume update: %w", err)
	}
	return nil
}

// ReplaceResume archives the old row and creates a new default row in one transaction.
// The caller must retain the old Storage object when oldWasUsed is true.
func (r *CandidateRepository) ReplaceResume(ctx context.Context, candidateID, oldResumeID, newStoragePath, originalFilename, mimeType string, sizeBytes int64) (newResumeID, oldStoragePath string, oldWasUsed bool, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", "", false, fmt.Errorf("begin resume replacement: %w", err)
	}
	defer tx.Rollback(ctx)

	var lockedID string
	if err := tx.QueryRow(ctx, `
		SELECT user_id::text FROM candidate_profiles WHERE user_id = $1 FOR UPDATE
	`, candidateID).Scan(&lockedID); err != nil {
		return "", "", false, fmt.Errorf("lock candidate for resume replacement: %w", err)
	}

	var old models.ResumeRecord
	if err := tx.QueryRow(ctx, `
		SELECT id::text, storage_path
		FROM candidate_resumes
		WHERE id = $1 AND candidate_id = $2 AND archived_at IS NULL
		FOR UPDATE
	`, oldResumeID, candidateID).Scan(&old.ID, &old.StoragePath); err != nil {
		return "", "", false, fmt.Errorf("find resume to replace: %w", err)
	}

	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM applications
			WHERE candidate_id = $1 AND resume_id = $2
		)
	`, candidateID, oldResumeID).Scan(&oldWasUsed); err != nil {
		return "", "", false, fmt.Errorf("check whether old resume is referenced: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE candidate_resumes
		SET is_default = FALSE
		WHERE candidate_id = $1 AND archived_at IS NULL AND is_default = TRUE
	`, candidateID); err != nil {
		return "", "", false, fmt.Errorf("clear default before resume replacement: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE candidate_resumes
		SET archived_at = NOW(), is_default = FALSE
		WHERE id = $1 AND candidate_id = $2 AND archived_at IS NULL
	`, oldResumeID, candidateID); err != nil {
		return "", "", false, fmt.Errorf("archive old resume: %w", err)
	}

	if err := tx.QueryRow(ctx, `
		INSERT INTO candidate_resumes (
			candidate_id, storage_bucket, storage_path,
			original_filename, mime_type, size_bytes, is_default
		)
		VALUES ($1, 'resumes', $2, $3, $4, $5, TRUE)
		RETURNING id::text
	`, candidateID, newStoragePath, originalFilename, mimeType, sizeBytes).Scan(&newResumeID); err != nil {
		return "", "", false, fmt.Errorf("insert replacement resume: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", "", false, fmt.Errorf("commit resume replacement: %w", err)
	}

	return newResumeID, old.StoragePath, oldWasUsed, nil
}

// ArchiveResume hides a resume from the active list without destroying application history.
// It returns the Storage path and whether an application still references the resume.
func (r *CandidateRepository) ArchiveResume(ctx context.Context, candidateID, resumeID string) (storagePath string, isUsed bool, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", false, fmt.Errorf("begin resume archive: %w", err)
	}
	defer tx.Rollback(ctx)

	var lockedID string
	if err := tx.QueryRow(ctx, `
		SELECT user_id::text FROM candidate_profiles WHERE user_id = $1 FOR UPDATE
	`, candidateID).Scan(&lockedID); err != nil {
		return "", false, fmt.Errorf("lock candidate for resume archive: %w", err)
	}

	var wasDefault bool
	if err := tx.QueryRow(ctx, `
		SELECT storage_path, is_default
		FROM candidate_resumes
		WHERE id = $1 AND candidate_id = $2 AND archived_at IS NULL
		FOR UPDATE
	`, resumeID, candidateID).Scan(&storagePath, &wasDefault); err != nil {
		return "", false, fmt.Errorf("find resume to archive: %w", err)
	}

	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM applications
			WHERE candidate_id = $1 AND resume_id = $2
		)
	`, candidateID, resumeID).Scan(&isUsed); err != nil {
		return "", false, fmt.Errorf("check resume application references: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE candidate_resumes
		SET archived_at = NOW(), is_default = FALSE
		WHERE id = $1 AND candidate_id = $2 AND archived_at IS NULL
	`, resumeID, candidateID); err != nil {
		return "", false, fmt.Errorf("archive candidate resume: %w", err)
	}

	if wasDefault {
		var nextID string
		err := tx.QueryRow(ctx, `
			SELECT id::text
			FROM candidate_resumes
			WHERE candidate_id = $1 AND archived_at IS NULL
			ORDER BY created_at DESC
			LIMIT 1
		`, candidateID).Scan(&nextID)

		if err == nil {
			if _, err := tx.Exec(ctx, `
				UPDATE candidate_resumes
				SET is_default = TRUE
				WHERE id = $1 AND candidate_id = $2
			`, nextID, candidateID); err != nil {
				return "", false, fmt.Errorf("choose replacement default resume: %w", err)
			}
		} else if err != pgx.ErrNoRows {
			return "", false, fmt.Errorf("find replacement default resume: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", false, fmt.Errorf("commit resume archive: %w", err)
	}
	return storagePath, isUsed, nil
}

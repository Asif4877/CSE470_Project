package services

import (
	"crypto/rand"
	"encoding/hex"

	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/storage"
)

const (
	resumeBucket  = "resumes"
	maxResumeSize = 10 * 1024 * 1024 // 10 MiB
)

type CandidateService struct {
	repo    *repositories.CandidateRepository
	storage *storage.SupabaseStorage
}

func NewCandidateService(
	repo *repositories.CandidateRepository,
	storageClient *storage.SupabaseStorage,
) *CandidateService {
	return &CandidateService{
		repo:    repo,
		storage: storageClient,
	}
}

// ValidationError represents invalid user input.
// The controller can distinguish these errors from internal server errors.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func invalid(message string) error {
	return &ValidationError{Message: message}
}

var uuidPattern = regexp.MustCompile(
	`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
)

func validateUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

func (s *CandidateService) ensureCandidate(
	ctx context.Context,
	candidateID string,
) error {
	if !validateUUID(candidateID) {
		return invalid("Invalid candidate account.")
	}

	if err := s.repo.EnsureCandidate(ctx, candidateID); err != nil {
		return fmt.Errorf("ensure candidate: %w", err)
	}

	return nil
}

func trim(value string) string {
	return strings.TrimSpace(value)
}

func checkLength(value, field string, maximum int) error {
	if len(value) > maximum {
		return invalid(fmt.Sprintf("%s must not exceed %d characters.", field, maximum))
	}
	return nil
}

// Profile --------------------------------------------------------------------

func (s *CandidateService) GetProfile(
	ctx context.Context,
	candidateID string,
) (models.CandidateProfile, error) {
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.CandidateProfile{}, err
	}

	profile, err := s.repo.GetProfile(ctx, candidateID)
	if err != nil {
		return models.CandidateProfile{}, fmt.Errorf("get profile: %w", err)
	}

	return profile, nil
}

func (s *CandidateService) UpdateProfile(
	ctx context.Context,
	candidateID string,
	input models.CandidateProfileInput,
) (models.CandidateProfile, error) {
	input.FullName = trim(input.FullName)
	input.Phone = trim(input.Phone)
	input.Headline = trim(input.Headline)
	input.Summary = trim(input.Summary)
	input.DepartmentID = trim(input.DepartmentID)
	input.City = trim(input.City)
	input.Country = trim(input.Country)

	if input.FullName == "" {
		return models.CandidateProfile{}, invalid("Full name is required.")
	}
	if err := checkLength(input.FullName, "Full name", 150); err != nil {
		return models.CandidateProfile{}, err
	}
	if err := checkLength(input.Phone, "Phone number", 40); err != nil {
		return models.CandidateProfile{}, err
	}
	if err := checkLength(input.Headline, "Headline", 150); err != nil {
		return models.CandidateProfile{}, err
	}
	if err := checkLength(input.Summary, "Summary", 5000); err != nil {
		return models.CandidateProfile{}, err
	}
	if err := checkLength(input.City, "City", 100); err != nil {
		return models.CandidateProfile{}, err
	}
	if err := checkLength(input.Country, "Country", 100); err != nil {
		return models.CandidateProfile{}, err
	}

	if input.GraduationYear != 0 &&
		(input.GraduationYear < 1900 || input.GraduationYear > 2200) {
		return models.CandidateProfile{}, invalid("Enter a valid graduation year.")
	}

	if input.YearsExperience < 0 || input.YearsExperience > 80 {
		return models.CandidateProfile{}, invalid("Years of experience must be between 0 and 80.")
	}

	if input.DepartmentID != "" && !validateUUID(input.DepartmentID) {
		return models.CandidateProfile{}, invalid("Select a valid department.")
	}

	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.CandidateProfile{}, err
	}

	if err := s.repo.UpsertProfile(ctx, candidateID, input); err != nil {
		return models.CandidateProfile{}, fmt.Errorf("update profile: %w", err)
	}

	return s.repo.GetProfile(ctx, candidateID)
}

func (s *CandidateService) ListDepartments(
	ctx context.Context,
) ([]models.Department, error) {
	return s.repo.ListDepartments(ctx)
}

// Education ------------------------------------------------------------------

func validateOptionalDate(value, field string) error {
	if value == "" {
		return nil
	}

	if _, err := time.Parse("2006-01-02", value); err != nil {
		return invalid(field + " must use YYYY-MM-DD format.")
	}

	return nil
}

func validateEducation(input *models.EducationInput) error {
	input.Institution = trim(input.Institution)
	input.Degree = trim(input.Degree)
	input.FieldOfStudy = trim(input.FieldOfStudy)
	input.DepartmentID = trim(input.DepartmentID)
	input.StartDate = trim(input.StartDate)
	input.EndDate = trim(input.EndDate)
	input.Grade = trim(input.Grade)
	input.Description = trim(input.Description)

	if input.Institution == "" {
		return invalid("Institution is required.")
	}

	if err := checkLength(input.Institution, "Institution", 200); err != nil {
		return err
	}
	if err := checkLength(input.Degree, "Degree", 150); err != nil {
		return err
	}
	if err := checkLength(input.FieldOfStudy, "Field of study", 150); err != nil {
		return err
	}
	if err := checkLength(input.Grade, "Grade", 50); err != nil {
		return err
	}
	if err := checkLength(input.Description, "Education description", 3000); err != nil {
		return err
	}

	if input.DepartmentID != "" && !validateUUID(input.DepartmentID) {
		return invalid("Select a valid department.")
	}

	if err := validateOptionalDate(input.StartDate, "Start date"); err != nil {
		return err
	}
	if err := validateOptionalDate(input.EndDate, "End date"); err != nil {
		return err
	}

	if input.StartDate != "" && input.EndDate != "" &&
		input.EndDate < input.StartDate {
		return invalid("Education end date cannot be earlier than its start date.")
	}

	if input.GraduationYear != 0 &&
		(input.GraduationYear < 1900 || input.GraduationYear > 2200) {
		return invalid("Enter a valid graduation year.")
	}

	return nil
}

func (s *CandidateService) ListEducation(
	ctx context.Context,
	candidateID string,
) ([]models.Education, error) {
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return nil, err
	}
	return s.repo.ListEducation(ctx, candidateID)
}

func (s *CandidateService) CreateEducation(
	ctx context.Context,
	candidateID string,
	input models.EducationInput,
) (models.Education, error) {
	if err := validateEducation(&input); err != nil {
		return models.Education{}, err
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.Education{}, err
	}
	return s.repo.CreateEducation(ctx, candidateID, input)
}

func (s *CandidateService) UpdateEducation(
	ctx context.Context,
	candidateID, educationID string,
	input models.EducationInput,
) (models.Education, error) {
	if !validateUUID(educationID) {
		return models.Education{}, invalid("Invalid education record.")
	}
	if err := validateEducation(&input); err != nil {
		return models.Education{}, err
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.Education{}, err
	}
	return s.repo.UpdateEducation(ctx, candidateID, educationID, input)
}

func (s *CandidateService) DeleteEducation(
	ctx context.Context,
	candidateID, educationID string,
) error {
	if !validateUUID(educationID) {
		return invalid("Invalid education record.")
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return err
	}
	return s.repo.DeleteEducation(ctx, candidateID, educationID)
}

// Experience -----------------------------------------------------------------

func validateExperience(input *models.ExperienceInput) error {
	input.Organization = trim(input.Organization)
	input.JobTitle = trim(input.JobTitle)
	input.EmploymentType = trim(input.EmploymentType)
	input.City = trim(input.City)
	input.Country = trim(input.Country)
	input.StartDate = trim(input.StartDate)
	input.EndDate = trim(input.EndDate)
	input.Description = trim(input.Description)

	if input.Organization == "" {
		return invalid("Organization name is required.")
	}
	if input.JobTitle == "" {
		return invalid("Job title is required.")
	}

	if err := checkLength(input.Organization, "Organization name", 200); err != nil {
		return err
	}
	if err := checkLength(input.JobTitle, "Job title", 150); err != nil {
		return err
	}
	if err := checkLength(input.EmploymentType, "Employment type", 80); err != nil {
		return err
	}
	if err := checkLength(input.City, "City", 100); err != nil {
		return err
	}
	if err := checkLength(input.Country, "Country", 100); err != nil {
		return err
	}
	if err := checkLength(input.Description, "Experience description", 3000); err != nil {
		return err
	}

	if err := validateOptionalDate(input.StartDate, "Start date"); err != nil {
		return err
	}
	if err := validateOptionalDate(input.EndDate, "End date"); err != nil {
		return err
	}

	if input.IsCurrent {
		input.EndDate = ""
	}

	if input.StartDate != "" && input.EndDate != "" &&
		input.EndDate < input.StartDate {
		return invalid("Experience end date cannot be earlier than its start date.")
	}

	return nil
}

func (s *CandidateService) ListExperience(
	ctx context.Context,
	candidateID string,
) ([]models.Experience, error) {
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return nil, err
	}
	return s.repo.ListExperience(ctx, candidateID)
}

func (s *CandidateService) CreateExperience(
	ctx context.Context,
	candidateID string,
	input models.ExperienceInput,
) (models.Experience, error) {
	if err := validateExperience(&input); err != nil {
		return models.Experience{}, err
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.Experience{}, err
	}
	return s.repo.CreateExperience(ctx, candidateID, input)
}

func (s *CandidateService) UpdateExperience(
	ctx context.Context,
	candidateID, experienceID string,
	input models.ExperienceInput,
) (models.Experience, error) {
	if !validateUUID(experienceID) {
		return models.Experience{}, invalid("Invalid experience record.")
	}
	if err := validateExperience(&input); err != nil {
		return models.Experience{}, err
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.Experience{}, err
	}
	return s.repo.UpdateExperience(ctx, candidateID, experienceID, input)
}

func (s *CandidateService) DeleteExperience(
	ctx context.Context,
	candidateID, experienceID string,
) error {
	if !validateUUID(experienceID) {
		return invalid("Invalid experience record.")
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return err
	}
	return s.repo.DeleteExperience(ctx, candidateID, experienceID)
}

// Skills ---------------------------------------------------------------------

func (s *CandidateService) ListSkills(
	ctx context.Context,
	search string,
	limit int,
) ([]models.Skill, error) {
	return s.repo.ListSkills(ctx, trim(search), limit)
}

func (s *CandidateService) ListCandidateSkills(
	ctx context.Context,
	candidateID string,
) ([]models.CandidateSkill, error) {
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return nil, err
	}
	return s.repo.ListCandidateSkills(ctx, candidateID)
}

func (s *CandidateService) AddCandidateSkill(
	ctx context.Context,
	candidateID string,
	input models.CandidateSkillInput,
) error {
	input.SkillID = trim(input.SkillID)
	input.ProficiencyLevel = strings.ToLower(trim(input.ProficiencyLevel))

	if !validateUUID(input.SkillID) {
		return invalid("Select a valid skill.")
	}

	switch input.ProficiencyLevel {
	case "", "beginner", "intermediate", "advanced", "expert":
		// Valid values.
	default:
		return invalid("Proficiency must be beginner, intermediate, advanced, or expert.")
	}

	if input.YearsExperience < 0 || input.YearsExperience > 80 {
		return invalid("Skill experience must be between 0 and 80 years.")
	}

	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return err
	}

	return s.repo.AddCandidateSkill(ctx, candidateID, input)
}

func (s *CandidateService) DeleteCandidateSkill(
	ctx context.Context,
	candidateID, skillID string,
) error {
	if !validateUUID(skillID) {
		return invalid("Invalid skill.")
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return err
	}
	return s.repo.DeleteCandidateSkill(ctx, candidateID, skillID)
}

// Portfolio links ------------------------------------------------------------

func validatePortfolioURL(value string) error {
	parsed, err := url.ParseRequestURI(value)
	if err != nil {
		return invalid("Enter a valid portfolio URL.")
	}

	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return invalid("Portfolio URLs must begin with https:// or http://.")
	}

	if parsed.Host == "" {
		return invalid("Enter a valid portfolio URL.")
	}

	return nil
}

func validatePortfolioLink(input *models.PortfolioLinkInput) error {
	input.Label = trim(input.Label)
	input.URL = trim(input.URL)

	if input.Label == "" {
		return invalid("Portfolio link label is required.")
	}
	if err := checkLength(input.Label, "Portfolio link label", 100); err != nil {
		return err
	}
	if err := checkLength(input.URL, "Portfolio URL", 2048); err != nil {
		return err
	}

	return validatePortfolioURL(input.URL)
}

func (s *CandidateService) ListPortfolioLinks(
	ctx context.Context,
	candidateID string,
) ([]models.PortfolioLink, error) {
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return nil, err
	}
	return s.repo.ListPortfolioLinks(ctx, candidateID)
}

func (s *CandidateService) CreatePortfolioLink(
	ctx context.Context,
	candidateID string,
	input models.PortfolioLinkInput,
) (models.PortfolioLink, error) {
	if err := validatePortfolioLink(&input); err != nil {
		return models.PortfolioLink{}, err
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.PortfolioLink{}, err
	}
	return s.repo.CreatePortfolioLink(ctx, candidateID, input)
}

func (s *CandidateService) UpdatePortfolioLink(
	ctx context.Context,
	candidateID, linkID string,
	input models.PortfolioLinkInput,
) (models.PortfolioLink, error) {
	if !validateUUID(linkID) {
		return models.PortfolioLink{}, invalid("Invalid portfolio link.")
	}
	if err := validatePortfolioLink(&input); err != nil {
		return models.PortfolioLink{}, err
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.PortfolioLink{}, err
	}
	return s.repo.UpdatePortfolioLink(ctx, candidateID, linkID, input)
}

func (s *CandidateService) DeletePortfolioLink(
	ctx context.Context,
	candidateID, linkID string,
) error {
	if !validateUUID(linkID) {
		return invalid("Invalid portfolio link.")
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return err
	}
	return s.repo.DeletePortfolioLink(ctx, candidateID, linkID)
}

// Résumés --------------------------------------------------------------------

func validateResumeFile(
	filename string,
	declaredContentType string,
	fileData []byte,
) (string, error) {
	filename = strings.ReplaceAll(filename, "\\", "/")
	filename = filepath.Base(filename)
	filename = trim(filename)

	if filename == "" || filename == "." {
		return "", invalid("Choose a PDF file.")
	}

	if !strings.EqualFold(filepath.Ext(filename), ".pdf") {
		return "", invalid("Only PDF résumé files are accepted.")
	}

	if len(fileData) == 0 {
		return "", invalid("The selected file is empty.")
	}

	if len(fileData) > maxResumeSize {
		return "", invalid("The résumé file must not exceed 10 MiB.")
	}

	// The PDF header is checked as a basic file-content check.
	// A filename or MIME header alone is not sufficient validation.
	if len(fileData) < 5 || string(fileData[:5]) != "%PDF-" {
		return "", invalid("The selected file does not appear to be a valid PDF.")
	}

	declaredContentType = strings.ToLower(trim(declaredContentType))
	if declaredContentType != "" &&
		declaredContentType != "application/pdf" &&
		declaredContentType != "application/octet-stream" {
		return "", invalid("The uploaded file must have PDF content type.")
	}

	return filename, nil
}

func newResumeStoragePath(candidateID string) (string, error) {
	// crypto/rand gives each upload an unpredictable object name.
	randomBytes := make([]byte, 16)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate unique resume filename: %w", err)
	}

	return candidateID + "/resume-" + hex.EncodeToString(randomBytes) + ".pdf", nil
}

func (s *CandidateService) UploadResume(
	ctx context.Context,
	candidateID string,
	accessToken string,
	filename string,
	contentType string,
	fileData []byte,
) (models.ResumeRecord, error) {
	filename, err := validateResumeFile(filename, contentType, fileData)
	if err != nil {
		return models.ResumeRecord{}, err
	}

	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.ResumeRecord{}, err
	}

	objectPath, err := newResumeStoragePath(candidateID)
	if err != nil {
		return models.ResumeRecord{}, err
	}

	if err := s.storage.Upload(
		ctx,
		accessToken,
		resumeBucket,
		objectPath,
		"application/pdf",
		fileData,
	); err != nil {
		return models.ResumeRecord{}, fmt.Errorf("upload résumé file: %w", err)
	}

	record, err := s.repo.CreateResume(
		ctx,
		candidateID,
		objectPath,
		filename,
		"application/pdf",
		int64(len(fileData)),
	)
	if err != nil {
		// Best-effort cleanup if the database insert fails.
		_ = s.storage.Delete(ctx, accessToken, resumeBucket, objectPath)
		return models.ResumeRecord{}, fmt.Errorf("save résumé metadata: %w", err)
	}

	return record, nil
}

func (s *CandidateService) ListResumes(
	ctx context.Context,
	candidateID string,
) ([]models.Resume, error) {
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return nil, err
	}
	return s.repo.ListResumes(ctx, candidateID)
}

func (s *CandidateService) SetDefaultResume(
	ctx context.Context,
	candidateID, resumeID string,
) error {
	if !validateUUID(resumeID) {
		return invalid("Invalid résumé.")
	}
	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return err
	}
	return s.repo.SetDefaultResume(ctx, candidateID, resumeID)
}

func (s *CandidateService) GetResumeDownloadURL(
	ctx context.Context,
	candidateID, accessToken, resumeID string,
) (string, error) {
	if !validateUUID(resumeID) {
		return "", invalid("Invalid résumé.")
	}

	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return "", err
	}

	record, err := s.repo.GetResume(ctx, candidateID, resumeID)
	if err != nil {
		return "", fmt.Errorf("find résumé: %w", err)
	}

	signedURL, err := s.storage.CreateSignedURL(
		ctx,
		accessToken,
		record.StorageBucket,
		record.StoragePath,
		300,
	)
	if err != nil {
		return "", fmt.Errorf("generate résumé download link: %w", err)
	}

	return signedURL, nil
}

func (s *CandidateService) ReplaceResume(
	ctx context.Context,
	candidateID, accessToken, oldResumeID string,
	filename, contentType string,
	fileData []byte,
) (models.ResumeRecord, error) {
	filename, err := validateResumeFile(filename, contentType, fileData)
	if err != nil {
		return models.ResumeRecord{}, err
	}

	if !validateUUID(oldResumeID) {
		return models.ResumeRecord{}, invalid("Invalid résumé to replace.")
	}

	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return models.ResumeRecord{}, err
	}

	oldRecord, err := s.repo.GetResume(ctx, candidateID, oldResumeID)
	if err != nil {
		return models.ResumeRecord{}, fmt.Errorf("find résumé to replace: %w", err)
	}

	newPath, err := newResumeStoragePath(candidateID)
	if err != nil {
		return models.ResumeRecord{}, err
	}

	if err := s.storage.Upload(
		ctx,
		accessToken,
		resumeBucket,
		newPath,
		"application/pdf",
		fileData,
	); err != nil {
		return models.ResumeRecord{}, fmt.Errorf("upload replacement résumé: %w", err)
	}

	newID, oldPath, oldWasUsed, err := s.repo.ReplaceResume(
		ctx,
		candidateID,
		oldResumeID,
		newPath,
		filename,
		"application/pdf",
		int64(len(fileData)),
	)
	if err != nil {
		_ = s.storage.Delete(ctx, accessToken, resumeBucket, newPath)
		return models.ResumeRecord{}, fmt.Errorf("replace résumé metadata: %w", err)
	}

	newRecord, err := s.repo.GetResume(ctx, candidateID, newID)
	if err != nil {
		return models.ResumeRecord{}, fmt.Errorf("retrieve replacement résumé: %w", err)
	}

	// Never delete the old file if an application references it.
	if !oldWasUsed {
		if err := s.storage.Delete(
			ctx,
			accessToken,
			oldRecord.StorageBucket,
			oldPath,
		); err != nil {
			return newRecord, fmt.Errorf(
				"replacement was saved, but the previous unreferenced file could not be removed: %w",
				err,
			)
		}
	}

	return newRecord, nil
}

func (s *CandidateService) DeleteResume(
	ctx context.Context,
	candidateID, accessToken, resumeID string,
) error {
	if !validateUUID(resumeID) {
		return invalid("Invalid résumé.")
	}

	if err := s.ensureCandidate(ctx, candidateID); err != nil {
		return err
	}

	storagePath, isUsed, err := s.repo.ArchiveResume(
		ctx,
		candidateID,
		resumeID,
	)
	if err != nil {
		return fmt.Errorf("archive résumé: %w", err)
	}

	// An application may still refer to this résumé, so preserve its file.
	if isUsed {
		return nil
	}

	if err := s.storage.Delete(
		ctx,
		accessToken,
		resumeBucket,
		storagePath,
	); err != nil {
		return fmt.Errorf(
			"résumé was archived, but its Storage object could not be removed: %w",
			err,
		)
	}

	return nil
}

// Used to distinguish an absent database record from other failures.
func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

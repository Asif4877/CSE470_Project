package services

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

var (
	ErrInvalidApplicationID = errors.New(
		"invalid application or job ID",
	)

	ErrInvalidApplicationRequest = errors.New(
		"invalid application request",
	)

	ErrMissingRequiredAnswers = errors.New(
		"please answer all required screening questions",
	)

	ErrInvalidScreeningAnswer = errors.New(
		"one or more screening answers are invalid",
	)

	ErrApplicationRepositoryUnavailable = errors.New(
		"application repository is unavailable",
	)

	ErrJobNotAcceptingApplications = repositories.ErrApplicationJobUnavailable

	ErrAlreadyApplied = repositories.ErrApplicationAlreadyExists

	ErrResumeUnavailable = repositories.ErrApplicationResumeUnavailable
)

// ------------------------------------------------------------
// REPOSITORY INTERFACE
// ------------------------------------------------------------

type applicationRepository interface {
	GetScreeningQuestions(
		ctx context.Context,
		jobID string,
	) ([]models.ApplicationScreeningQuestion, error)

	SubmitApplication(
		ctx context.Context,
		candidateID string,
		jobID string,
		resumeID string,
		coverLetter string,
		answers []models.ValidatedApplicationAnswer,
	) (models.ApplicationSubmissionResult, error)
}

// applicationTrackerRepository handles candidate application retrieval.
//
// It is separate from applicationRepository so that existing application
// submission test doubles do not need to implement the tracker operation.
type applicationTrackerRepository interface {
	ListCandidateApplications(
		ctx context.Context,
		candidateID string,
	) ([]models.CandidateApplicationTrackerItem, error)
}

var ErrApplicationTrackerUnavailable = errors.New(
	"application tracker repository is unavailable",
)

// ------------------------------------------------------------
// SERVICE
// ------------------------------------------------------------

type ApplicationService struct {
	repository applicationRepository
}

func NewApplicationService(
	repository applicationRepository,
) *ApplicationService {

	return &ApplicationService{
		repository: repository,
	}
}

// ------------------------------------------------------------
// GET SCREENING QUESTIONS
// ------------------------------------------------------------

func (s *ApplicationService) GetScreeningQuestions(
	ctx context.Context,
	jobID string,
) ([]models.ApplicationScreeningQuestion, error) {

	if !validateUUID(jobID) {
		return nil, ErrInvalidApplicationID
	}

	questions, err := s.repository.GetScreeningQuestions(
		ctx,
		jobID,
	)

	if err != nil {
		return nil, err
	}

	if questions == nil {
		questions = make(
			[]models.ApplicationScreeningQuestion,
			0,
		)
	}

	return questions, nil
}

// ------------------------------------------------------------
// SUBMIT APPLICATION
// ------------------------------------------------------------

func (s *ApplicationService) SubmitApplication(
	ctx context.Context,
	candidateID string,
	jobID string,
	request models.SubmitApplicationRequest,
) (models.ApplicationSubmissionResult, error) {

	var emptyResult models.ApplicationSubmissionResult

	if !validateUUID(candidateID) ||
		!validateUUID(jobID) {

		return emptyResult, ErrInvalidApplicationID
	}

	if !validateUUID(request.ResumeID) {
		return emptyResult, ErrInvalidApplicationRequest
	}

	coverLetter := strings.TrimSpace(
		request.CoverLetter,
	)

	if len(coverLetter) > 10000 {
		return emptyResult, ErrInvalidApplicationRequest
	}

	// Retrieve the authoritative question list from the DB.

	questions, err := s.repository.GetScreeningQuestions(
		ctx,
		jobID,
	)

	if err != nil {
		return emptyResult, err
	}

	// Validate and normalize every submitted answer.

	validatedAnswers, err := validateScreeningAnswers(
		questions,
		request.Answers,
	)

	if err != nil {
		return emptyResult, err
	}

	// The repository performs the actual transaction and
	// rechecks job availability, résumé ownership and
	// duplicate applications.

	return s.repository.SubmitApplication(
		ctx,
		candidateID,
		jobID,
		request.ResumeID,
		coverLetter,
		validatedAnswers,
	)
}

// ------------------------------------------------------------
// SCREENING ANSWER VALIDATION
// ------------------------------------------------------------

func validateScreeningAnswers(
	questions []models.ApplicationScreeningQuestion,
	submitted []models.ApplicationAnswerInput,
) ([]models.ValidatedApplicationAnswer, error) {

	questionMap := make(
		map[string]models.ApplicationScreeningQuestion,
		len(questions),
	)

	for _, question := range questions {
		questionMap[question.ID] = question
	}

	answerMap := make(
		map[string]models.ApplicationAnswerInput,
		len(submitted),
	)

	if len(submitted) > 100 {
		return nil, ErrInvalidScreeningAnswer
	}

	for _, answer := range submitted {

		if !validateUUID(answer.QuestionID) {
			return nil, ErrInvalidScreeningAnswer
		}

		if _, exists := questionMap[answer.QuestionID]; !exists {
			return nil, ErrInvalidScreeningAnswer
		}

		if _, duplicate := answerMap[answer.QuestionID]; duplicate {
			return nil, ErrInvalidScreeningAnswer
		}

		answerMap[answer.QuestionID] = answer
	}

	validated := make(
		[]models.ValidatedApplicationAnswer,
		0,
		len(submitted),
	)

	for _, question := range questions {

		input, exists := answerMap[question.ID]

		if !exists {

			if question.IsRequired {
				return nil, ErrMissingRequiredAnswers
			}

			continue
		}

		answer, answered, err := normalizeScreeningAnswer(
			question,
			input,
		)

		if err != nil {
			return nil, err
		}

		if !answered {

			if question.IsRequired {
				return nil, ErrMissingRequiredAnswers
			}

			continue
		}

		validated = append(
			validated,
			answer,
		)
	}

	return validated, nil
}

// ------------------------------------------------------------
// NORMALIZE ONE ANSWER
// ------------------------------------------------------------

func normalizeScreeningAnswer(
	question models.ApplicationScreeningQuestion,
	input models.ApplicationAnswerInput,
) (models.ValidatedApplicationAnswer, bool, error) {

	result := models.ValidatedApplicationAnswer{
		QuestionID: question.ID,
	}

	hasJSON := len(strings.TrimSpace(
		string(input.AnswerJSON),
	)) > 0 && string(input.AnswerJSON) != "null"

	var text string

	hasText := false

	if input.AnswerText != nil {

		text = strings.TrimSpace(
			*input.AnswerText,
		)

		hasText = text != ""
	}

	switch question.QuestionType {

	case "short_text":

		if hasJSON {
			return result, false, ErrInvalidScreeningAnswer
		}

		if !hasText {
			return result, false, nil
		}

		if len(text) > 2000 {
			return result, false, ErrInvalidScreeningAnswer
		}

		result.AnswerText = &text

		return result, true, nil

	case "long_text":

		if hasJSON {
			return result, false, ErrInvalidScreeningAnswer
		}

		if !hasText {
			return result, false, nil
		}

		if len(text) > 10000 {
			return result, false, ErrInvalidScreeningAnswer
		}

		result.AnswerText = &text

		return result, true, nil

	case "yes_no":

		if hasJSON {
			return result, false, ErrInvalidScreeningAnswer
		}

		if !hasText {
			return result, false, nil
		}

		text = strings.ToLower(text)

		if text != "yes" && text != "no" {
			return result, false, ErrInvalidScreeningAnswer
		}

		result.AnswerText = &text

		return result, true, nil

	case "single_choice":

		if hasJSON {
			return result, false, ErrInvalidScreeningAnswer
		}

		if !hasText {
			return result, false, nil
		}

		if !containsOption(question.Options, text) {
			return result, false, ErrInvalidScreeningAnswer
		}

		result.AnswerText = &text

		return result, true, nil

	case "multiple_choice":

		if hasText {
			return result, false, ErrInvalidScreeningAnswer
		}

		if !hasJSON {
			return result, false, nil
		}

		var selections []string

		if err := json.Unmarshal(
			input.AnswerJSON,
			&selections,
		); err != nil {

			return result, false, ErrInvalidScreeningAnswer
		}

		if len(selections) == 0 {
			return result, false, nil
		}

		if len(selections) > len(question.Options) {
			return result, false, ErrInvalidScreeningAnswer
		}

		seen := make(map[string]bool)

		for i := range selections {

			selections[i] = strings.TrimSpace(
				selections[i],
			)

			if selections[i] == "" ||
				!containsOption(question.Options, selections[i]) ||
				seen[selections[i]] {

				return result, false, ErrInvalidScreeningAnswer
			}

			seen[selections[i]] = true
		}

		normalizedJSON, err := json.Marshal(selections)

		if err != nil {
			return result, false, ErrInvalidScreeningAnswer
		}

		result.AnswerJSON = normalizedJSON

		return result, true, nil

	case "number":

		if hasJSON {
			return result, false, ErrInvalidScreeningAnswer
		}

		if !hasText {
			return result, false, nil
		}

		number, err := strconv.ParseFloat(text, 64)

		if err != nil ||
			math.IsNaN(number) ||
			math.IsInf(number, 0) {

			return result, false, ErrInvalidScreeningAnswer
		}

		result.AnswerText = &text

		return result, true, nil

	default:

		return result, false, ErrInvalidScreeningAnswer
	}
}

// ------------------------------------------------------------
// OPTION VALIDATION
// ------------------------------------------------------------

func containsOption(
	options []string,
	value string,
) bool {

	for _, option := range options {

		if value == option {
			return true
		}

	}

	return false
}

// ------------------------------------------------------------
// LIST CANDIDATE APPLICATIONS AND STATUS HISTORY
// ------------------------------------------------------------

func (s *ApplicationService) ListCandidateApplications(
	ctx context.Context,
	candidateID string,
) ([]models.CandidateApplicationTrackerItem, error) {

	// Validate the candidate identifier before querying the database.

	if !validateUUID(candidateID) {
		return nil, ErrInvalidApplicationID
	}

	// The tracker functionality is implemented by the actual
	// ApplicationRepository.

	repository, ok := s.repository.(applicationTrackerRepository)

	if !ok {
		return nil, ErrApplicationTrackerUnavailable
	}

	applications, err := repository.ListCandidateApplications(
		ctx,
		candidateID,
	)

	if err != nil {
		return nil, err
	}

	// Return an empty JSON array instead of null when there are no applications.

	if applications == nil {
		applications = make(
			[]models.CandidateApplicationTrackerItem,
			0,
		)
	}

	return applications, nil
}

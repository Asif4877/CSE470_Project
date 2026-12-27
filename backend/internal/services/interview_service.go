// MVC layer: SERVICE (business rules) for interview scheduling, booking,
// recruiter notes and joining the in-portal video room.
package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
)

const (
	interviewMaxSlotsPerRequest = 20
	interviewMinMinutes         = 10
	interviewMaxMinutes         = 240
	interviewJoinEarly          = 10 * time.Minute
	interviewJoinLate           = 30 * time.Minute
)

type interviewStore interface {
	CreateSlots(ctx context.Context, companyID, actorID, jobID string, slots []models.SlotTime, mode, instructions string, notify repositories.InterviewNotify) error
	ListSlots(ctx context.Context, companyID, jobID string) ([]models.InterviewSlot, error)
	DeleteSlot(ctx context.Context, companyID, slotID string) error
	ListRecruiterInterviews(ctx context.Context, companyID, status string) ([]models.RecruiterInterview, error)
	CandidateInterviews(ctx context.Context, candidateID string) ([]models.CandidateInterview, error)
	CandidateOffers(ctx context.Context, candidateID string) ([]models.InterviewOffer, error)
	Book(ctx context.Context, candidateID, applicationID, slotID, roomID string, notify repositories.InterviewNotify) (string, error)
	Cancel(ctx context.Context, interviewID, userID, companyID string, byCandidate bool, notify repositories.InterviewNotify) error
	SaveNotes(ctx context.Context, companyID, interviewID string, req models.InterviewNotesRequest) error
	Access(ctx context.Context, interviewID, userID string) (*models.InterviewAccess, error)
}

type InterviewService struct {
	store interviewStore
	scope *RecruiterScope
	now   func() time.Time
}

func NewInterviewService(store interviewStore, scope *RecruiterScope) *InterviewService {
	return &InterviewService{store: store, scope: scope, now: time.Now}
}

// interviewValidateSlots checks an offer of interview times (pure, unit-tested).
func interviewValidateSlots(req models.CreateSlotsRequest, now time.Time) ([]models.SlotTime, string, string, error) {
	mode := strings.TrimSpace(req.Mode)

	switch mode {
	case "":
		mode = models.InterviewModeVideo
	case "video", "in_person", "phone":
	default:
		return nil, "", "", apperrors.Validation("mode must be video, in_person or phone")
	}

	instructions := strings.TrimSpace(req.Instructions)

	if TrimmedLength(instructions) > 1000 {
		return nil, "", "", apperrors.Validation("instructions must be at most 1000 characters")
	}

	if len(req.Slots) < 1 || len(req.Slots) > interviewMaxSlotsPerRequest {
		return nil, "", "", apperrors.Validation("offer between 1 and 20 time slots at a time")
	}

	slots := append([]models.SlotTime(nil), req.Slots...)

	sort.Slice(slots, func(i, j int) bool { return slots[i].StartsAt.Before(slots[j].StartsAt) })

	for i, s := range slots {
		if !s.StartsAt.After(now) {
			return nil, "", "", apperrors.Validation("every slot must start in the future")
		}

		length := s.EndsAt.Sub(s.StartsAt)

		if length < interviewMinMinutes*time.Minute || length > interviewMaxMinutes*time.Minute {
			return nil, "", "", apperrors.Validation("each slot must last between 10 minutes and 4 hours")
		}

		if i > 0 && s.StartsAt.Before(slots[i-1].EndsAt) {
			return nil, "", "", apperrors.Validation("the slots in this request overlap each other")
		}
	}

	return slots, mode, instructions, nil
}

// interviewCanJoin reports whether the video room is open (pure, unit-tested):
// from 10 minutes before the start until 30 minutes after the end.
func interviewCanJoin(status, mode, provider string, start, end, now time.Time) bool {
	return status == "scheduled" && mode == models.InterviewModeVideo &&
		provider == models.VideoProviderWebRTC &&
		!now.Before(start.Add(-interviewJoinEarly)) && !now.After(end.Add(interviewJoinLate))
}

func interviewValidateNotes(req models.InterviewNotesRequest) (models.InterviewNotesRequest, error) {
	req.Notes = strings.TrimSpace(req.Notes)
	req.Outcome = strings.TrimSpace(req.Outcome)
	req.Result = strings.TrimSpace(req.Result)

	if TrimmedLength(req.Notes) > 5000 {
		return req, apperrors.Validation("notes must be at most 5000 characters")
	}

	if TrimmedLength(req.Outcome) > 500 {
		return req, apperrors.Validation("the outcome must be at most 500 characters")
	}

	if req.Result != "" && req.Result != "completed" && req.Result != "no_show" {
		return req, apperrors.Validation("result must be completed or no_show")
	}

	if req.Notes == "" && req.Outcome == "" && req.Result == "" {
		return req, apperrors.Validation("enter notes, an outcome or a result")
	}

	return req, nil
}

func interviewMapError(err error) error {
	switch {
	case errors.Is(err, repositories.ErrInterviewJobNotFound):
		return apperrors.NotFound("vacancy not found")
	case errors.Is(err, repositories.ErrInterviewJobNotOffering):
		return apperrors.Conflict("interview slots can only be offered for published or closed vacancies")
	case errors.Is(err, repositories.ErrInterviewSlotOverlap):
		return apperrors.Conflict("one of the slots overlaps another open slot of yours")
	case errors.Is(err, repositories.ErrInterviewSlotNotFound):
		return apperrors.NotFound("interview slot not found")
	case errors.Is(err, repositories.ErrInterviewSlotBooked):
		return apperrors.Conflict("this slot is already booked; cancel the interview instead")
	case errors.Is(err, repositories.ErrInterviewNotFound):
		return apperrors.NotFound("interview not found")
	case errors.Is(err, repositories.ErrInterviewSlotTaken):
		return apperrors.Conflict("that time slot was just taken, please choose another")
	case errors.Is(err, repositories.ErrInterviewRejected):
		return apperrors.Conflict("this slot can no longer be booked (it may have started, or your application is not shortlisted)")
	case errors.Is(err, repositories.ErrInterviewNotStarted):
		return apperrors.Conflict("notes can be added once the interview has started")
	case errors.Is(err, repositories.ErrInterviewNotScheduled):
		return apperrors.Conflict("only a scheduled interview that has not started can be changed")
	}

	return err
}

func interviewNotice(title, bodyFormat string) repositories.InterviewNotify {
	return func(jobTitle, company string, startsAt time.Time) models.NewNotification {
		return models.NewNotification{
			Type:  models.NotificationInterviewInvitation,
			Title: title,
			Body:  strings.NewReplacer("{job}", jobTitle, "{company}", company, "{time}", startsAt.UTC().Format("2006-01-02 15:04 UTC")).Replace(bodyFormat),
		}
	}
}

func withTarget(n repositories.InterviewNotify, target string) repositories.InterviewNotify {
	return func(job, company string, t time.Time) models.NewNotification {
		out := n(job, company, t)
		out.TargetURL = SafeTargetURL(target)
		return out
	}
}

// ---------------------------------------------------------------------------
// recruiter
// ---------------------------------------------------------------------------

func (s *InterviewService) CreateSlots(ctx context.Context, userID, jobID string, req models.CreateSlotsRequest) error {
	if !IsUUID(jobID) {
		return apperrors.Validation("invalid vacancy ID")
	}

	slots, mode, instructions, err := interviewValidateSlots(req, s.now())
	if err != nil {
		return err
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return err
	}

	notify := withTarget(interviewNotice("Interview times available",
		"{company} offered interview times for {job}. Choose a slot that suits you."), "/candidate/interviews")

	return interviewMapError(s.store.CreateSlots(ctx, company.CompanyID, userID, jobID, slots, mode, instructions, notify))
}

func (s *InterviewService) ListSlots(ctx context.Context, userID, jobID string) ([]models.InterviewSlot, error) {
	if !IsUUID(jobID) {
		return nil, apperrors.Validation("invalid vacancy ID")
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return nil, err
	}

	slots, err := s.store.ListSlots(ctx, company.CompanyID, jobID)

	return slots, interviewMapError(err)
}

func (s *InterviewService) DeleteSlot(ctx context.Context, userID, slotID string) error {
	if !IsUUID(slotID) {
		return apperrors.Validation("invalid slot ID")
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return err
	}

	return interviewMapError(s.store.DeleteSlot(ctx, company.CompanyID, slotID))
}

func (s *InterviewService) RecruiterInterviews(ctx context.Context, userID, status string) ([]models.RecruiterInterview, error) {
	switch status {
	case "", "scheduled", "completed", "cancelled", "no_show":
	default:
		return nil, apperrors.Validation("unknown interview status")
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return nil, err
	}

	items, err := s.store.ListRecruiterInterviews(ctx, company.CompanyID, status)
	if err != nil {
		return nil, err
	}

	now := s.now()

	for i := range items {
		v := &items[i]
		v.CanJoin = interviewCanJoin(v.Status, v.Mode, v.VideoProvider, v.StartsAt, v.EndsAt, now)
	}

	return items, nil
}

func (s *InterviewService) SaveNotes(ctx context.Context, userID, interviewID string, req models.InterviewNotesRequest) error {
	if !IsUUID(interviewID) {
		return apperrors.Validation("invalid interview ID")
	}

	req, err := interviewValidateNotes(req)
	if err != nil {
		return err
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return err
	}

	return interviewMapError(s.store.SaveNotes(ctx, company.CompanyID, interviewID, req))
}

func (s *InterviewService) RecruiterCancel(ctx context.Context, userID, interviewID string) error {
	if !IsUUID(interviewID) {
		return apperrors.Validation("invalid interview ID")
	}

	company, err := s.scope.Company(ctx, userID)
	if err != nil {
		return err
	}

	notify := withTarget(interviewNotice("Interview cancelled",
		"{company} cancelled your interview for {job} ({time})."), "/candidate/interviews")

	return interviewMapError(s.store.Cancel(ctx, interviewID, userID, company.CompanyID, false, notify))
}

// ---------------------------------------------------------------------------
// candidate
// ---------------------------------------------------------------------------

func (s *InterviewService) CandidateView(ctx context.Context, candidateID string) (models.CandidateInterviewsView, error) {
	interviews, err := s.store.CandidateInterviews(ctx, candidateID)
	if err != nil {
		return models.CandidateInterviewsView{}, err
	}

	offers, err := s.store.CandidateOffers(ctx, candidateID)
	if err != nil {
		return models.CandidateInterviewsView{}, err
	}

	now := s.now()

	for i := range interviews {
		v := &interviews[i]
		v.CanJoin = interviewCanJoin(v.Status, v.Mode, v.VideoProvider, v.StartsAt, v.EndsAt, now)
	}

	return models.CandidateInterviewsView{Interviews: interviews, Offers: offers}, nil
}

func newRoomID() (string, error) {
	buf := make([]byte, 16)

	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}

// Book lets a candidate choose one of the offered slots.
func (s *InterviewService) Book(ctx context.Context, candidateID string, req models.BookSlotRequest) (string, error) {
	if !IsUUID(req.ApplicationID) || !IsUUID(req.SlotID) {
		return "", apperrors.Validation("choose an application and a time slot")
	}

	room, err := newRoomID()
	if err != nil {
		return "", err
	}

	notify := withTarget(interviewNotice("Interview booked",
		"A candidate booked {time} for {job} at {company}."), "/recruiter/interviews")

	id, err := s.store.Book(ctx, candidateID, req.ApplicationID, req.SlotID, room, notify)

	return id, interviewMapError(err)
}

func (s *InterviewService) CandidateCancel(ctx context.Context, candidateID, interviewID string) error {
	if !IsUUID(interviewID) {
		return apperrors.Validation("invalid interview ID")
	}

	notify := withTarget(interviewNotice("Interview cancelled",
		"A candidate cancelled the interview for {job} ({time})."), "/recruiter/interviews")

	return interviewMapError(s.store.Cancel(ctx, interviewID, candidateID, "", true, notify))
}

// ---------------------------------------------------------------------------
// shared: video room
// ---------------------------------------------------------------------------

func (s *InterviewService) access(ctx context.Context, userID, interviewID string) (*models.InterviewAccess, string, error) {
	if !IsUUID(interviewID) {
		return nil, "", apperrors.Validation("invalid interview ID")
	}

	a, err := s.store.Access(ctx, interviewID, userID)
	if err != nil {
		return nil, "", err
	}

	// Users who are not part of the interview must not learn it exists.
	if a == nil || (!a.IsCandidate && !a.IsMember) {
		return nil, "", apperrors.NotFound("interview not found")
	}

	if a.IsCandidate {
		return a, "candidate", nil
	}

	return a, "recruiter", nil
}

// RoomInfo returns what the room page needs to render.
func (s *InterviewService) RoomInfo(ctx context.Context, userID, interviewID string) (*models.InterviewRoomInfo, error) {
	a, role, err := s.access(ctx, userID, interviewID)
	if err != nil {
		return nil, err
	}

	info := &models.InterviewRoomInfo{
		InterviewAccess: *a,
		Role:            role,
		Counterpart:     a.CompanyName,
		JoinOpensAt:     a.StartsAt.Add(-interviewJoinEarly),
		JoinClosesAt:    a.EndsAt.Add(interviewJoinLate),
		CanJoin:         interviewCanJoin(a.Status, a.Mode, a.VideoProvider, a.StartsAt, a.EndsAt, s.now()),
	}

	if role == "recruiter" {
		info.Counterpart = a.CandidateName
	}

	return info, nil
}

// JoinAccess authorises a WebSocket connection: the caller must be a
// participant and the room must currently be open. It returns the room ID used
// by the signalling hub (never exposed to clients).
func (s *InterviewService) JoinAccess(ctx context.Context, userID, interviewID string) (string, error) {
	a, _, err := s.access(ctx, userID, interviewID)
	if err != nil {
		return "", err
	}

	if !interviewCanJoin(a.Status, a.Mode, a.VideoProvider, a.StartsAt, a.EndsAt, s.now()) {
		return "", apperrors.Conflict("the video room is not open for this interview right now")
	}

	return a.VideoRoomID, nil
}

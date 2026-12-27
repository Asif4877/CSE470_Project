package services

import (
	"testing"
	"time"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
	"github.com/Asif4877/CSE470_Project/backend/internal/models"
)

var interviewNow = time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)

func slotAt(startHours, minutes int) models.SlotTime {
	s := interviewNow.Add(time.Duration(startHours) * time.Hour)
	return models.SlotTime{StartsAt: s, EndsAt: s.Add(time.Duration(minutes) * time.Minute)}
}

func TestInterviewValidateSlots(t *testing.T) {
	many := make([]models.SlotTime, 21)
	for i := range many {
		many[i] = slotAt(24+i*2, 30)
	}

	bad := map[string]models.CreateSlotsRequest{
		"none":       {},
		"too many":   {Slots: many},
		"past":       {Slots: []models.SlotTime{slotAt(-1, 30)}},
		"too short":  {Slots: []models.SlotTime{slotAt(2, 5)}},
		"too long":   {Slots: []models.SlotTime{slotAt(2, 241)}},
		"overlap":    {Slots: []models.SlotTime{slotAt(2, 60), {StartsAt: interviewNow.Add(150 * time.Minute), EndsAt: interviewNow.Add(200 * time.Minute)}}},
		"bad mode":   {Slots: []models.SlotTime{slotAt(2, 30)}, Mode: "carrier-pigeon"},
		"long instr": {Slots: []models.SlotTime{slotAt(2, 30)}, Instructions: string(make([]rune, 1001))},
	}

	for name, req := range bad {
		if req.Instructions != "" {
			req.Instructions = string(repeatRune('x', 1001))
		}

		if _, _, _, err := interviewValidateSlots(req, interviewNow); !apperrors.Is(err, apperrors.KindValidation) {
			t.Errorf("%s: expected validation error, got %v", name, err)
		}
	}

	slots, mode, _, err := interviewValidateSlots(models.CreateSlotsRequest{
		Slots: []models.SlotTime{slotAt(5, 30), slotAt(2, 30)},
	}, interviewNow)

	if err != nil || mode != "video" || !slots[0].StartsAt.Before(slots[1].StartsAt) {
		t.Fatalf("valid slots rejected or unsorted: %v %v %+v", err, mode, slots)
	}
}

func repeatRune(r rune, n int) []rune {
	out := make([]rune, n)
	for i := range out {
		out[i] = r
	}

	return out
}

func TestInterviewJoinWindow(t *testing.T) {
	start, end := interviewNow, interviewNow.Add(time.Hour)

	cases := []struct {
		name   string
		status string
		mode   string
		now    time.Time
		want   bool
	}{
		{"too early", "scheduled", "video", start.Add(-11 * time.Minute), false},
		{"10 minutes before", "scheduled", "video", start.Add(-10 * time.Minute), true},
		{"during", "scheduled", "video", start.Add(20 * time.Minute), true},
		{"30 minutes after end", "scheduled", "video", end.Add(30 * time.Minute), true},
		{"too late", "scheduled", "video", end.Add(31 * time.Minute), false},
		{"cancelled", "cancelled", "video", start, false},
		{"phone interview", "scheduled", "phone", start, false},
	}

	for _, c := range cases {
		if got := interviewCanJoin(c.status, c.mode, "webrtc", start, end, c.now); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}

	if interviewCanJoin("scheduled", "video", "", start, end, start) {
		t.Error("an interview without a video room cannot be joined")
	}
}

func TestInterviewValidateNotes(t *testing.T) {
	for name, req := range map[string]models.InterviewNotesRequest{
		"empty":      {},
		"bad result": {Result: "offered"},
		"long notes": {Notes: string(repeatRune('n', 5001))},
	} {
		if _, err := interviewValidateNotes(req); !apperrors.Is(err, apperrors.KindValidation) {
			t.Errorf("%s: expected validation error, got %v", name, err)
		}
	}

	if got, err := interviewValidateNotes(models.InterviewNotesRequest{Notes: " good ", Result: "completed"}); err != nil || got.Notes != "good" {
		t.Errorf("valid notes rejected: %v %+v", err, got)
	}
}

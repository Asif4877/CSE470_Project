// MVC layer: MODEL - data shapes for company profiles and verification.
package models

import "time"

// Company verification statuses (database enum company_verification_status).
const (
	CompanyUnverified = "unverified"
	CompanyPending    = "pending"
	CompanyVerified   = "verified"
	CompanyRejected   = "rejected"
)

// CompanyInput is the editable part of a company profile.
type CompanyInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Industry    string `json:"industry"`
	Website     string `json:"website"`
	City        string `json:"city"`
	Country     string `json:"country"`
}

// VerificationRequest is one verification request and its decision.
type VerificationRequest struct {
	ID              string     `json:"id"`
	Status          string     `json:"status"` // pending, approved, rejected
	SubmissionNote  string     `json:"submission_note"`
	RejectionReason string     `json:"rejection_reason"`
	ReviewerName    string     `json:"reviewer_name,omitempty"`
	SubmittedAt     time.Time  `json:"submitted_at"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
}

// RecruiterCompany is the recruiter's own company with their role in it.
type RecruiterCompany struct {
	ID                 string               `json:"id"`
	Name               string               `json:"name"`
	Slug               string               `json:"slug"`
	Description        string               `json:"description"`
	Industry           string               `json:"industry"`
	Website            string               `json:"website"`
	City               string               `json:"city"`
	Country            string               `json:"country"`
	VerificationStatus string               `json:"verification_status"`
	MemberRole         string               `json:"member_role"`
	CanEdit            bool                 `json:"can_edit"`
	CanRequest         bool                 `json:"can_request_verification"`
	LatestRequest      *VerificationRequest `json:"latest_request"`
	CreatedAt          time.Time            `json:"created_at"`
	UpdatedAt          time.Time            `json:"updated_at"`
}

// AdminCompanyListItem is one row of the admin verification queue.
type AdminCompanyListItem struct {
	ID                 string               `json:"id"`
	Name               string               `json:"name"`
	Industry           string               `json:"industry"`
	Website            string               `json:"website"`
	City               string               `json:"city"`
	Country            string               `json:"country"`
	VerificationStatus string               `json:"verification_status"`
	MemberCount        int                  `json:"member_count"`
	OwnerName          string               `json:"owner_name"`
	OwnerEmail         string               `json:"owner_email"`
	LatestRequest      *VerificationRequest `json:"latest_request"`
	CreatedAt          time.Time            `json:"created_at"`
}

// AdminCompanyList is one page of the admin verification queue.
type AdminCompanyList struct {
	Data     []AdminCompanyListItem `json:"data"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
	HasMore  bool                   `json:"has_more"`
}

// AdminCompanyDetail is the full profile plus the decision history.
type AdminCompanyDetail struct {
	AdminCompanyListItem
	Description string                `json:"description"`
	Slug        string                `json:"slug"`
	Requests    []VerificationRequest `json:"requests"`
}

// VerificationDecisionInput is the admin's decision body.
type VerificationDecisionInput struct {
	Decision string `json:"decision"` // approve | reject
	Reason   string `json:"reason"`
}

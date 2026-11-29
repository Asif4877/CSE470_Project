package models

import "time"

type JobListItem struct {
	ID                  string    `json:"id"`
	CompanyID           string    `json:"company_id"`
	CompanyName         string    `json:"company_name"`
	Title               string    `json:"title"`
	Description         string    `json:"description"`
	EmploymentType      string    `json:"employment_type"`
	WorkplaceType       string    `json:"workplace_type"`
	City                string    `json:"city"`
	Country             string    `json:"country"`
	ApplicationDeadline time.Time `json:"application_deadline"`
	PublishedAt         time.Time `json:"published_at"`
}

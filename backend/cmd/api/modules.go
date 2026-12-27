package main

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Asif4877/CSE470_Project/backend/internal/config"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
	"github.com/Asif4877/CSE470_Project/backend/internal/repositories"
	"github.com/Asif4877/CSE470_Project/backend/internal/services"
	"github.com/Asif4877/CSE470_Project/backend/internal/storage"
)

// Deps holds the shared infrastructure that feature modules need.
type Deps struct {
	Pool           *pgxpool.Pool
	Config         config.Config
	Storage        *storage.SupabaseStorage
	Membership     *repositories.MembershipRepository
	RecruiterScope *services.RecruiterScope
}

// Module is one feature area (company, vacancies, interviews, ...). Each module
// wires its own repository -> service -> controller chain and registers its own
// routes, so features stay independent of one another.
type Module struct {
	Name string

	// Routes registers the module's HTML pages and API endpoints.
	Routes func(router *gin.Engine, auth *middleware.Authenticator)

	// Background starts optional background work (for example the job
	// auto-close worker). It must return when ctx is cancelled.
	Background func(ctx context.Context)
}

// buildModules lists every feature module of the portal.
func buildModules(d Deps) []Module {
	return []Module{
		notificationModule(d),
		companyModule(d),
		vacancyModule(d),
		applicantModule(d),
		moderationModule(d),
		interviewModule(d),
	}
}

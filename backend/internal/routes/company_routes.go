package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
)

// RegisterCompanyRoutes registers the recruiter company profile and the admin
// company-verification pages and API.
func RegisterCompanyRoutes(
	router *gin.Engine,
	auth *middleware.Authenticator,
	cc *controllers.CompanyController,
) {
	router.GET("/recruiter/company", cc.RecruiterPage)
	router.GET("/admin/companies", cc.AdminPage)

	recruiter := router.Group(
		"/api/v1/recruiter/company",
		auth.RequireAuthentication(),
		middleware.RequireRole("recruiter"),
	)
	recruiter.GET("", cc.Get)
	recruiter.POST("", cc.Create)
	recruiter.PUT("", cc.Update)
	recruiter.POST("/verification-request", cc.RequestVerification)

	admin := router.Group(
		"/api/v1/admin/companies",
		auth.RequireAuthentication(),
		middleware.RequireRole("admin"),
	)
	admin.GET("", cc.AdminList)
	admin.GET("/:companyID", cc.AdminGet)
	admin.POST("/:companyID/verification", cc.AdminDecide)
}

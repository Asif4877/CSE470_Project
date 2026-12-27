package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/controllers"
	"github.com/Asif4877/CSE470_Project/backend/internal/middleware"
)

// RegisterNotificationRoutes registers the notification center for every role.
func RegisterNotificationRoutes(
	router *gin.Engine,
	auth *middleware.Authenticator,
	nc *controllers.NotificationController,
) {
	router.GET("/notifications", nc.Page)

	api := router.Group("/api/v1/notifications", auth.RequireAuthentication())

	api.GET("", nc.List)
	api.GET("/unread-count", nc.UnreadCount)
	api.POST("/read-all", nc.MarkAllRead)
	api.POST("/:notificationID/read", nc.MarkRead)
}

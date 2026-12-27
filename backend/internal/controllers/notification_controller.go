package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/services"
)

// NotificationController serves the in-app notification center to every role.
type NotificationController struct {
	service *services.NotificationService
}

func NewNotificationController(service *services.NotificationService) *NotificationController {
	return &NotificationController{service: service}
}

func queryIntDefault(c *gin.Context, name string, fallback int) int {
	value, err := strconv.Atoi(c.Query(name))
	if err != nil || value < 1 {
		return fallback
	}

	return value
}

// List returns the signed-in user's notifications. GET /api/v1/notifications
// Query: unread=true, page, page_size.
func (nc *NotificationController) List(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	page, err := nc.service.List(
		c.Request.Context(),
		userID,
		c.Query("unread") == "true",
		queryIntDefault(c, "page", 1),
		queryIntDefault(c, "page_size", services.DefaultPageSize),
	)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, page)
}

// UnreadCount returns {"unread_count": n}. GET /api/v1/notifications/unread-count
func (nc *NotificationController) UnreadCount(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	count, err := nc.service.UnreadCount(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"unread_count": count})
}

// MarkRead marks one notification read. POST /api/v1/notifications/:notificationID/read
func (nc *NotificationController) MarkRead(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	if err := nc.service.MarkRead(c.Request.Context(), userID, c.Param("notificationID")); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "notification marked as read"})
}

// MarkAllRead marks every notification read. POST /api/v1/notifications/read-all
func (nc *NotificationController) MarkAllRead(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	updated, err := nc.service.MarkAllRead(c.Request.Context(), userID)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"updated": updated})
}

// Page renders the notification center page. GET /notifications
func (nc *NotificationController) Page(c *gin.Context) {
	c.HTML(http.StatusOK, "notifications.html", gin.H{"Title": "Notifications"})
}

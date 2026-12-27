package controllers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Asif4877/CSE470_Project/backend/internal/apperrors"
)

// authUserID returns the authenticated user's ID set by the auth middleware.
func authUserID(c *gin.Context) (string, bool) {
	userID := c.GetString("authUserID")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return "", false
	}

	return userID, true
}

// authAccessToken returns the caller's Supabase access token (used to call
// Supabase Storage on the caller's behalf).
func authAccessToken(c *gin.Context) string {
	return c.GetString("authAccessToken")
}

// respondError converts a service error into an HTTP response. Business-rule
// errors (apperrors) become 4xx responses with their message; anything else is
// logged and returned as a generic 500 so internal details never leak.
func respondError(c *gin.Context, err error) {
	status, message, expected := apperrors.HTTPStatus(err)

	if !expected {
		log.Printf("%s %s failed: %v", c.Request.Method, c.Request.URL.Path, err)
	}

	c.JSON(status, gin.H{"error": message})
}

// bindJSON decodes the request body into dst and writes a 400 when it is
// malformed. It returns false when the handler should stop.
func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return false
	}

	return true
}

// respondData wraps a payload as {"data": ...}.
func respondData(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

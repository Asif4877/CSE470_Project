package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct{}

func NewAuthController() *AuthController {
	return &AuthController{}
}

func (ac *AuthController) Me(c *gin.Context) {

	userID := c.GetString("authUserID")
	email := c.GetString("authUserEmail")
	accountStatus := c.GetString("authAccountStatus")

	rolesValue, exists := c.Get("authUserRoles")

	if !exists {

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "authentication required",
		})

		return
	}

	roles, ok := rolesValue.([]string)

	if !ok {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "unable to retrieve account roles",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":        userID,
		"email":          email,
		"roles":          roles,
		"account_status": accountStatus,
	})
}

package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PublicConfigController struct {
	supabaseURL    string
	publishableKey string
}

func NewPublicConfigController(
	supabaseURL string,
	publishableKey string,
) *PublicConfigController {

	return &PublicConfigController{
		supabaseURL:    supabaseURL,
		publishableKey: publishableKey,
	}
}

func (pc *PublicConfigController) Get(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"supabase_url":             pc.supabaseURL,
		"supabase_publishable_key": pc.publishableKey,
	})
}

package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	contextUserID        = "authUserID"
	contextUserEmail     = "authUserEmail"
	contextUserRoles     = "authUserRoles"
	contextAccountStatus = "authAccountStatus"
)

type Authenticator struct {
	supabaseURL    string
	publishableKey string
	pool           *pgxpool.Pool
	httpClient     *http.Client
}

type supabaseUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func NewAuthenticator(
	supabaseURL string,
	publishableKey string,
	pool *pgxpool.Pool,
) *Authenticator {

	return &Authenticator{
		supabaseURL:    strings.TrimRight(supabaseURL, "/"),
		publishableKey: publishableKey,
		pool:           pool,
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func (a *Authenticator) RequireAuthentication() gin.HandlerFunc {

	return func(c *gin.Context) {

		// 1. Extract the bearer token.
		authorization := c.GetHeader("Authorization")

		// Browsers cannot send an Authorization header when opening a
		// WebSocket, so the video-interview signaling socket passes the token
		// in the query string. This is accepted ONLY for WebSocket upgrades.
		if authorization == "" &&
			strings.EqualFold(c.GetHeader("Upgrade"), "websocket") &&
			c.Query("access_token") != "" {

			authorization = "Bearer " + c.Query("access_token")
		}

		parts := strings.Fields(authorization)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})

			return
		}

		token := parts[1]

		// 2. Ask Supabase Auth to verify the token.
		req, err := http.NewRequestWithContext(
			c.Request.Context(),
			http.MethodGet,
			a.supabaseURL+"/auth/v1/user",
			nil,
		)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "unable to process authentication",
			})
			return
		}

		req.Header.Set("apikey", a.publishableKey)
		req.Header.Set("Authorization", "Bearer "+token)

		response, err := a.httpClient.Do(req)

		if err != nil {

			log.Printf("Supabase Auth request failed: %v", err)

			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "authentication service unavailable",
			})

			return
		}

		defer response.Body.Close()

		if response.StatusCode != http.StatusOK {

			if response.StatusCode >= 500 {

				c.AbortWithStatusJSON(
					http.StatusServiceUnavailable,
					gin.H{
						"error": "authentication service unavailable",
					},
				)

				return
			}

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired access token",
			})

			return
		}

		// 3. Decode the verified user identity.
		var user supabaseUser

		decoder := json.NewDecoder(
			io.LimitReader(response.Body, 1<<20),
		)

		if err := decoder.Decode(&user); err != nil || user.ID == "" {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authentication response",
			})

			return
		}

		// 4. Retrieve account status and roles from PostgreSQL.
		dbCtx, cancel := context.WithTimeout(
			c.Request.Context(),
			4*time.Second,
		)

		defer cancel()

		const query = `
            SELECT
                p.account_status::text,
                COALESCE(
                    array_agg(ur.role::text)
                        FILTER (WHERE ur.role IS NOT NULL),
                    ARRAY[]::text[]
                )
            FROM public.profiles AS p

            LEFT JOIN public.user_roles AS ur
                ON ur.user_id = p.id

            WHERE p.id = $1::uuid

            GROUP BY p.id, p.account_status;
        `

		var accountStatus string
		var roles []string

		err = a.pool.QueryRow(
			dbCtx,
			query,
			user.ID,
		).Scan(
			&accountStatus,
			&roles,
		)

		if errors.Is(err, pgx.ErrNoRows) {

			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "account profile is not provisioned",
			})

			return
		}

		if err != nil {

			log.Printf("Account authorization lookup failed: %v", err)

			c.AbortWithStatusJSON(
				http.StatusServiceUnavailable,
				gin.H{
					"error": "unable to verify account permissions",
				},
			)

			return
		}

		// 5. Reject inactive or suspended accounts.
		if accountStatus != "active" {

			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "account is not active",
			})

			return
		}

		// 6. Store the verified identity in Gin context.
		c.Set(contextUserID, user.ID)
		c.Set(contextUserEmail, user.Email)
		c.Set(contextUserRoles, roles)
		c.Set(contextAccountStatus, accountStatus)
		c.Set("authAccessToken", token)

		c.Next()
	}
}

// RequireRole restricts an endpoint to users
// who possess at least one of the specified roles.
func RequireRole(allowedRoles ...string) gin.HandlerFunc {

	return func(c *gin.Context) {

		value, exists := c.Get(contextUserRoles)

		if !exists {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})

			return
		}

		userRoles, ok := value.([]string)

		if !ok {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid account permissions",
			})

			return
		}

		for _, userRole := range userRoles {

			for _, allowedRole := range allowedRoles {

				if userRole == allowedRole {

					c.Next()
					return
				}
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "you do not have permission to access this resource",
		})
	}
}

package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mofach/gin-gonic/pkg/response"
)

const AuthKey = "auth_principal"

// TokenValidator verifies a bearer token and returns the authenticated principal
// (e.g. claims struct, user ID, session data) to store in the request context.
type TokenValidator func(c *gin.Context, token string) (any, error)

// Auth extracts a Bearer token from the Authorization header and validates it
// using the supplied validator. This keeps the boilerplate auth-agnostic so each
// project can plug in JWT, opaque tokens, Firebase, OAuth, etc.
func Auth(validator TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || strings.TrimSpace(token) == "" {
			response.Send(c, http.StatusUnauthorized, "missing bearer token", nil)
			c.Abort()
			return
		}

		principal, err := validator(c, token)
		if err != nil {
			response.Send(c, http.StatusUnauthorized, "invalid or expired token", nil)
			c.Abort()
			return
		}

		c.Set(AuthKey, principal)
		c.Next()
	}
}

// GetAuth retrieves the authenticated principal set by Auth middleware.
func GetAuth(c *gin.Context) (any, bool) {
	return c.Get(AuthKey)
}

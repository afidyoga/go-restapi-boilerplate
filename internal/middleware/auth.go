package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
	"github.com/afidyoga/go-restapi-boilerplate/internal/service"
	"github.com/afidyoga/go-restapi-boilerplate/pkg/response"
)

const (
	CtxUserID = "user_id"
	CtxEmail  = "email"
	CtxRole   = "role"
)

// Auth validates the Bearer token and injects claims into the Gin context.
func Auth(authSvc service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			response.Unauthorized(c, "invalid authorization format, expected Bearer <token>")
			c.Abort()
			return
		}

		claims, err := authSvc.ValidateAccessToken(parts[1])
		if err != nil {
			switch err {
			case domain.ErrTokenExpired:
				response.Unauthorized(c, "token expired")
			default:
				response.Unauthorized(c, "invalid token")
			}
			c.Abort()
			return
		}

		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxEmail, claims.Email)
		c.Set(CtxRole, claims.Role)
		c.Next()
	}
}

// RequireRole restricts access to users with specific roles.
func RequireRole(roles ...domain.Role) gin.HandlerFunc {
	allowed := make(map[domain.Role]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		role, _ := c.Get(CtxRole)
		if !allowed[role.(domain.Role)] {
			response.Forbidden(c, "insufficient permissions")
			c.Abort()
			return
		}
		c.Next()
	}
}

// CurrentUserID extracts the authenticated user's UUID from context.
func CurrentUserID(c *gin.Context) uuid.UUID {
	id, _ := c.Get(CtxUserID)
	return id.(uuid.UUID)
}

// CurrentRole extracts the authenticated user's role from context.
func CurrentRole(c *gin.Context) domain.Role {
	role, _ := c.Get(CtxRole)
	return role.(domain.Role)
}

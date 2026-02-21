package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/prateekbidve/go-backend/internal/models"
	"github.com/prateekbidve/go-backend/internal/service"
	"github.com/prateekbidve/go-backend/pkg/utils"
)

const (
	ContextUserID = "user_id"
	ContextEmail  = "email"
	ContextRole   = "role"
)

func AuthMiddleware(accessSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.RespondUnauthorized(c, "authorization header is required")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			utils.RespondUnauthorized(c, "authorization header format must be 'Bearer {token}'")
			return
		}

		claims, err := service.ValidateAccessToken(parts[1], accessSecret)
		if err != nil {
			utils.RespondUnauthorized(c, "invalid or expired access token")
			return
		}

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextEmail, claims.Email)
		c.Set(ContextRole, claims.Role)
		c.Next()
	}
}

func RequireRole(roles ...models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get(ContextRole)
		if !exists {
			utils.RespondForbidden(c, "no role found in context")
			return
		}

		userRole, ok := roleVal.(models.Role)
		if !ok {
			utils.RespondForbidden(c, "invalid role type")
			return
		}

		for _, r := range roles {
			if userRole == r {
				c.Next()
				return
			}
		}

		utils.RespondForbidden(c, "insufficient permissions")
	}
}

func GetUserIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get(ContextUserID)
	if !exists {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	return id, ok
}

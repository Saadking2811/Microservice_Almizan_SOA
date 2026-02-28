package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	// Header keys forwarded by the API Gateway
	HeaderUserID    = "X-User-ID"
	HeaderUserRole  = "X-User-Role"
	HeaderUserEmail = "X-User-Email"
	HeaderRequestID = "X-Request-ID"
	HeaderForwardBy = "X-Forwarded-By"
)

// ContextKey constants for extracting user info from gin.Context.
const (
	CtxUserID    = "userID"
	CtxUserRole  = "userRole"
	CtxUserEmail = "userEmail"
	CtxRequestID = "requestID"
)

// GatewayAuth is middleware that extracts and validates the identity
// headers forwarded by the API Gateway. The Gateway already verified
// the JWT — this middleware just extracts the claims.
func GatewayAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check that the request was forwarded by the gateway
		forwardedBy := c.GetHeader(HeaderForwardBy)
		if forwardedBy != "al-mizan-gateway" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "Forbidden",
				"message": "Direct access not allowed. Requests must go through the API Gateway.",
			})
			return
		}

		userIDStr := c.GetHeader(HeaderUserID)
		userRole := c.GetHeader(HeaderUserRole)
		userEmail := c.GetHeader(HeaderUserEmail)
		requestID := c.GetHeader(HeaderRequestID)

		if userIDStr == "" || userRole == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Missing user identity headers.",
			})
			return
		}

		// Validate UUID format
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error":   "Bad Request",
				"message": "Invalid user ID format.",
			})
			return
		}

		// Store in context for handlers
		c.Set(CtxUserID, userID)
		c.Set(CtxUserRole, userRole)
		c.Set(CtxUserEmail, userEmail)
		c.Set(CtxRequestID, requestID)

		c.Next()
	}
}

// RequireRole creates middleware that restricts access to specific roles.
func RequireRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}

	return func(c *gin.Context) {
		role, exists := c.Get(CtxUserRole)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Not authenticated.",
			})
			return
		}

		if _, ok := roleSet[role.(string)]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "Forbidden",
				"message": "Insufficient permissions. Required roles: " + joinRoles(roles),
			})
			return
		}

		c.Next()
	}
}

// RequireSelfOrAdmin ensures the request is either from the profile owner
// or from an admin. The :id param must match the authenticated user,
// unless the user is an admin.
func RequireSelfOrAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get(CtxUserRole)
		if role == "admin" {
			c.Next()
			return
		}

		userID, _ := c.Get(CtxUserID)
		paramID := c.Param("id")

		if paramID != "" && userID.(uuid.UUID).String() != paramID {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "Forbidden",
				"message": "You can only access your own profile.",
			})
			return
		}

		c.Next()
	}
}

func joinRoles(roles []string) string {
	result := ""
	for i, r := range roles {
		if i > 0 {
			result += ", "
		}
		result += r
	}
	return result
}

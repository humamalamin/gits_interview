package middleware

import (
	"net/http"
	"strings"

	"gits-interview/internal/domain"
	"gits-interview/internal/infrastructure"
	"github.com/gin-gonic/gin"
)

func JWTAuth(jwtService infrastructure.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.ErrorResponse{
				Error: domain.ErrorDetail{
					Code:    "UNAUTHORIZED",
					Message: "Missing Authorization header",
				},
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.ErrorResponse{
				Error: domain.ErrorDetail{
					Code:    "UNAUTHORIZED",
					Message: "Authorization header must be Bearer token",
				},
			})
			return
		}

		tokenStr := parts[1]
		token, err := jwtService.ValidateToken(tokenStr)
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.ErrorResponse{
				Error: domain.ErrorDetail{
					Code:    "UNAUTHORIZED",
					Message: "Invalid or expired token",
				},
			})
			return
		}

		c.Next()
	}
}

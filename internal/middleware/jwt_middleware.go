package middleware

import (
	"net/http"
	"strings"

	"github.com/arjunsingh/auth-service/pkg/jwt"
	"github.com/arjunsingh/auth-service/pkg/logger"
	"github.com/gin-gonic/gin"
)

// JWTMiddleware checks the Authorization header for a valid access token.
func JWTMiddleware(secret string, redisChecker func(string) (bool, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		// get header
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header missing"})
			return
		}

		// expected format: "Bearer <token>"
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			return
		}

		tokenString := parts[1]

		// check blacklist (using provided checker to decouple from repo)
		if redisChecker != nil {
			blacklisted, err := redisChecker(tokenString)
			if err != nil {
				logger.Error("error checking blacklist: " + err.Error())
				// do not leak inner error; treat as unauthorized
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
				return
			}
			if blacklisted {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token is blacklisted"})
				return
			}
		}

		// parse token and get claims
		claims, err := jwt.ParseAccessToken(secret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		// attach user info to context for downstream handlers
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}

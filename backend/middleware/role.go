package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vminetto/test-prog/backend/models"
)

// RequireRole bloqueia requisições cujo token não contenha um dos perfis permitidos.
func RequireRole(roles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Acesso negado"})
			c.Abort()
			return
		}
		for _, role := range roles {
			if userRole == role {
				c.Next()
				return
			}
		}
		c.JSON(http.StatusForbidden, gin.H{"error": "Acesso negado para este perfil"})
		c.Abort()
	}
}
